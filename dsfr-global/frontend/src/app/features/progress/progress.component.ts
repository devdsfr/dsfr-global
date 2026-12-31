import { SkeletonCardComponent } from '../../shared/ui/skeleton-card.component';
import { I18nService } from '../../core/i18n/i18n.service';
import { Component, OnInit, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';

import { ProgressOverview } from '../../core/models/practice.model';
import { PracticeService } from '../../core/services/practice.service';
import { ProgressCounterComponent } from './progress-counter.component';

@Component({
  selector: 'app-progress',
  standalone: true,
  imports: [SkeletonCardComponent, RouterLink, ProgressCounterComponent],
  template: `
    <div class="p-4 sm:p-8 max-w-4xl mx-auto">
      <header class="mb-8">
        <h1 class="text-2xl font-bold">Progress Reports</h1>
        <p class="text-gray-400 mt-1">
          Every 10 mock interviews you get a report: how you evolved, the mistakes you keep making,
          and corrected versions of your weakest answers.
        </p>
      </header>

      @if (loading()) {
        <app-skeleton-card class="mb-6" [lines]="1" [heading]="false" />
        <app-skeleton-card [lines]="3" />
      } @else if (error()) {
        <div class="card text-center py-12">
          <p class="text-red-400 text-sm mb-4" role="alert">{{ error() }}</p>
          <button class="btn-primary" (click)="load()">Try again</button>
        </div>
      } @else if (overview()) {
        @if (overview(); as o) {
          <section class="mb-8">
            <app-progress-counter [counter]="o.counter" [boxed]="true" />
          </section>

          @if (o.reports.length) {
            <ul class="space-y-3">
              @for (r of o.reports; track r.id) {
                <li>
                  <a [routerLink]="['/progress', r.id]"
                     class="card !p-4 flex items-center gap-4 hover:border-brand transition-colors">
                    <div class="h-12 w-12 shrink-0 rounded-xl bg-brand/15 text-brand flex items-center justify-center font-bold">
                      #{{ r.cycle }}
                    </div>
                    <div class="flex-1 min-w-0">
                      <p class="font-medium">Interviews {{ r.from_interview }}–{{ r.to_interview }}</p>
                      <p class="text-xs text-gray-400 mt-0.5">
                        {{ formatDate(r.period_start) }} – {{ formatDate(r.period_end) }}
                        · {{ r.has_corrections ? 'corrections ready' : 'corrections not generated yet' }}
                      </p>
                    </div>
                    <div class="text-right shrink-0">
                      <p class="text-xl font-bold">{{ r.score }}<span class="text-sm text-gray-400">/100</span></p>
                      @if (r.delta !== null) {
                        <p class="text-xs" [class]="r.delta >= 0 ? 'text-emerald-400' : 'text-red-400'">
                          {{ r.delta >= 0 ? '▲ +' : '▼ ' }}{{ r.delta }} vs previous
                        </p>
                      } @else {
                        <p class="text-xs text-gray-400">first report</p>
                      }
                    </div>
                  </a>
                </li>
              }
            </ul>
          } @else {
            <div class="card text-center py-14">
              <p class="text-4xl mb-3" aria-hidden="true">🏁</p>
              <p class="font-semibold mb-1">Your first report unlocks at 10 interviews</p>
              <p class="text-gray-400 text-sm mb-6">
                {{ o.counter.next_in }} to go. Every completed mock interview counts, including replays.
              </p>
              <a routerLink="/interviews" class="btn-primary inline-block">Practice an interview</a>
            </div>
          }
        }
      }
    </div>
  `
})
export class ProgressComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly practice = inject(PracticeService);

  readonly overview = signal<ProgressOverview | null>(null);
  readonly loading = signal(true);
  readonly error = signal<string | null>(null);

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set(null);
    this.practice.getProgress().subscribe({
      next: (o) => {
        this.overview.set(o);
        this.loading.set(false);
      },
      error: () => {
        this.error.set('Could not load your progress. Please try again.');
        this.loading.set(false);
      }
    });
  }

  formatDate(iso: string): string {
    return this.i18n.formatDate(iso, { day: 'numeric', month: 'short' });
  }
}
