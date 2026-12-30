import { I18nService } from '../../core/i18n/i18n.service';
import { Component, OnDestroy, OnInit, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { of } from 'rxjs';
import { catchError } from 'rxjs/operators';

import { GapReport, GapStatus, Job } from '../../core/models/practice.model';
import { PracticeService } from '../../core/services/practice.service';

@Component({
  selector: 'app-gap-analysis',
  standalone: true,
  imports: [RouterLink],
  template: `
    <div class="p-4 sm:p-8 max-w-5xl mx-auto">
      <header class="mb-8">
        <h1 class="text-2xl font-bold">GAP Analysis</h1>
        <p class="text-gray-400 mt-1">
          Your real compatibility with a target job — technical and linguistic — and exactly
          what stands between you and the offer.
        </p>
      </header>

      @if (loading()) {
        <div class="card h-32 animate-pulse"></div>
      } @else if (jobs().length === 0) {
        <div class="card text-center py-14">
          <p class="text-4xl mb-3" aria-hidden="true">🎯</p>
          <p class="font-semibold mb-1">Add a target job first</p>
          <p class="text-gray-400 text-sm mb-6">The analysis compares your resume with one of your target jobs. Add one by hand, or find openings in Source Job and import them.</p>
          <div class="flex flex-wrap justify-center gap-3">
            <a routerLink="/job" class="btn-primary inline-block">Add a target job</a>
            <a routerLink="/source-job" class="btn-secondary inline-block">Find jobs in Source Job</a>
          </div>
        </div>
      } @else {
        <div class="card mb-6">
          <p class="text-xs text-gray-400 mb-3">
            <span>Source: your target jobs —</span>&ngsp;<strong class="text-gray-200">{{ jobs().length }}</strong>&ngsp;<span>{{ jobs().length === 1 ? 'job' : 'jobs' }}</span><span>, added by hand or imported from Source Job.</span>&ngsp;<span>Each analysis compares your resume with one of them.</span>&ngsp;<a routerLink="/job" class="text-brand hover:text-brand-hover">Add a target job</a>&ngsp;<span aria-hidden="true">·</span>&ngsp;<a routerLink="/source-job" class="text-brand hover:text-brand-hover">Find jobs in Source Job</a>
          </p>
          <label class="label" for="gapJob">Analyze for</label>
          <div class="flex flex-col sm:flex-row gap-3">
            <select id="gapJob" class="input flex-1" [value]="selectedJobId()"
                    (change)="onJobChange($any($event.target).value)" [disabled]="generating()">
              @for (job of jobs(); track job.id) {
                <option [value]="job.id">{{ job.title }}@if (job.company) { — {{ job.company }} }</option>
              }
            </select>
            <button class="btn-primary shrink-0" (click)="generate()" [disabled]="generating()">
              {{ generating() ? 'Analyzing…' : (report() ? '↻ Re-analyze' : '🔍 Run GAP analysis') }}
            </button>
          </div>
          @if (jobById(selectedJobId()); as sj) {
            <p class="text-xs text-gray-400 mt-2">
              📄 Resume: {{ sj.has_tailored_resume ? 'tailored for this job' : 'your base resume' }}
              · <a [routerLink]="['/tailor']" [queryParams]="{ job: sj.id }" class="text-brand hover:text-brand-hover">
                {{ sj.has_tailored_resume ? 'Re-match' : 'Tailor it in Resume Match' }}</a>
            </p>
          }
          @if (error()) { <p class="text-red-400 text-sm mt-3" role="alert">{{ error() }}</p> }
        </div>

        @if (generating()) {
          <div class="card text-center py-16" aria-live="polite">
            <div class="inline-block h-8 w-8 border-2 border-brand border-t-transparent rounded-full animate-spin mb-4"></div>
            <p class="font-semibold">Comparing your resume with the job…</p>
            <p class="text-gray-400 text-sm mt-1">Skills, missing technologies, vocabulary and soft skills. ~30 seconds.</p>
          </div>
        } @else if (report()) {
        @if (report(); as r) {
          <!-- Compatibility -->
          <section class="card mb-6">
            <div class="flex flex-col md:flex-row md:items-center gap-6">
              <div class="flex items-center gap-5">
                <div class="relative h-28 w-28 shrink-0" role="img"
                     [attr.aria-label]="r.overall + '% overall match'">
                  <svg viewBox="0 0 36 36" class="h-28 w-28 -rotate-90">
                    <circle cx="18" cy="18" r="15.9" fill="none" class="stroke-surface-border" stroke-width="3" />
                    <circle cx="18" cy="18" r="15.9" fill="none" [attr.class]="ringClass(r.overall)" stroke-width="3"
                            stroke-linecap="round" [attr.stroke-dasharray]="r.overall + ' 100'" />
                  </svg>
                  <span class="absolute inset-0 flex items-center justify-center text-2xl font-bold">{{ r.overall }}%</span>
                </div>
                <div>
                  <p class="text-lg font-semibold">{{ r.overall }}% match for {{ jobById(r.job_id)?.title }}</p>
                  <p class="text-sm text-gray-400 mt-1">{{ verdict(r.overall) }}</p>
                  @if (!r.linguistic.measured) {
                    <p class="text-xs text-amber-300/90 mt-2">Technical only — your English isn't measured yet.</p>
                  }
                </div>
              </div>

              <div class="flex-1 grid grid-cols-1 sm:grid-cols-2 gap-4 md:border-l md:border-surface-border md:pl-6">
                <div>
                  <div class="flex justify-between text-sm"><span class="text-gray-300">Technical</span><span class="font-semibold">{{ r.technical }}%</span></div>
                  <div class="h-1.5 bg-surface-border rounded-full mt-2 overflow-hidden">
                    <div class="h-full bg-brand rounded-full" [style.width.%]="r.technical"></div>
                  </div>
                  <p class="text-xs text-gray-400 mt-1.5">Your resume against the job's requirements.</p>
                </div>
                <div>
                  @if (r.linguistic.measured) {
                    <div class="flex justify-between text-sm"><span class="text-gray-300">Linguistic</span><span class="font-semibold">{{ r.linguistic.score }}%</span></div>
                    <div class="h-1.5 bg-surface-border rounded-full mt-2 overflow-hidden">
                      <div class="h-full bg-emerald-500 rounded-full" [style.width.%]="r.linguistic.score"></div>
                    </div>
                    <p class="text-xs text-gray-400 mt-1.5">
                      From {{ r.linguistic.answers }} spoken answers · fluency {{ r.linguistic.fluency }} ·
                      grammar {{ r.linguistic.grammar }} · vocabulary {{ r.linguistic.vocabulary }}
                    </p>
                  } @else {
                    <div class="flex justify-between text-sm"><span class="text-gray-300">Linguistic</span><span class="text-gray-400">—</span></div>
                    <div class="h-1.5 bg-surface-border rounded-full mt-2"></div>
                    <p class="text-xs text-gray-400 mt-1.5">
                      Measured from what you actually say.
                      <a [routerLink]="['/interviews']" [queryParams]="{ job: r.job_id }" class="text-brand hover:text-brand-hover">Do a mock interview</a>
                      to unlock it.
                    </p>
                  }
                </div>
              </div>
            </div>
            @if (i18n.isForeignText(r.content.summary)) {
              <p class="text-xs text-amber-300/90 mt-6 pt-5 border-t border-surface-border">
                <span>This analysis was written in English, before the site was in Portuguese.</span>&ngsp;<button type="button" class="underline" (click)="generate()" [disabled]="generating()">Re-analyze in Portuguese</button>
              </p>
            }
            @if (r.content.summary) {
              <p class="text-sm text-gray-300 leading-relaxed mt-6 pt-5 border-t border-surface-border">{{ r.content.summary }}</p>
            }
            <p class="text-xs text-gray-400 mt-3">Analyzed {{ formatDate(r.created_at) }}. The linguistic score updates as you practice.</p>
          </section>

          <!-- Requirements -->
          <section class="card mb-6">
            <h2 class="font-semibold mb-4">📋 Job requirements vs. your resume</h2>
            <ul class="divide-y divide-surface-border">
              @for (s of r.content.skills; track s.skill) {
                <li class="py-3 flex flex-col sm:flex-row sm:items-start gap-2 sm:gap-4">
                  <span class="text-xs font-medium px-2 py-0.5 rounded-full w-fit sm:w-20 text-center shrink-0 sm:mt-0.5" [class]="badgeClass(s.status)">
                    {{ statusLabel(s.status) }}
                  </span>
                  <div class="min-w-0">
                    <p class="text-sm font-medium" data-i18n-skip>{{ s.skill }}</p>
                    @if (s.evidence) { <p class="text-xs text-gray-400 mt-0.5">{{ s.evidence }}</p> }
                  </div>
                </li>
              }
            </ul>
          </section>

          <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-6">
            <!-- Missing technologies -->
            <section class="card">
              <h2 class="font-semibold mb-4">🧩 Missing technologies</h2>
              @if (r.content.missing_technologies.length) {
                <ul class="space-y-4">
                  @for (t of r.content.missing_technologies; track t.name) {
                    <li>
                      <div class="flex items-center gap-2">
                        <span class="text-sm font-medium">{{ t.name }}</span>
                        <span class="text-[11px] uppercase tracking-wide px-1.5 py-0.5 rounded"
                              [class]="t.importance === 'must' ? 'bg-red-500/15 text-red-300' : 'bg-surface-border text-gray-300'">
                          {{ t.importance === 'must' ? 'Must have' : 'Nice to have' }}
                        </span>
                      </div>
                      <p class="text-xs text-gray-400 mt-1">{{ t.how_to_close }}</p>
                    </li>
                  }
                </ul>
              } @else {
                <p class="text-sm text-gray-400">Nothing missing — your resume covers the job's stack.</p>
              }
            </section>

            <!-- Soft skills -->
            <section class="card">
              <h2 class="font-semibold mb-4">🤝 Soft skills they expect</h2>
              <ul class="space-y-4">
                @for (s of r.content.soft_skills; track s.skill) {
                  <li>
                    <div class="flex items-center gap-2">
                      <span class="text-sm font-medium" data-i18n-skip>{{ s.skill }}</span>
                      <span class="text-[11px] px-1.5 py-0.5 rounded-full" [class]="badgeClass(s.status)">{{ statusLabel(s.status) }}</span>
                    </div>
                    <p class="text-xs text-gray-400 mt-1">{{ s.tip }}</p>
                  </li>
                }
              </ul>
            </section>
          </div>

          <!-- Vocabulary -->
          @if (r.content.vocabulary.length) {
            <section class="mb-6">
              <h2 class="font-semibold mb-1">🗣 Vocabulary for this interview</h2>
              <p class="text-sm text-gray-400 mb-3">Terms you should be able to use naturally when talking about your work.</p>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                @for (v of r.content.vocabulary; track v.term) {
                  <div class="card !p-4">
                    <div class="flex items-start justify-between gap-2">
                      <p class="font-medium text-brand-hover" data-i18n-skip>{{ v.term }}</p>
                      <button class="text-xs text-gray-400 hover:text-gray-200 shrink-0" (click)="speak(v.term + '. ' + v.example)"
                              [attr.aria-label]="'Listen to ' + v.term">🔊</button>
                    </div>
                    <p class="text-xs text-gray-400 mt-1">{{ v.meaning }}</p>
                    <p class="text-sm text-gray-200 mt-2 italic" data-i18n-skip>“{{ v.example }}”</p>
                  </div>
                }
              </div>
            </section>
          }

          <!-- Weak practice topics (real data) -->
          @if (r.weak_topics.length) {
            <section class="card mb-6 border-l-4 border-l-amber-500">
              <h2 class="font-semibold mb-1">🎙 Where your interview answers fall short</h2>
              <p class="text-sm text-gray-400 mb-4">From your scored mock-interview answers — share of what interviewers expect that you actually said.</p>
              <ul class="space-y-3">
                @for (t of r.weak_topics; track t.topic) {
                  <li class="flex items-center gap-3">
                    <span class="text-sm w-40 shrink-0 truncate">{{ t.label }}</span>
                    <div class="flex-1 h-1.5 bg-surface-border rounded-full overflow-hidden">
                      <div class="h-full bg-amber-500 rounded-full" [style.width.%]="t.average_content"></div>
                    </div>
                    <span class="text-xs text-gray-400 w-10 text-right">{{ t.average_content }}%</span>
                    <a [routerLink]="['/interviews']" [queryParams]="{ job: r.job_id, topics: t.topic, focus: 'technical' }"
                       class="text-xs text-brand hover:text-brand-hover shrink-0">Drill</a>
                  </li>
                }
              </ul>
            </section>
          }

          <!-- Action plan -->
          @if (r.content.action_plan.length) {
            <section class="card border-l-4 border-l-brand">
              <h2 class="font-semibold mb-3">🚀 Action plan</h2>
              <ol class="space-y-2">
                @for (step of r.content.action_plan; track step; let i = $index) {
                  <li class="text-sm text-gray-300 flex gap-3">
                    <span class="text-brand font-semibold shrink-0">{{ i + 1 }}.</span><span>{{ step }}</span>
                  </li>
                }
              </ol>
              <a routerLink="/journey" class="inline-block mt-5 text-sm text-brand hover:text-brand-hover">See your step-by-step path in My Journey →</a>
            </section>
          }
        }
        } @else {
          <div class="card text-center py-12">
            <p class="text-4xl mb-3" aria-hidden="true">🔍</p>
            <p class="font-semibold mb-1">No analysis for this job yet</p>
            <p class="text-gray-400 text-sm">Run it to see your compatibility and what is missing.</p>
          </div>
        }
      }
    </div>
  `
})
export class GapAnalysisComponent implements OnInit, OnDestroy {
  readonly i18n = inject(I18nService);
  private readonly practice = inject(PracticeService);

  readonly jobs = signal<Job[]>([]);
  readonly selectedJobId = signal('');
  readonly report = signal<GapReport | null>(null);
  readonly loading = signal(true);
  readonly generating = signal(false);
  readonly error = signal<string | null>(null);

  ngOnInit(): void {
    this.practice.listJobs().pipe(catchError(() => of([] as Job[]))).subscribe((jobs) => {
      this.jobs.set(jobs);
      this.loading.set(false);
      const active = jobs.find((j) => j.is_active) ?? jobs[0];
      if (active) {
        this.selectedJobId.set(active.id);
        this.load(active.id);
      }
    });
  }

  ngOnDestroy(): void {
    speechSynthesis.cancel();
  }

  jobById(id: string): Job | undefined {
    return this.jobs().find((j) => j.id === id);
  }

  onJobChange(id: string): void {
    this.selectedJobId.set(id);
    this.report.set(null);
    this.error.set(null);
    this.load(id);
  }

  private load(jobId: string): void {
    this.practice.getGap(jobId).pipe(catchError(() => of(null))).subscribe((r) => {
      if (this.selectedJobId() === jobId) this.report.set(r);
    });
  }

  generate(): void {
    const jobId = this.selectedJobId();
    if (!jobId) return;
    this.generating.set(true);
    this.error.set(null);
    this.practice.generateGap(jobId).subscribe({
      next: (r) => {
        this.generating.set(false);
        this.report.set(r);
      },
      error: (err) => {
        this.generating.set(false);
        if (err.status === 503) {
          this.error.set('AI is not configured. Connect your API key in AI Settings.');
        } else if (err.status === 404) {
          this.error.set('Add your resume first — the analysis needs it.');
        } else {
          this.error.set(err.error?.error ?? 'Could not run the analysis. Please try again.');
        }
      }
    });
  }

  verdict(score: number): string {
    if (score >= 85) return 'Strong match — focus on interview performance.';
    if (score >= 70) return 'Competitive — close the main gaps below and apply.';
    if (score >= 50) return 'Within reach — a few targeted gaps to close first.';
    return 'Far for now — use the action plan before applying.';
  }

  ringClass(score: number): string {
    if (score >= 70) return 'stroke-emerald-500';
    if (score >= 50) return 'stroke-amber-500';
    return 'stroke-red-500';
  }

  badgeClass(status: GapStatus): string {
    switch (status) {
      case 'strong':
        return 'bg-emerald-500/15 text-emerald-300';
      case 'partial':
        return 'bg-amber-500/15 text-amber-300';
      default:
        return 'bg-red-500/15 text-red-300';
    }
  }

  statusLabel(status: GapStatus): string {
    return status === 'strong' ? 'Strong' : status === 'partial' ? 'Partial' : 'Missing';
  }

  formatDate(iso: string): string {
    return this.i18n.formatDate(iso);
  }

  speak(text: string): void {
    speechSynthesis.cancel();
    const u = new SpeechSynthesisUtterance(text);
    u.lang = 'en-US';
    u.rate = 0.95;
    const voice = speechSynthesis.getVoices().find((v) => v.lang.startsWith('en'));
    if (voice) u.voice = voice;
    speechSynthesis.speak(u);
  }
}
