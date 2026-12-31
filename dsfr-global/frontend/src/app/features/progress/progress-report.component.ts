import { SkeletonCardComponent } from '../../shared/ui/skeleton-card.component';
import { I18nService } from '../../core/i18n/i18n.service';
import { Component, OnDestroy, OnInit, inject, signal } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';

import { DimScores, ProgressReport } from '../../core/models/practice.model';
import { PracticeService } from '../../core/services/practice.service';

interface DimRow {
  label: string;
  value: number;
  delta: number | null;
}

@Component({
  selector: 'app-progress-report',
  standalone: true,
  imports: [SkeletonCardComponent, RouterLink],
  template: `
    <div class="p-4 sm:p-8 max-w-5xl mx-auto">
      <a routerLink="/progress" class="text-sm text-gray-400 hover:text-gray-200">← All reports</a>

      @if (loading()) {
        <app-skeleton-card class="mt-6" [lines]="2" [bars]="true" />
      } @else if (error()) {
        <div class="card text-center py-12 mt-6">
          <p class="text-red-400 text-sm" role="alert">{{ error() }}</p>
        </div>
      } @else if (report()) {
        @if (report(); as r) {
          <header class="mt-4 mb-8">
            <h1 class="text-2xl font-bold">Progress report #{{ r.cycle }}</h1>
            <p class="text-gray-400 mt-1">
              Interviews {{ r.from_interview }}–{{ r.to_interview }} · {{ formatDate(r.period_start) }} – {{ formatDate(r.period_end) }}
              · {{ r.stats.answers }} answers
            </p>
          </header>

          <!-- Scores -->
          <section class="card mb-6">
            <div class="flex flex-col md:flex-row md:items-center gap-6">
              <div class="shrink-0">
                <p class="text-sm text-gray-400">Average score</p>
                <p class="text-5xl font-bold mt-1">{{ r.stats.averages.score }}<span class="text-xl text-gray-400">/100</span></p>
                @if (r.stats.previous) {
                  <p class="text-sm mt-2" [class]="deltaClass(r.stats.averages.score - r.stats.previous.score)">
                    {{ deltaText(r.stats.averages.score - r.stats.previous.score) }} vs your previous 10
                  </p>
                } @else {
                  <p class="text-sm text-gray-400 mt-2">Your first report — the baseline for the next ones.</p>
                }
              </div>
              <div class="flex-1 grid grid-cols-2 sm:grid-cols-4 gap-4 md:border-l md:border-surface-border md:pl-6">
                @for (d of dims(r); track d.label) {
                  <div>
                    <div class="flex justify-between text-sm"><span class="text-gray-300">{{ d.label }}</span><span class="font-semibold">{{ d.value }}</span></div>
                    <div class="h-1.5 bg-surface-border rounded-full mt-2 overflow-hidden">
                      <div class="h-full rounded-full" [class]="d.label === 'Content' ? 'bg-amber-400' : 'bg-brand'" [style.width.%]="d.value"></div>
                    </div>
                    @if (d.delta !== null) {
                      <p class="text-xs mt-1" [class]="deltaClass(d.delta)">{{ deltaText(d.delta) }}</p>
                    }
                  </div>
                }
              </div>
            </div>

            <!-- Evolution across the 10 interviews -->
            @if (r.stats.trend.length) {
              <div class="mt-8 pt-6 border-t border-surface-border">
                <p class="text-sm text-gray-400 mb-3">Score in each interview</p>
                <div class="flex items-end gap-2 h-32" role="img"
                     [attr.aria-label]="'Scores: ' + trendLabel(r)">
                  @for (p of r.stats.trend; track $index) {
                    <div class="flex-1 flex flex-col items-center justify-end h-full gap-1" [title]="p.job_title + ' · ' + p.score">
                      <span class="text-[11px] text-gray-400">{{ p.score }}</span>
                      <div class="w-full rounded-t bg-brand/70" [style.height.%]="p.score"></div>
                      <span class="text-[11px] text-gray-400">#{{ r.from_interview + $index }}</span>
                    </div>
                  }
                </div>
              </div>
            }
          </section>

          <!-- AI corrections -->
          <section class="mb-6">
            <div class="flex items-center justify-between gap-3 mb-3">
              <h2 class="font-semibold">✍️ Corrections of your weakest answers</h2>
              @if (r.corrections && !generating()) {
                <button class="text-sm text-gray-400 hover:text-gray-200" (click)="generate()">↻ Regenerate</button>
              }
            </div>

            @if (generating()) {
              <div class="card text-center py-12" aria-live="polite">
                <div class="inline-block h-8 w-8 border-2 border-brand border-t-transparent rounded-full animate-spin mb-4"></div>
                <p class="font-semibold">Correcting your {{ r.stats.weakest.length }} weakest answers…</p>
                <p class="text-gray-400 text-sm mt-1">Fixing the English, explaining each mistake and building your next goals. ~30 seconds.</p>
              </div>
            } @else if (r.corrections) {
              @if (r.corrections; as c) {
                @if (i18n.isForeignText(c.summary)) {
                  <p class="text-xs text-amber-300/90 mb-2">These corrections were written in English, before the site was in Portuguese. "Regenerate" writes them again in Portuguese.</p>
                }
                @if (c.summary) {
                  <div class="card mb-4 border-l-4 border-l-brand">
                    <p class="text-sm text-gray-200 leading-relaxed">{{ c.summary }}</p>
                  </div>
                }
                <div class="space-y-4">
                  @for (item of c.corrections; track $index) {
                    <article class="card">
                      <p class="text-sm font-medium mb-3" data-i18n-skip>{{ $index + 1 }}. {{ item.question }}</p>
                      <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
                        <div class="rounded-lg bg-red-500/5 border border-red-500/20 p-3">
                          <p class="text-[11px] uppercase tracking-wide text-red-300 mb-1">You said</p>
                          <p class="text-sm text-gray-300 italic" data-i18n-skip>“{{ item.you_said }}”</p>
                        </div>
                        <div class="rounded-lg bg-emerald-500/5 border border-emerald-500/20 p-3">
                          <div class="flex items-center justify-between mb-1">
                            <p class="text-[11px] uppercase tracking-wide text-emerald-300">Better</p>
                            <button class="text-xs text-gray-400 hover:text-gray-200" (click)="speak(item.corrected)"
                                    aria-label="Listen to the corrected answer">🔊 Listen</button>
                          </div>
                          <p class="text-sm text-gray-200" data-i18n-skip>{{ item.corrected }}</p>
                        </div>
                      </div>
                      @if (item.errors.length) {
                        <ul class="mt-3 space-y-2">
                          @for (e of item.errors; track $index) {
                            <li class="text-sm flex flex-col sm:flex-row sm:items-baseline gap-1 sm:gap-3">
                              <span class="shrink-0">
                                <span class="line-through text-red-300/90" data-i18n-skip>{{ e.wrong }}</span>
                                <span class="text-gray-400 mx-1">→</span>
                                <span class="text-emerald-300" data-i18n-skip>{{ e.right }}</span>
                              </span>
                              <span class="text-xs text-gray-400">{{ e.why }}</span>
                            </li>
                          }
                        </ul>
                      }
                    </article>
                  }
                </div>

                <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mt-6">
                  @if (c.tips.length) {
                    <div class="card">
                      <h3 class="font-semibold mb-3">💡 Tips for you</h3>
                      <ul class="space-y-2">
                        @for (tip of c.tips; track tip) {
                          <li class="text-sm text-gray-300 flex gap-2"><span class="text-brand">•</span><span>{{ tip }}</span></li>
                        }
                      </ul>
                    </div>
                  }
                  @if (c.focus_next.length) {
                    <div class="card border-l-4 border-l-emerald-500">
                      <h3 class="font-semibold mb-3">🎯 Goals for your next 10 interviews</h3>
                      <ol class="space-y-2">
                        @for (goal of c.focus_next; track goal; let i = $index) {
                          <li class="text-sm text-gray-300 flex gap-3"><span class="text-emerald-400 font-semibold">{{ i + 1 }}.</span><span>{{ goal }}</span></li>
                        }
                      </ol>
                    </div>
                  }
                </div>
              }
            } @else if (r.stats.weakest.length) {
              <div class="card text-center py-10">
                @if (genError()) {
                  <p class="text-red-400 text-sm mb-4" role="alert">{{ genError() }}</p>
                  @if (aiMissing()) {
                    <a routerLink="/ai-settings" class="text-brand hover:text-brand-hover text-sm block mb-4">Open AI Settings</a>
                  }
                } @else {
                  <p class="text-sm text-gray-400 mb-4">Your AI coach will correct your {{ r.stats.weakest.length }} weakest answers and explain each mistake.</p>
                }
                <button class="btn-primary" (click)="generate()"><span aria-hidden="true">✨</span>&ngsp;<span>{{ genError() ? 'Try again' : 'Generate corrections' }}</span></button>
              </div>
            } @else {
              <div class="card text-center py-8">
                <p class="text-sm text-gray-400">No recorded answers in this cycle to correct.</p>
              </div>
            }
          </section>

          <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-6">
            <!-- Recurring mistakes (computed) -->
            <section class="card">
              <h2 class="font-semibold mb-1">🔁 Mistakes you repeated</h2>
              <p class="text-sm text-gray-400 mb-4">Flagged by the scoring engine across these interviews.</p>
              @if (r.stats.recurring_issues.length) {
                <ul class="space-y-3">
                  @for (is of r.stats.recurring_issues; track is.tip) {
                    <li class="flex items-start gap-3">
                      <span class="text-[11px] uppercase tracking-wide px-1.5 py-0.5 rounded shrink-0 mt-0.5 w-16 text-center"
                            [class]="categoryClass(is.category)">{{ is.category }}</span>
                      <span class="text-sm text-gray-300 flex-1">{{ is.tip }}</span>
                      <span class="text-xs text-gray-400 shrink-0">{{ is.count }}×</span>
                    </li>
                  }
                </ul>
              } @else {
                <p class="text-sm text-gray-400">No repeated grammar or fluency mistakes detected. 🎉</p>
              }
            </section>

            <!-- Missed points -->
            <section class="card">
              <h2 class="font-semibold mb-1">🧩 Points you kept leaving out</h2>
              <p class="text-sm text-gray-400 mb-4">What interviewers expected and your answers didn't say.</p>
              @if (r.stats.missed_points.length) {
                <ul class="space-y-2.5">
                  @for (m of r.stats.missed_points; track m.point) {
                    <li class="flex items-start gap-3">
                      <span class="text-sm text-gray-300 flex-1" data-i18n-skip>{{ m.point }}
                        @if (m.topic) { <span class="text-xs text-gray-400">· {{ m.topic }}</span> }
                      </span>
                      <span class="text-xs text-gray-400 shrink-0">{{ m.count }}×</span>
                    </li>
                  }
                </ul>
              } @else {
                <p class="text-sm text-gray-400">You covered the expected points. 🎉</p>
              }
            </section>
          </div>

          <!-- Topics -->
          @if (r.stats.topics.length) {
            <section class="card mb-6">
              <h2 class="font-semibold mb-4">📊 Topics in this cycle</h2>
              <ul class="space-y-3">
                @for (t of r.stats.topics; track t.topic) {
                  <li class="flex items-center gap-3">
                    <span class="text-sm w-40 shrink-0 truncate">{{ t.label }}</span>
                    <div class="flex-1 h-1.5 bg-surface-border rounded-full overflow-hidden">
                      <div class="h-full rounded-full" [class]="t.content >= 75 ? 'bg-emerald-500' : 'bg-amber-500'" [style.width.%]="t.content"></div>
                    </div>
                    <span class="text-xs text-gray-400 w-24 text-right">{{ t.content }}% · {{ t.answers }} ans.</span>
                    @if (t.content < 75) {
                      <a [routerLink]="['/interviews']" [queryParams]="{ topics: t.topic, focus: 'technical' }"
                         class="text-xs text-brand hover:text-brand-hover shrink-0">Drill</a>
                    }
                  </li>
                }
              </ul>
            </section>
          }

          <!-- Best answer -->
          @if (r.stats.best; as b) {
            <section class="card mb-8 border-l-4 border-l-emerald-500">
              <h2 class="font-semibold mb-1">🏆 Your best answer ({{ b.score }}/100)</h2>
              @if (b.question) { <p class="text-sm text-gray-400 mb-2" data-i18n-skip>{{ b.question }}</p> }
              <p class="text-sm text-gray-200 italic" data-i18n-skip>“{{ b.transcript }}”</p>
            </section>
          }

          <div class="text-center">
            <a routerLink="/interviews" class="btn-primary inline-block">Start the next 10 →</a>
          </div>
        }
      }
    </div>
  `
})
export class ProgressReportComponent implements OnInit, OnDestroy {
  readonly i18n = inject(I18nService);
  private readonly practice = inject(PracticeService);
  private readonly route = inject(ActivatedRoute);

  readonly report = signal<ProgressReport | null>(null);
  readonly loading = signal(true);
  readonly error = signal<string | null>(null);
  readonly generating = signal(false);
  readonly genError = signal<string | null>(null);
  readonly aiMissing = signal(false);

  ngOnInit(): void {
    const id = this.route.snapshot.paramMap.get('id') ?? '';
    this.practice.getProgressReport(id).subscribe({
      next: (r) => {
        this.report.set(r);
        this.loading.set(false);
        // The corrections are the point of the report: make them on first open.
        if (!r.corrections && r.stats.weakest.length) this.generate();
      },
      error: (err) => {
        this.loading.set(false);
        this.error.set(err.status === 404 ? 'Report not found.' : 'Could not load the report.');
      }
    });
  }

  ngOnDestroy(): void {
    speechSynthesis.cancel();
  }

  generate(): void {
    const r = this.report();
    if (!r) return;
    this.generating.set(true);
    this.genError.set(null);
    this.aiMissing.set(false);
    this.practice.generateReportCorrections(r.id).subscribe({
      next: (updated) => {
        this.report.set(updated);
        this.generating.set(false);
      },
      error: (err) => {
        this.generating.set(false);
        if (err.status === 503) {
          this.aiMissing.set(true);
          this.genError.set('AI is not configured. Connect your API key to get the corrections.');
        } else {
          this.genError.set(err.error?.error ?? 'Could not generate the corrections. Please try again.');
        }
      }
    });
  }

  dims(r: ProgressReport): DimRow[] {
    const a = r.stats.averages;
    const p: DimScores | null = r.stats.previous;
    const row = (label: string, key: keyof DimScores): DimRow => ({
      label,
      value: a[key],
      delta: p ? a[key] - p[key] : null
    });
    return [row('Fluency', 'fluency'), row('Grammar', 'grammar'), row('Vocabulary', 'vocabulary'), row('Content', 'content')];
  }

  deltaText(d: number): string {
    if (d === 0) return '= same';
    return d > 0 ? `▲ +${d}` : `▼ ${d}`;
  }

  deltaClass(d: number): string {
    return d > 0 ? 'text-emerald-400' : d < 0 ? 'text-red-400' : 'text-gray-400';
  }

  categoryClass(cat: string): string {
    switch (cat) {
      case 'grammar':
        return 'bg-red-500/15 text-red-300';
      case 'fluency':
        return 'bg-amber-500/15 text-amber-300';
      default:
        return 'bg-surface-border text-gray-300';
    }
  }

  trendLabel(r: ProgressReport): string {
    return r.stats.trend.map((p, i) => `#${r.from_interview + i} ${p.score}`).join(', ');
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
