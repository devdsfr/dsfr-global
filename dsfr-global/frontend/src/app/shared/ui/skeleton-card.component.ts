import { Component, computed, input } from '@angular/core';

/**
 * Loading placeholder shaped like content (a title and text lines), so a page
 * that is still loading never looks like an empty card or a real value.
 */
@Component({
  selector: 'app-skeleton-card',
  standalone: true,
  host: { class: 'block' },
  template: `
    <div class="card animate-pulse" aria-busy="true" [attr.aria-label]="label()">
      <div class="h-3 w-24 rounded bg-surface-border mb-4"></div>
      @if (heading()) { <div class="h-5 w-56 max-w-full rounded bg-surface-border mb-4"></div> }
      <div class="space-y-2.5">
        @for (w of widths(); track $index) {
          <div class="h-2.5 rounded bg-surface-border/80" [style.width.%]="w"></div>
        }
      </div>
      @if (bars()) {
        <div class="flex items-end gap-2 h-20 mt-5">
          @for (h of [60, 85, 45, 70, 55, 90, 65]; track $index) {
            <div class="flex-1 rounded-t bg-surface-border/80" [style.height.%]="h"></div>
          }
        </div>
      }
    </div>
  `
})
export class SkeletonCardComponent {
  readonly lines = input(3);
  readonly heading = input(true);
  readonly bars = input(false);
  readonly label = input('Loading');
  readonly widths = computed(() => Array.from({ length: this.lines() }, (_, i) => [92, 78, 85, 64, 88, 70][i % 6]));
}
