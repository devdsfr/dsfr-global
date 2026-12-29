import { Component, input } from '@angular/core';
import { RouterLink } from '@angular/router';

import { ProgressCounter } from '../../core/models/practice.model';

/** "7/10 interviews to your next progress report", with one dot per interview. */
@Component({
  selector: 'app-progress-counter',
  standalone: true,
  imports: [RouterLink],
  template: `
    @if (counter(); as c) {
      @if (c.just_completed && c.report_id) {
        <div class="card border-l-4 border-l-emerald-500 flex flex-col sm:flex-row sm:items-center gap-4">
          <span class="text-3xl" aria-hidden="true">🏁</span>
          <div class="flex-1">
            <p class="font-semibold">{{ c.total }} interviews done — your progress report is ready!</p>
            <p class="text-sm text-gray-400 mt-0.5">See how you evolved, the mistakes you repeat and corrected versions of your weakest answers.</p>
          </div>
          <a [routerLink]="['/progress', c.report_id]" class="btn-primary text-sm text-center shrink-0">Open my report</a>
        </div>
      } @else {
        <div class="flex flex-col sm:flex-row sm:items-center gap-3" [class.card]="boxed()">
          <div class="flex gap-1.5" role="img" [attr.aria-label]="c.in_cycle + ' of ' + c.cycle_size + ' interviews done in this cycle'">
            @for (dot of dots(c.cycle_size); track dot) {
              <span class="h-2.5 w-2.5 rounded-full" [class]="dot < c.in_cycle ? 'bg-brand' : 'bg-surface-border'"></span>
            }
          </div>
          <p class="text-sm text-gray-300">
            <span class="font-semibold">{{ c.in_cycle }}/{{ c.cycle_size }}</span>
            <span class="text-gray-400">
              — {{ c.next_in }} {{ c.next_in === 1 ? 'interview' : 'interviews' }} to your next progress report
            </span>
            @if (c.report_id) {
              · <a [routerLink]="['/progress', c.report_id]" class="text-brand hover:text-brand-hover">last report</a>
            }
          </p>
        </div>
      }
    }
  `
})
export class ProgressCounterComponent {
  readonly counter = input<ProgressCounter | null | undefined>(null);
  readonly boxed = input(false);

  dots(n: number): number[] {
    return Array.from({ length: n }, (_, i) => i);
  }
}
