import { Component, computed, effect, inject, input, output, signal } from '@angular/core';

import { ModuleProgress, ProgressRequirement, ScaffoldLevel } from '../../core/models/progression.model';
import { ProgressionService } from '../../core/services/progression.service';
import { LEVELS } from './scaffold';

const LEVEL_UP_TEXT: Record<number, string> = {
  2: 'You no longer need the full draft.',
  3: 'You no longer need the sentence starts — anchors are enough.',
  4: 'No draft from now on: speak like in the real situation.'
};

/**
 * Where the user stands in one module: the four scaffolding levels, what is
 * missing to move up, a celebration when the engine promotes them and a
 * no-penalty way back one step.
 */
@Component({
  selector: 'app-level-panel',
  standalone: true,
  template: `
    @if (progress(); as p) {
      <section class="card space-y-4" [attr.aria-label]="'Flow level — ' + title()">
        @if (celebrate(); as ev) {
          <div class="rounded-xl border border-emerald-400/40 bg-emerald-500/10 p-4 flex items-start justify-between gap-3" role="status">
            <div>
              <p class="font-semibold text-emerald-300"><span aria-hidden="true">🎉 </span><span>Level up!</span>&ngsp;<span>{{ levelName(ev.to) }}</span></p>
              <p class="text-sm text-gray-200 mt-1">{{ ev.new_unlock ? levelUpText(ev.to) : 'Back to the level you had unlocked.' }}</p>
            </div>
            <button type="button" class="text-gray-400 hover:text-gray-200 text-sm" (click)="celebrate.set(null)" aria-label="Close">✕</button>
          </div>
        }

        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <p class="text-xs uppercase tracking-wide text-gray-400">{{ title() }}</p>
            <p class="text-lg font-semibold mt-0.5">
              <span>Level</span>&ngsp;<span>{{ p.level }}</span>&ngsp;<span aria-hidden="true">·</span>&ngsp;<span>{{ levelIcon(p.level) }}</span>&ngsp;<span>{{ levelName(p.level) }}</span>
            </p>
            <p class="text-xs text-gray-400 mt-0.5">{{ levelHint(p.level) }}</p>
          </div>
          <div class="flex gap-1.5" role="radiogroup" aria-label="Choose your level">
            @for (l of levels; track l.value) {
              <button type="button" role="radio" [attr.aria-checked]="p.level === l.value"
                      class="h-9 min-w-9 px-2 rounded-lg border text-sm transition-colors disabled:cursor-not-allowed"
                      [class]="p.level === l.value ? 'border-brand bg-brand/15 text-brand' : l.value <= p.unlocked ? 'border-surface-border text-gray-200 hover:border-brand' : 'border-surface-border text-gray-500 opacity-60'"
                      [disabled]="l.value > p.unlocked || busy()" [title]="l.value > p.unlocked ? lockedTitle : levelName(l.value)"
                      (click)="choose(l.value)">
                @if (l.value > p.unlocked) { <span aria-hidden="true">🔒</span> }<span>{{ l.value }}</span>
              </button>
            }
          </div>
        </div>

        @if (p.step_down) {
          <div class="rounded-lg border border-amber-400/40 bg-amber-500/10 p-3 text-sm flex flex-wrap items-center justify-between gap-2">
            <p class="text-amber-200">Your flow dropped a lot at this level. Going back one step is normal — you keep everything you unlocked.</p>
            <button type="button" class="btn-secondary !py-1.5" (click)="choose(p.level - 1)" [disabled]="busy()">
              <span>Back to level</span>&ngsp;<span>{{ p.level - 1 }}</span>
            </button>
          </div>
        }

        @if (p.next_level) {
          @if (!compact()) {
            <div>
              <p class="text-sm text-gray-300 mb-2">
                <span>To unlock level</span>&ngsp;<span>{{ p.next_level }}</span>&ngsp;<span>(</span><span>{{ levelName(p.next_level) }}</span><span>):</span>
              </p>
              <ul class="grid sm:grid-cols-2 gap-x-6 gap-y-2.5">
                @for (r of p.requirements; track r.key) {
                  <li>
                    <div class="flex items-center justify-between text-xs mb-1">
                      <span [class]="r.met ? 'text-emerald-300' : 'text-gray-300'">
                        <span aria-hidden="true">{{ r.met ? '✓ ' : '' }}</span><span>{{ reqLabel(r) }}</span>
                      </span>
                      <span class="tabular-nums text-gray-400">{{ reqValue(r) }}</span>
                    </div>
                    <div class="h-1.5 rounded-full bg-surface-border overflow-hidden">
                      <div class="h-full rounded-full" [class]="r.met ? 'bg-emerald-400' : 'bg-brand'" [style.width.%]="pct(r)"></div>
                    </div>
                  </li>
                }
              </ul>
              <p class="text-xs text-gray-400 mt-3">Measured on your last 10 answers at this level. The level goes up by itself when everything is green.</p>
            </div>
          } @else {
            <p class="text-xs text-gray-400">
              <span>Next level:</span>&ngsp;<span>{{ metCount() }}/{{ p.requirements.length }}</span>&ngsp;<span>goals met</span>
              @if (firstMissing(); as r) { <span aria-hidden="true">·</span>&ngsp;<span>{{ reqLabel(r) }}</span><span>:</span>&ngsp;<span>{{ reqValue(r) }}</span> }
            </p>
          }
        } @else {
          <p class="text-sm text-emerald-300">🏆 Top level: you speak with no draft. Keep the streak to stay sharp.</p>
        }
        @if (error()) { <p class="text-sm text-red-300" role="alert">{{ error() }}</p> }
      </section>
    }
  `
})
export class LevelPanelComponent {
  private readonly api = inject(ProgressionService);

  readonly progress = input<ModuleProgress | null>(null);
  readonly title = input('');
  readonly compact = input(false);
  readonly progressChange = output<ModuleProgress>();

  readonly levels = LEVELS;
  readonly lockedTitle = 'Locked — reach the goals of the current level first';
  readonly busy = signal(false);
  readonly error = signal('');
  readonly celebrate = signal<ModuleProgress['event'] | null>(null);
  readonly metCount = computed(() => this.progress()?.requirements.filter((r) => r.met).length ?? 0);
  readonly firstMissing = computed(() => this.progress()?.requirements.find((x) => !x.met) ?? null);

  constructor() {
    // A promotion arrives as an event on the progress object: celebrate it.
    effect(() => {
      const ev = this.progress()?.event;
      if (ev?.level_up) this.celebrate.set(ev);
    }, { allowSignalWrites: true });
  }

  choose(level: number): void {
    const p = this.progress();
    if (!p || level < 1 || level > p.unlocked || level === p.level) return;
    this.busy.set(true);
    this.error.set('');
    this.api.setLevel(p.module, level).subscribe({
      next: (np) => { this.busy.set(false); this.celebrate.set(null); this.progressChange.emit(np); },
      error: (e) => { this.busy.set(false); this.error.set(e?.error?.error ?? 'Could not change the level.'); }
    });
  }

  levelName(l: number): string { return LEVELS[l - 1]?.label ?? ''; }
  levelIcon(l: number): string { return LEVELS[l - 1]?.icon ?? ''; }
  levelHint(l: number): string { return LEVELS[l - 1]?.hint ?? ''; }
  levelUpText(l: number): string { return LEVEL_UP_TEXT[l] ?? ''; }

  reqLabel(r: ProgressRequirement): string {
    return {
      sessions: 'Sessions at this level', days: 'Different days', flow: 'Average flow',
      score: 'Average score', pauses: 'Freezes per minute', speaking: 'Speaking time'
    }[r.key];
  }

  reqValue(r: ProgressRequirement): string {
    if (r.key === 'speaking') return `${this.mmss(r.current)} / ${this.mmss(r.target)}`;
    if (r.key === 'pauses') {
      const hasTime = this.progress()?.requirements.find((x) => x.key === 'speaking')?.current;
      return `${hasTime ? r.current.toFixed(1) : '—'} / ≤ ${r.target.toFixed(1)}`;
    }
    return `${r.current} / ${r.target}`;
  }

  pct(r: ProgressRequirement): number {
    if (r.met) return 100;
    if (r.lower_is_better) return r.current > 0 ? Math.min(100, (r.target / r.current) * 100) : 0;
    return r.target ? Math.min(100, (r.current / r.target) * 100) : 0;
  }

  private mmss(sec: number): string {
    const s = Math.round(sec);
    return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
  }
}
