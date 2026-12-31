import { SkeletonCardComponent } from '../../shared/ui/skeleton-card.component';
import { Component, OnInit, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { forkJoin } from 'rxjs';

import { FlowDay, ModuleProgress, ProgressModule } from '../../core/models/progression.model';
import { ProgressionService } from '../../core/services/progression.service';
import { FlowChartComponent } from '../../shared/progression/flow-chart.component';
import { LevelPanelComponent } from '../../shared/progression/level-panel.component';
import { LEVELS } from '../../shared/progression/scaffold';

const MODULES: { id: ProgressModule; title: string; link: string; icon: string }[] = [
  { id: 'daily', title: 'Daily Practice', link: '/daily', icon: '🗣️' },
  { id: 'interview', title: 'Mock interview', link: '/interviews', icon: '🎤' },
  { id: 'resume', title: 'Resume Talk · Pitch', link: '/resume-talk', icon: '🎙️' }
];

/**
 * One view of the shared progression engine: the level of every module, what
 * is missing to move up, and each module's flow over time.
 */
@Component({
  selector: 'app-flow',
  standalone: true,
  imports: [SkeletonCardComponent, RouterLink, LevelPanelComponent, FlowChartComponent],
  template: `
    <div class="p-4 sm:p-8 max-w-6xl mx-auto">
      <header class="mb-6">
        <h1 class="text-2xl font-bold">Flow Levels</h1>
        <p class="text-gray-400 mt-1 text-sm max-w-3xl">
          The same method in every module: the draft is withdrawn step by step — full draft, partial draft, anchors,
          then nothing — and the level goes up by itself when your flow is consistent. Each module keeps its own level.
        </p>
        <ol class="flex flex-wrap gap-2 mt-3 text-xs">
          @for (l of levels; track l.value) {
            <li class="px-2.5 py-1 rounded-full border border-surface-border text-gray-300">
              <span>{{ l.value }}.</span>&ngsp;<span>{{ l.icon }}</span>&ngsp;<span>{{ l.label }}</span>
            </li>
          }
        </ol>
      </header>

      @if (loading()) {
        <div class="grid gap-6">@for (m of modules; track m.id) { <div class="grid lg:grid-cols-2 gap-6"><app-skeleton-card [lines]="5" /><app-skeleton-card [lines]="1" [bars]="true" /></div> }</div>
      } @else {
        <div class="space-y-8">
          @for (m of modules; track m.id) {
            <section class="grid lg:grid-cols-2 gap-6" [attr.aria-label]="m.title">
              <div class="space-y-2">
                <app-level-panel [progress]="progress()[m.id] ?? null" [title]="m.title" (progressChange)="update($event)" />
                <a [routerLink]="m.link" class="text-sm text-brand hover:text-brand-hover">Train now →</a>
              </div>
              <div class="card">
                <div class="flex items-center justify-between mb-2">
                  <h2 class="font-semibold text-sm">Flow history</h2>
                  <span class="text-xs text-gray-400">Last 90 days</span>
                </div>
                <app-flow-chart [days]="history()[m.id] ?? []" />
              </div>
            </section>
          }
        </div>
      }
      @if (error()) { <p class="text-sm text-red-300 mt-4" role="alert">{{ error() }}</p> }
    </div>
  `
})
export class FlowComponent implements OnInit {
  private readonly api = inject(ProgressionService);

  readonly modules = MODULES;
  readonly levels = LEVELS;
  readonly loading = signal(true);
  readonly error = signal('');
  readonly progress = signal<Partial<Record<ProgressModule, ModuleProgress>>>({});
  readonly history = signal<Partial<Record<ProgressModule, FlowDay[]>>>({});

  ngOnInit(): void {
    forkJoin({
      all: this.api.all(),
      daily: this.api.history('daily'),
      interview: this.api.history('interview'),
      resume: this.api.history('resume')
    }).subscribe({
      next: ({ all, daily, interview, resume }) => {
        this.loading.set(false);
        this.progress.set(Object.fromEntries(all.map((p) => [p.module, p])));
        this.history.set({ daily: daily.days, interview: interview.days, resume: resume.days });
      },
      error: (e) => {
        this.loading.set(false);
        this.error.set(e?.error?.error ?? 'Could not load your flow levels.');
      }
    });
  }

  update(p: ModuleProgress): void {
    this.progress.update((all) => ({ ...all, [p.module]: p }));
  }
}
