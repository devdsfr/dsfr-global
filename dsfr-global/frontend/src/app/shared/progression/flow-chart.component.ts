import { Component, computed, input } from '@angular/core';

import { FlowDay } from '../../core/models/progression.model';

interface Point { x: number; y: number; day: FlowDay; }

const W = 640, H = 180, PAD_L = 28, PAD_R = 8, PAD_T = 10, PAD_B = 22;
const LEVEL_COLORS = ['', '#94a3b8', '#60a5fa', '#a78bfa', '#34d399'];

/** Daily average flow (solid) and score (dashed) over time, dots coloured by level. */
@Component({
  selector: 'app-flow-chart',
  standalone: true,
  template: `
    @if (points().length) {
      <svg [attr.viewBox]="'0 0 ' + W + ' ' + H" class="w-full h-auto" role="img" [attr.aria-label]="summary()">
        @for (g of grid; track g) {
          <line [attr.x1]="PAD_L" [attr.x2]="W - PAD_R" [attr.y1]="yOf(g)" [attr.y2]="yOf(g)" stroke="currentColor" class="text-surface-border" stroke-width="1" />
          <text [attr.x]="PAD_L - 6" [attr.y]="yOf(g) + 3" text-anchor="end" class="fill-gray-400" font-size="9">{{ g }}</text>
        }
        <polyline [attr.points]="scoreLine()" fill="none" stroke="#fbbf24" stroke-width="1.5" stroke-dasharray="4 3" opacity="0.8" />
        <polyline [attr.points]="flowLine()" fill="none" stroke="#818cf8" stroke-width="2" />
        @for (p of points(); track p.day.day) {
          <circle [attr.cx]="p.x" [attr.cy]="p.y" r="3.5" [attr.fill]="color(p.day.max_level)">
            <title>{{ label(p.day) }}</title>
          </circle>
        }
        <text [attr.x]="PAD_L" [attr.y]="H - 6" class="fill-gray-400" font-size="9">{{ first() }}</text>
        <text [attr.x]="W - PAD_R" [attr.y]="H - 6" text-anchor="end" class="fill-gray-400" font-size="9">{{ last() }}</text>
      </svg>
      <div class="flex flex-wrap gap-x-4 gap-y-1 text-xs text-gray-400 mt-1">
        <span><span class="inline-block w-4 h-0.5 bg-indigo-400 align-middle mr-1"></span><span>Flow</span></span>
        <span><span class="inline-block w-4 border-t border-dashed border-amber-400 align-middle mr-1"></span><span>Score</span></span>
        @for (l of [1, 2, 3, 4]; track l) {
          <span><span class="inline-block w-2.5 h-2.5 rounded-full align-middle mr-1" [style.background]="color(l)"></span><span>Level</span>&ngsp;<span>{{ l }}</span></span>
        }
      </div>
    } @else {
      <p class="text-sm text-gray-400 py-6 text-center">No practice in this period yet.</p>
    }
  `
})
export class FlowChartComponent {
  readonly days = input<FlowDay[]>([]);
  protected readonly W = W;
  protected readonly H = H;
  protected readonly PAD_L = PAD_L;
  protected readonly PAD_R = PAD_R;
  protected readonly grid = [0, 25, 50, 75, 100];

  readonly points = computed<Point[]>(() => {
    const d = this.days();
    if (!d.length) return [];
    const t0 = this.time(d[0].day), t1 = this.time(d[d.length - 1].day);
    const span = Math.max(t1 - t0, 1);
    return d.map((day) => ({
      x: d.length === 1 ? (PAD_L + W - PAD_R) / 2 : PAD_L + ((this.time(day.day) - t0) / span) * (W - PAD_L - PAD_R),
      y: this.yOf(day.avg_flow),
      day
    }));
  });
  readonly flowLine = computed(() => this.points().map((p) => `${p.x},${p.y}`).join(' '));
  readonly scoreLine = computed(() => this.points().map((p) => `${p.x},${this.yOf(p.day.avg_score)}`).join(' '));
  readonly first = computed(() => this.short(this.days()[0]?.day));
  readonly last = computed(() => this.short(this.days()[this.days().length - 1]?.day));
  readonly summary = computed(() => {
    const d = this.days();
    if (!d.length) return '';
    return `Flow from ${d[0].avg_flow} to ${d[d.length - 1].avg_flow} over ${d.length} practice days`;
  });

  yOf(v: number): number {
    return PAD_T + (1 - Math.max(0, Math.min(100, v)) / 100) * (H - PAD_T - PAD_B);
  }
  color(level: number): string {
    return LEVEL_COLORS[level] ?? LEVEL_COLORS[1];
  }
  label(d: FlowDay): string {
    return `${this.short(d.day)} · flow ${d.avg_flow} · score ${d.avg_score} · level ${d.max_level} · ${d.samples}×`;
  }
  private time(day: string): number {
    return new Date(day.slice(0, 10) + 'T12:00:00').getTime();
  }
  private short(day?: string): string {
    return day ? `${day.slice(8, 10)}/${day.slice(5, 7)}` : '';
  }
}
