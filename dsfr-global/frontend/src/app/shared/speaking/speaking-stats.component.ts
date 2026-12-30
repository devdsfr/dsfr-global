import { Component, computed, input } from '@angular/core';

import { SpeechStats, WeekStat } from '../../core/models/speaking.model';

interface Bar { day: string; label: string; score: number; attempts: number; }

/** Streak, rank, XP and this week vs last week, plus a 28-day bar chart. */
@Component({
  selector: 'app-speaking-stats',
  standalone: true,
  template: `
    @if (stats(); as s) {
      <section class="card space-y-4" aria-label="Your evolution">
        <div class="grid grid-cols-3 gap-3 text-center">
          <div><p class="text-2xl font-bold">🔥 {{ s.streak }}</p><p class="text-xs text-gray-400">day streak</p></div>
          <div><p class="text-2xl font-bold text-amber-300">{{ s.xp_total }}</p><p class="text-xs text-gray-400">XP</p></div>
          <div><p class="text-sm font-semibold mt-1.5">{{ s.rank }}</p><p class="text-xs text-gray-400">Rank</p></div>
        </div>

        <table class="w-full text-sm">
          <caption class="sr-only">This week compared with last week</caption>
          <thead class="text-xs text-gray-400">
            <tr><th class="text-left font-normal py-1" scope="col"><span class="sr-only">Metric</span></th>
                <th class="text-right font-normal" scope="col">This week</th>
                <th class="text-right font-normal" scope="col">Last week</th></tr>
          </thead>
          <tbody>
            @for (row of rows(); track row.label) {
              <tr class="border-t border-surface-border">
                <th class="text-left font-normal text-gray-300 py-1.5" scope="row">{{ row.label }}</th>
                <td class="text-right tabular-nums">
                  {{ row.now }}
                  @if (row.better !== null) {
                    <span [class]="row.better ? 'text-emerald-300' : 'text-red-300'" aria-hidden="true">{{ row.better ? '▲' : '▼' }}</span>
                  }
                </td>
                <td class="text-right tabular-nums text-gray-400">{{ row.before }}</td>
              </tr>
            }
          </tbody>
        </table>

        <div>
          <p class="text-xs text-gray-400 mb-2">Average score per day (last 28 days)</p>
          <div class="flex items-end gap-[3px] h-24" role="img" [attr.aria-label]="chartLabel()">
            @for (b of bars(); track b.day) {
              <div class="flex-1 rounded-t"
                   [class]="b.attempts ? 'bg-brand' : 'bg-surface-border/50'"
                   [style.height.%]="b.attempts ? Math.max(b.score, 6) : 3"
                   [title]="b.label + (b.attempts ? ' · ' + b.score + ' · ' + b.attempts + '×' : '')"></div>
            }
          </div>
        </div>
      </section>
    }
  `
})
export class SpeakingStatsComponent {
  readonly stats = input<SpeechStats | null>(null);
  protected readonly Math = Math;

  readonly rows = computed(() => {
    const s = this.stats();
    if (!s) return [];
    const a = s.this_week, b = s.last_week;
    const row = (label: string, now: number, before: number, higherIsBetter: boolean, fmt = (n: number) => String(n)) => ({
      label, now: fmt(now), before: fmt(before),
      better: !a.attempts || !b.attempts || now === before ? null : (now > before) === higherIsBetter
    });
    const minutes = (w: WeekStat) => Math.round(w.speaking_ms / 6000) / 10;
    return [
      row('Attempts', a.attempts, b.attempts, true),
      row('Minutes speaking', minutes(a), minutes(b), true),
      row('Average score', a.avg_score, b.avg_score, true),
      row('Average flow', a.avg_flow, b.avg_flow, true),
      row('Freezes per minute', a.pauses_per_min, b.pauses_per_min, false, (n) => n.toFixed(1))
    ];
  });

  readonly bars = computed<Bar[]>(() => {
    const s = this.stats();
    const byDay = new Map((s?.days ?? []).map((d) => [d.day.slice(0, 10), d]));
    const out: Bar[] = [];
    const today = new Date();
    for (let i = 27; i >= 0; i--) {
      const d = new Date(today.getFullYear(), today.getMonth(), today.getDate() - i);
      const key = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
      const st = byDay.get(key);
      out.push({ day: key, label: key.slice(8) + '/' + key.slice(5, 7), score: st?.avg_score ?? 0, attempts: st?.attempts ?? 0 });
    }
    return out;
  });

  readonly chartLabel = computed(() => {
    const active = this.bars().filter((b) => b.attempts);
    if (!active.length) return 'No practice in the last 28 days';
    return `${active.length} days practiced in the last 28 days`;
  });
}
