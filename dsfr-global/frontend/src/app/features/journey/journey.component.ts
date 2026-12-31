import { SkeletonCardComponent } from '../../shared/ui/skeleton-card.component';
import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { forkJoin, of } from 'rxjs';
import { catchError } from 'rxjs/operators';

import { Journey, JourneyMission, PracticeSession } from '../../core/models/practice.model';
import { PracticeService } from '../../core/services/practice.service';

const MISSION_ICONS: Record<JourneyMission['kind'], string> = {
  setup: '🧰',
  drill: '🎙',
  english: '🗣',
  study: '📚',
  resume: '📄',
  gap: '🔍',
  prep: '📋',
  debrief: '📝'
};

@Component({
  selector: 'app-journey',
  standalone: true,
  imports: [SkeletonCardComponent, RouterLink],
  template: `
    <div class="p-4 sm:p-8 max-w-5xl mx-auto">
      <header class="mb-8">
        <h1 class="text-2xl font-bold">My Journey</h1>
        <p class="text-gray-400 mt-1">
          Your path to the offer, rebuilt from your real results every time you practice.
          Topics you've mastered drop out; your weakest spots come first.
        </p>
      </header>

      @if (loading()) {
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-4 mb-6">
          <app-skeleton-card [lines]="2" [heading]="false" /><app-skeleton-card [lines]="2" [heading]="false" /><app-skeleton-card [lines]="2" [heading]="false" />
        </div>
        <app-skeleton-card [lines]="6" />
      } @else if (error()) {
        <div class="card text-center py-12">
          <p class="text-red-400 text-sm mb-4" role="alert">{{ error() }}</p>
          <button class="btn-primary" (click)="load()">Try again</button>
        </div>
      } @else if (journey()) {
        @if (journey(); as j) {
        <!-- Summary -->
        <section class="grid grid-cols-1 sm:grid-cols-3 gap-4 mb-8">
          <div class="card">
            <p class="text-sm text-gray-400">Path completed</p>
            <p class="text-3xl font-bold mt-2">{{ j.progress }}<span class="text-base text-gray-400">%</span></p>
            <div class="h-1.5 bg-surface-border rounded-full mt-3 overflow-hidden">
              <div class="h-full bg-brand rounded-full transition-all duration-700" [style.width.%]="j.progress"></div>
            </div>
            <p class="text-xs text-gray-400 mt-2 truncate">
              @if (j.job_title) { Target: {{ j.job_title }} } @else { No target job yet }
            </p>
          </div>
          <div class="card">
            <p class="text-sm text-gray-400">Overall readiness</p>
            <p class="text-3xl font-bold mt-2">{{ j.readiness }}<span class="text-base text-gray-400">/100</span></p>
            <div class="h-1.5 bg-surface-border rounded-full mt-3 overflow-hidden">
              <div class="h-full bg-emerald-500 rounded-full transition-all duration-700" [style.width.%]="j.readiness"></div>
            </div>
            <p class="text-xs text-gray-400 mt-2">{{ j.sessions }} mock interviews trained</p>
          </div>
          <div class="card">
            <p class="text-sm text-gray-400">Practice streak</p>
            <p class="text-3xl font-bold mt-2">
              <span aria-hidden="true">{{ streak() > 0 ? '🔥' : '💤' }}</span> {{ streak() }}
              <span class="text-base text-gray-400">{{ streak() === 1 ? 'day' : 'days' }}</span>
            </p>
            <p class="text-xs text-gray-400 mt-4">
              {{ thisWeek() }} {{ thisWeek() === 1 ? 'session' : 'sessions' }} in the last 7 days
              @if (streak() === 0) { · practice today to start a streak }
            </p>
          </div>
        </section>

        <!-- Missions -->
        <section class="mb-10">
          <h2 class="font-semibold mb-1">Your next missions</h2>
          <p class="text-sm text-gray-400 mb-4">Highest impact first. They change as your scores change.</p>
          @if (j.missions.length) {
            <ol class="space-y-3">
              @for (m of j.missions; track m.id; let i = $index) {
                <li class="card !p-4 flex flex-col sm:flex-row sm:items-center gap-4" [class.border-brand]="i === 0">
                  <div class="flex items-start gap-3 flex-1 min-w-0">
                    <span class="text-2xl leading-none mt-0.5" aria-hidden="true">{{ icon(m) }}</span>
                    <div class="min-w-0">
                      <p class="font-medium">{{ m.title }}</p>
                      <p class="text-sm text-gray-400 mt-0.5">{{ m.why }}</p>
                    </div>
                  </div>
                  <a [routerLink]="m.link" [queryParams]="m.query ?? {}"
                     [class]="i === 0 ? 'btn-primary text-sm text-center shrink-0' : 'text-sm text-center shrink-0 px-4 py-2 rounded-lg border border-surface-border hover:border-brand text-gray-200 transition-colors'">
                    {{ m.link_label }}
                  </a>
                </li>
              }
            </ol>
          } @else {
            <div class="card text-center py-10">
              <p class="text-4xl mb-3" aria-hidden="true">🏆</p>
              <p class="font-semibold">Nothing left on the list</p>
              <p class="text-sm text-gray-400 mt-1">Keep your edge with a mock interview now and then — and go get that offer.</p>
            </div>
          }
        </section>

        <!-- Path -->
        <section class="mb-10">
          <h2 class="font-semibold mb-4">The path</h2>
          <ol class="relative border-l border-surface-border ml-3">
            @for (s of j.stages; track s.id) {
              <li class="mb-6 ml-6 last:mb-0">
                <span class="absolute -left-3 flex h-6 w-6 items-center justify-center rounded-full text-xs font-bold ring-4 ring-surface"
                      [class]="stageDotClass(s.status)" aria-hidden="true">
                  {{ s.status === 'done' ? '✓' : '' }}
                </span>
                <div class="card !p-4" [class.border-brand]="s.status === 'current'">
                  <div class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-2">
                    <div>
                      <p class="font-medium" [class.text-gray-400]="s.status === 'done'">
                        {{ s.title }}
                        <span class="sr-only">({{ s.status === 'done' ? 'done' : s.status === 'current' ? 'current step' : 'to do' }})</span>
                        @if (s.status === 'current') {
                          <span class="ml-2 text-[11px] uppercase tracking-wide text-brand-hover align-middle">You are here</span>
                        }
                      </p>
                      <p class="text-sm text-gray-400 mt-0.5">{{ s.description }}</p>
                      <p class="text-xs mt-1.5" [class]="s.status === 'done' ? 'text-emerald-300/90' : 'text-gray-300'">{{ s.detail }}</p>
                    </div>
                    @if (s.status !== 'done') {
                      <a [routerLink]="s.link" [queryParams]="s.query ?? {}" class="text-sm text-brand hover:text-brand-hover shrink-0">
                        {{ s.link_label }} →
                      </a>
                    }
                  </div>
                </div>
              </li>
            }
          </ol>
        </section>

        <!-- Topics -->
        @if (j.mastered.length || j.improving.length) {
          <section class="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <div class="card">
              <h2 class="font-semibold mb-1">✅ Mastered</h2>
              <p class="text-sm text-gray-400 mb-4">{{ masteryNote }}</p>
              @if (j.mastered.length) {
                <div class="flex flex-wrap gap-2">
                  @for (t of j.mastered; track t.topic) {
                    <span class="text-sm px-3 py-1 rounded-full bg-emerald-500/15 text-emerald-300">
                      {{ t.label }} · {{ t.average_content }}%
                    </span>
                  }
                </div>
              } @else {
                <p class="text-sm text-gray-400">None yet — keep drilling.</p>
              }
            </div>
            <div class="card">
              <h2 class="font-semibold mb-1">📈 Improving</h2>
              <p class="text-sm text-gray-400 mb-4">Share of what interviewers expect that your answers cover.</p>
              @if (j.improving.length) {
                <ul class="space-y-3">
                  @for (t of j.improving; track t.topic) {
                    <li class="flex items-center gap-3">
                      <span class="text-sm w-36 shrink-0 truncate">{{ t.label }}</span>
                      <div class="flex-1 h-1.5 bg-surface-border rounded-full overflow-hidden">
                        <div class="h-full bg-amber-500 rounded-full" [style.width.%]="t.average_content"></div>
                      </div>
                      <span class="text-xs text-gray-400 w-10 text-right">{{ t.average_content }}%</span>
                    </li>
                  }
                </ul>
              } @else {
                <p class="text-sm text-gray-400">No weak topics in what you've practiced. 🎉</p>
              }
            </div>
          </section>
        }
        }
      }
    </div>
  `
})
export class JourneyComponent implements OnInit {
  private readonly practice = inject(PracticeService);

  readonly journey = signal<Journey | null>(null);
  readonly sessions = signal<PracticeSession[]>([]);
  readonly loading = signal(true);
  readonly error = signal<string | null>(null);

  readonly masteryNote = '75%+ content in at least 2 answers. These are no longer suggested as missions.';

  /** Consecutive days with practice, ending today or yesterday (local time). */
  readonly streak = computed(() => {
    const days = new Set(this.sessions().map((s) => this.dayKey(new Date(s.created_at))));
    const cursor = new Date();
    if (!days.has(this.dayKey(cursor))) cursor.setDate(cursor.getDate() - 1);
    let count = 0;
    while (days.has(this.dayKey(cursor))) {
      count++;
      cursor.setDate(cursor.getDate() - 1);
    }
    return count;
  });

  readonly thisWeek = computed(() => {
    const since = Date.now() - 7 * 24 * 60 * 60 * 1000;
    return this.sessions().filter((s) => new Date(s.created_at).getTime() >= since).length;
  });

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set(null);
    forkJoin({
      journey: this.practice.getJourney(),
      sessions: this.practice.listSessions().pipe(catchError(() => of([] as PracticeSession[])))
    }).subscribe({
      next: ({ journey, sessions }) => {
        this.journey.set(journey);
        this.sessions.set(sessions);
        this.loading.set(false);
      },
      error: () => {
        this.error.set('Could not load your journey. Please try again.');
        this.loading.set(false);
      }
    });
  }

  icon(m: JourneyMission): string {
    return MISSION_ICONS[m.kind] ?? '•';
  }

  stageDotClass(status: string): string {
    switch (status) {
      case 'done':
        return 'bg-emerald-500 text-white';
      case 'current':
        return 'bg-brand text-white';
      default:
        return 'bg-surface-border';
    }
  }

  private dayKey(d: Date): string {
    return `${d.getFullYear()}-${d.getMonth()}-${d.getDate()}`;
  }
}
