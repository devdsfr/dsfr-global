import { Component, computed, inject, OnInit, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { forkJoin, of } from 'rxjs';
import { catchError } from 'rxjs/operators';

import { Job, PracticeSession, Scores } from '../../core/models/practice.model';
import { AuthService } from '../../core/services/auth.service';
import { PracticeService } from '../../core/services/practice.service';
import { ActivityCalendarComponent } from './activity-calendar.component';
import { DailyHistoryDay, ResumeTalk } from '../../core/models/speaking.model';
import { SpeakingService } from '../../core/services/speaking.service';
import { ProgressStore } from '../../core/services/progress-store.service';

interface NextStep { icon: string; text: string; cta: string; link: string; }

@Component({
  selector: 'app-dashboard',
  standalone: true,
  imports: [ActivityCalendarComponent, RouterLink],
  template: `
    <div class="p-4 sm:p-8 max-w-6xl mx-auto">
      <header class="mb-8">
        <h1 class="text-2xl font-bold h-9 flex items-center">
          @if (userName(); as name) {
            Welcome, {{ name }} 👋
          } @else {
            <span class="inline-block h-6 w-48 bg-surface-border/60 rounded animate-pulse"></span>
          }
        </h1>
        <p class="text-gray-400 mt-1">Here is your readiness for an international role today.</p>
      </header>

      @if (nextSteps().length) {
        <section class="card mb-6 border-brand/30" aria-label="Next steps">
          <h2 class="text-sm font-semibold mb-3">Next steps</h2>
          <ul class="space-y-2.5">
            @for (st of nextSteps(); track st.link) {
              <li class="flex flex-wrap items-center justify-between gap-2 text-sm">
                <span class="text-gray-200"><span aria-hidden="true">{{ st.icon }}</span>&ngsp;<span>{{ st.text }}</span></span>
                <a [routerLink]="st.link" class="text-brand hover:text-brand-hover font-medium whitespace-nowrap"><span>{{ st.cta }}</span>&ngsp;<span aria-hidden="true">→</span></a>
              </li>
            }
          </ul>
        </section>
      }

      <section class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 mb-8">
        @for (card of cards(); track card.label) {
          <div class="card">
            <p class="text-sm text-gray-400">{{ card.label }}</p>
            @if (!loaded()) {
              <!-- Never show a fake 0/100 while the scores are on their way. -->
              <div class="animate-pulse mt-3" aria-busy="true">
                <div class="h-7 w-20 rounded bg-surface-border"></div>
                <div class="h-1.5 rounded-full bg-surface-border mt-4"></div>
              </div>
            } @else if (card.value === null) {
              <p class="text-3xl font-bold mt-2 text-gray-500" title="Could not load">—</p>
              <p class="text-xs text-gray-400 mt-2">Could not load right now.</p>
            } @else {
              <p class="text-3xl font-bold mt-2">{{ card.value }}<span class="text-base text-gray-400">/100</span></p>
              <div class="h-1.5 bg-surface-border rounded-full mt-3 overflow-hidden">
                <div class="h-full bg-brand rounded-full transition-all duration-700" [style.width.%]="card.value"></div>
              </div>
            }
            @if (card.label === 'Speaking' && scores(); as s) {
              <dl class="mt-3 space-y-1 text-xs">
                <div class="flex justify-between gap-2">
                  <dt class="text-gray-400">Read with a draft</dt>
                  <dd class="tabular-nums">{{ s.speaking_read_samples || !s.speaking_measured ? s.speaking_read : '—' }}</dd>
                </div>
                <div class="flex justify-between gap-2">
                  <dt class="text-gray-400">Spontaneous</dt>
                  <dd class="tabular-nums">{{ s.speaking_spontaneous_samples ? s.speaking_spontaneous : '—' }}</dd>
                </div>
              </dl>
              <p class="text-xs text-gray-400 mt-2">
                @if (!s.speaking_measured) {
                  <span>Estimated from text. Speak with the microphone to measure pauses and flow.</span>
                } @else if (!s.speaking_spontaneous_samples) {
                  <span>Only read speech so far — it counts less.</span>&ngsp;<a routerLink="/flow" class="text-brand hover:text-brand-hover">Flow Levels</a>
                } @else {
                  <span>Weighted by draft level: speaking without a draft counts the most.</span>
                }
              </p>
            }
          </div>
        }
      </section>

      @if (scores(); as s) {
        @if (s.answers_practiced === 0) {
          <section class="card mb-8">
            <h2 class="font-semibold mb-2">Next mission</h2>
            <p class="text-gray-400 text-sm">
              Your scores are still at zero because you haven't practiced yet. Upload your
              <a routerLink="/resume" class="text-brand hover:text-brand-hover">CV</a>, add a
              <a routerLink="/job" class="text-brand hover:text-brand-hover">target job</a>, then
              <a routerLink="/interviews" class="text-brand hover:text-brand-hover">record your first interview answer</a> —
              the AI scores what you say and these cards start filling up.
            </p>
          </section>
        } @else {
          <section class="card mb-8">
            <div class="flex flex-wrap items-baseline gap-x-8 gap-y-3 mb-3">
              <div>
                <p class="text-3xl font-bold">{{ s.sessions_practiced }}</p>
                <p class="text-xs text-gray-400">interviews trained</p>
              </div>
              <div>
                <p class="text-3xl font-bold">{{ s.answers_practiced }}</p>
                <p class="text-xs text-gray-400">answers scored</p>
              </div>
              @if (s.real_interviews) {
                <div>
                  <p class="text-3xl font-bold">{{ s.real_interviews }}</p>
                  <p class="text-xs text-gray-400">real interviews</p>
                </div>
              }
            </div>
            <p class="text-gray-400 text-sm">
              <a routerLink="/interviews" class="text-brand hover:text-brand-hover">Practice again</a>
              to raise your score — fluency grows with repetition.
            </p>
          </section>
        }
      }

      <section class="card mb-8">
        <app-activity-calendar [sessions]="sessions()" />
      </section>

      <section class="card">
        <div class="flex items-center justify-between mb-3">
          <h2 class="font-semibold">Target jobs</h2>
          <a routerLink="/job" class="text-sm text-brand hover:text-brand-hover">Manage →</a>
        </div>
        @if (!loaded()) {
          <div class="space-y-2.5 animate-pulse" aria-busy="true">
            <div class="h-3 w-3/4 rounded bg-surface-border"></div><div class="h-3 w-1/2 rounded bg-surface-border"></div>
          </div>
        } @else if (jobs().length === 0) {
          <p class="text-gray-400 text-sm">No target jobs yet. Add the openings you're preparing for.</p>
        } @else {
          <ul class="space-y-2">
            @for (job of jobs(); track job.id) {
              <li class="flex items-center justify-between text-sm">
                <span>
                  {{ job.title }}
                  @if (job.company) { <span class="text-gray-400">· {{ job.company }}</span> }
                </span>
                @if (job.is_active) {
                  <span class="text-xs px-2 py-0.5 rounded-full bg-brand/20 text-brand">Active</span>
                }
              </li>
            }
          </ul>
        }
      </section>
    </div>
  `
})
export class DashboardComponent implements OnInit {
  private readonly auth = inject(AuthService);
  private readonly practice = inject(PracticeService);
  private readonly speaking = inject(SpeakingService);
  private readonly progressStore = inject(ProgressStore);
  readonly resumeTalk = signal<ResumeTalk | null>(null);
  readonly dailyDays = signal<DailyHistoryDay[] | null>(null);

  /** What to do next, most useful first (only things that are really missing). */
  readonly nextSteps = computed<NextStep[]>(() => {
    if (!this.loaded()) return [];
    const steps: NextStep[] = [];
    if (!this.jobs().length) {
      steps.push({ icon: '🎯', text: 'Add the job you are preparing for — everything else is tailored to it.', cta: 'Add a target job', link: '/job' });
    }
    const rt = this.resumeTalk();
    if (rt && rt.has_resume && !rt.pitches.some((p) => !p.job_id)) {
      steps.push({ icon: '🎙️', text: 'Your 60–90 second pitch is not written yet.', cta: 'Generate it in Resume Talk', link: '/resume-talk' });
    }
    const days = this.dailyDays();
    if (days) {
      const d = new Date();
      const today = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
      if (!days.some((x) => x.day.slice(0, 10) === today && x.attempts > 0)) {
        steps.push({ icon: '🗣️', text: "Today's dailies are not practiced in English yet (10–15 min).", cta: 'Open Daily Practice', link: '/daily' });
      }
    }
    const c = this.progressStore.counter();
    if (c && c.total > 0 && c.next_in > 0) {
      steps.push({ icon: '🎤', text: `${c.next_in} interview${c.next_in === 1 ? '' : 's'} to your next progress report.`, cta: 'Practice an interview', link: '/interviews' });
    }
    return steps.slice(0, 3);
  });

  readonly scores = signal<Scores | null>(null);
  readonly jobs = signal<Job[]>([]);
  readonly sessions = signal<PracticeSession[]>([]);

  /**
   * Derived from AuthService's reactive `user` signal instead of a locally
   * fetched, one-shot value — no race condition between login and render.
   */
  readonly userName = computed(() => this.auth.user()?.name?.split(' ')[0] ?? null);

  /** False until the first load answers (success or failure). */
  readonly loaded = signal(false);

  /** DSFR Score, computed by the backend from real AI evaluations. */
  readonly cards = computed(() => {
    const s = this.scores();
    return [
      { label: 'Overall Readiness', value: s ? s.overall_readiness : null },
      { label: 'Interview', value: s ? s.interview : null },
      { label: 'Speaking', value: s ? s.speaking : null },
      { label: 'Technical Communication', value: s ? s.technical_communication : null }
    ];
  });

  ngOnInit(): void {
    if (!this.auth.user()) {
      this.auth.loadMe().subscribe({ error: () => void 0 });
    }
    forkJoin({
      scores: this.practice.getScores().pipe(catchError(() => of(null))),
      jobs: this.practice.listJobs().pipe(catchError(() => of([] as Job[]))),
      sessions: this.practice.listSessions().pipe(catchError(() => of([] as PracticeSession[]))),
      resumeTalk: this.speaking.resumeTalk().pipe(catchError(() => of(null))),
      daily: this.speaking.dailyHistory().pipe(catchError(() => of(null)))
    }).subscribe(({ scores, jobs, sessions, resumeTalk, daily }) => {
      this.resumeTalk.set(resumeTalk);
      this.dailyDays.set(daily);
      this.loaded.set(true);
      this.sessions.set(sessions);
      this.scores.set(scores);
      this.jobs.set(jobs);
    });
  }
}
