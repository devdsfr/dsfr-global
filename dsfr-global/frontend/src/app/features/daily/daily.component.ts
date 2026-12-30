import { Component, OnDestroy, OnInit, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';

import { DailyDayView, DailyHistoryDay, SpeechItem, SpeechStats } from '../../core/models/speaking.model';
import { SpeakingService } from '../../core/services/speaking.service';
import { SpeakingDrillComponent } from '../../shared/speaking/speaking-drill.component';
import { SpeakingStatsComponent } from '../../shared/speaking/speaking-stats.component';
import { LevelPanelComponent } from '../../shared/progression/level-panel.component';
import { ModuleProgress } from '../../core/models/progression.model';
import { ProgressionService } from '../../core/services/progression.service';

function localDay(d = new Date()): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}

function shiftDay(day: string, delta: number): string {
  const [y, m, d] = day.split('-').map(Number);
  return localDay(new Date(y, m - 1, d + delta));
}

const DRAFT_GOAL_MS = 120_000;

/**
 * Daily Practice: write today's dailies in Portuguese in under two minutes,
 * get the English version, then say each one out loud with less support
 * every day.
 */
@Component({
  selector: 'app-daily',
  standalone: true,
  imports: [FormsModule, RouterLink, SpeakingDrillComponent, SpeakingStatsComponent, LevelPanelComponent],
  template: `
    <div class="p-4 sm:p-8 max-w-6xl mx-auto">
      <header class="mb-6 flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 class="text-2xl font-bold">Daily Practice</h1>
          <p class="text-gray-400 mt-1 text-sm max-w-2xl">
            Replay your real stand-ups in English. Jot down what you said in Portuguese, get the English version,
            then speak it — first reading, then with keywords, then from memory.
          </p>
        </div>
        <nav class="flex items-center gap-2" aria-label="Choose the day">
          <button type="button" class="btn-secondary !px-3" (click)="go(shift(-1))" aria-label="Previous day">◀</button>
          <label><span class="sr-only">Day</span>
            <input type="date" class="input !w-auto" [max]="today" [ngModel]="day()" (ngModelChange)="go($event)" />
          </label>
          <button type="button" class="btn-secondary !px-3" (click)="go(shift(1))" [disabled]="day() >= today" aria-label="Next day">▶</button>
          @if (day() !== today) { <button type="button" class="btn-secondary" (click)="go(today)">Today</button> }
        </nav>
      </header>

      <div class="grid lg:grid-cols-[1fr_320px] gap-6">
        <div class="space-y-6 min-w-0">
          <app-level-panel [progress]="level()" title="Daily Practice" (progressChange)="level.set($event)" />

          <!-- Step 1: quick draft -->
          <section class="card">
            <div class="flex flex-wrap items-center justify-between gap-2 mb-4">
              <h2 class="font-semibold"><span class="text-brand">1.</span>&ngsp;<span>Quick draft in Portuguese</span></h2>
              <p class="text-xs" [class]="draftMs() > draftGoal ? 'text-amber-300' : 'text-gray-400'">
                <span>Draft time:</span>&ngsp;<span class="font-mono">{{ fmt(draftMs()) }}</span>&ngsp;<span>(goal: under 2 min)</span>
              </p>
            </div>
            @if (loading()) {
              <div class="h-40 rounded-lg bg-surface-border/50 animate-pulse"></div>
            } @else {
              <div class="grid md:grid-cols-3 gap-3">
                @for (team of teams(); track $index; let i = $index) {
                  <div>
                    <label class="label" [for]="'notes-' + i">{{ team }}</label>
                    <textarea [id]="'notes-' + i" class="input min-h-[120px] text-sm" [(ngModel)]="notes[i]" (input)="startDraftClock()"
                              placeholder="Ontem: … · Hoje: … · Bloqueios: …"></textarea>
                  </div>
                }
              </div>
              <details class="mt-3">
                <summary class="text-xs text-gray-400 cursor-pointer">Rename the dailies</summary>
                <div class="flex flex-wrap items-end gap-2 mt-2">
                  @for (t of teamDraft; track $index; let i = $index) {
                    <label><span class="sr-only">Daily name</span>
                      <input class="input !w-36 text-sm" [(ngModel)]="teamDraft[i]" maxlength="40" />
                    </label>
                  }
                  <button type="button" class="btn-secondary" (click)="saveTeams()">Save names</button>
                </div>
                <p class="text-xs text-gray-400 mt-1">Use the project names, e.g. Sefaz, Rchl, Zup.</p>
              </details>
              <div class="flex flex-wrap items-center gap-3 mt-4">
                <button type="button" class="btn-primary" (click)="prepare(false)" [disabled]="busy() || !hasNotes()">
                  @if (busy()) { <span>Preparing your English version…</span> } @else { <span>Save and prepare training</span> }
                </button>
                @if (view()?.prepared) {
                  <button type="button" class="btn-secondary" (click)="prepare(true)" [disabled]="busy()">↻ Regenerate English version</button>
                }
                @if (savedAt()) { <span class="text-xs text-emerald-300">Saved</span> }
              </div>
              @if (error()) {
                <p class="text-sm text-red-300 mt-2" role="alert">{{ error() }}
                  @if (aiError()) { <a routerLink="/ai-settings" class="underline">AI Settings</a> }
                </p>
              }
            }
          </section>

          <!-- Step 2: speak -->
          @if (items().length) {
            <section class="card">
              <div class="flex flex-wrap items-center justify-between gap-2 mb-4">
                <h2 class="font-semibold"><span class="text-brand">2.</span>&ngsp;<span>Speak it in English</span></h2>
                <p class="text-xs text-gray-400">
                  <span>Practiced:</span>&ngsp;<span>{{ practicedCount() }}/{{ items().length }}</span>
                  <span class="mx-1">·</span><span>Session:</span>&ngsp;<span class="font-mono">{{ fmt(sessionMs()) }}</span>&ngsp;<span>(full training: 10–15 min)</span>
                </p>
              </div>
              <div class="flex flex-wrap gap-2 mb-4" role="tablist" aria-label="Dailies">
                @for (it of items(); track it.id) {
                  <button type="button" role="tab" [attr.aria-selected]="selected()?.id === it.id"
                          class="px-3 py-1.5 rounded-lg text-sm border transition-colors"
                          [class]="selected()?.id === it.id ? 'border-brand bg-brand/10 text-brand' : 'border-surface-border text-gray-300 hover:border-brand'"
                          (click)="select(it)">
                    {{ it.team }} @if (it.attempts) { <span aria-hidden="true">✓</span> }
                  </button>
                }
              </div>
              @if (selected(); as it) {
                <app-speaking-drill [item]="it" [progress]="level()"
                                    (itemChange)="onItemChange($event)" (practiced)="level.set($event.progress); startSession(); loadStats(); loadHistory()" />
              }
            </section>
          }
        </div>

        <aside class="space-y-6">
          <app-speaking-stats [stats]="stats()" />
          <section class="card">
            <h2 class="font-semibold mb-3">History</h2>
            @if (!history().length) {
              <p class="text-sm text-gray-400">Your past days appear here so you can repeat them.</p>
            } @else {
              <ul class="space-y-1">
                @for (h of history(); track h.day) {
                  <li>
                    <button type="button" class="w-full flex items-center justify-between gap-2 text-sm px-2 py-1.5 rounded-lg hover:bg-white/5"
                            [class.ring-1]="h.day.slice(0, 10) === day()" [class.ring-brand]="h.day.slice(0, 10) === day()" (click)="go(h.day.slice(0, 10))">
                      <span>{{ dayLabel(h.day) }}</span>
                      <span class="text-xs text-gray-400">
                        <span>{{ h.practiced }}/{{ h.entries }}</span>
                        @if (h.attempts) { <span> · {{ h.best_avg }}</span> }
                      </span>
                    </button>
                  </li>
                }
              </ul>
            }
          </section>
        </aside>
      </div>
    </div>
  `
})
export class DailyComponent implements OnInit, OnDestroy {
  private readonly speaking = inject(SpeakingService);
  private readonly progression = inject(ProgressionService);
  readonly level = signal<ModuleProgress | null>(null);

  readonly today = localDay();
  readonly draftGoal = DRAFT_GOAL_MS;
  readonly day = signal(this.today);
  readonly view = signal<DailyDayView | null>(null);
  readonly teams = signal<string[]>([]);
  readonly items = signal<SpeechItem[]>([]);
  readonly selected = signal<SpeechItem | null>(null);
  readonly history = signal<DailyHistoryDay[]>([]);
  readonly stats = signal<SpeechStats | null>(null);
  readonly loading = signal(true);
  readonly busy = signal(false);
  readonly error = signal('');
  readonly aiError = signal(false);
  readonly savedAt = signal(0);
  readonly draftMs = signal(0);
  readonly sessionMs = signal(0);
  readonly practicedCount = computed(() => this.items().filter((i) => i.attempts > 0).length);

  notes: string[] = [];
  teamDraft: string[] = [];
  private draftStart = 0;
  private sessionStart = 0;
  private tick: ReturnType<typeof setInterval> | null = null;

  ngOnInit(): void {
    this.load();
    this.loadHistory();
    this.loadStats();
    this.progression.module('daily').subscribe({ next: (p) => this.level.set(p), error: () => {} });
    this.tick = setInterval(() => {
      if (this.draftStart) this.draftMs.set(Date.now() - this.draftStart);
      if (this.sessionStart) this.sessionMs.set(Date.now() - this.sessionStart);
    }, 1000);
  }

  ngOnDestroy(): void {
    if (this.tick) clearInterval(this.tick);
  }

  shift(delta: number): string {
    const next = shiftDay(this.day(), delta);
    return next > this.today ? this.today : next;
  }

  go(day: string): void {
    if (!day || day === this.day() || day > this.today) return;
    this.day.set(day);
    this.load();
  }

  hasNotes(): boolean {
    return this.notes.some((n) => n?.trim());
  }

  startDraftClock(): void {
    if (!this.draftStart) this.draftStart = Date.now();
  }

  prepare(force: boolean): void {
    if (this.draftStart) {
      this.draftMs.set(Date.now() - this.draftStart);
      this.draftStart = 0;
    }
    const day = this.day();
    const payload = this.teams().map((team, i) => ({ team, notes_pt: (this.notes[i] ?? '').trim() }));
    this.busy.set(true);
    this.error.set('');
    this.aiError.set(false);
    this.speaking.saveDailyNotes(day, payload).subscribe({
      next: (v) => {
        this.apply(v);
        this.savedAt.set(Date.now());
        if (v.prepared && !force) {
          this.busy.set(false);
          this.startSession();
          return;
        }
        this.speaking.prepareDaily(day, force).subscribe({
          next: (p) => { this.busy.set(false); this.apply(p); this.startSession(); },
          error: (e) => {
            this.busy.set(false);
            this.aiError.set(true);
            this.error.set((e?.error?.error ?? 'The AI could not prepare the English version.') +
              ' Your notes are saved — you can still train with no support, or check');
          }
        });
      },
      error: (e) => { this.busy.set(false); this.error.set(e?.error?.error ?? 'Could not save your notes.'); }
    });
  }

  saveTeams(): void {
    const teams = this.teamDraft.map((t) => t.trim()).filter(Boolean);
    if (!teams.length) return;
    this.speaking.saveDailyTeams(teams).subscribe({
      next: () => this.load(),
      error: (e) => this.error.set(e?.error?.error ?? 'Could not save the names.')
    });
  }

  select(it: SpeechItem): void {
    this.selected.set(it);
    this.startSession();
  }

  onItemChange(it: SpeechItem): void {
    this.items.update((list) => list.map((x) => (x.id === it.id ? it : x)));
    this.selected.set(it);
  }

  loadStats(): void {
    this.speaking.stats('daily').subscribe({ next: (s) => this.stats.set(s), error: () => {} });
  }

  loadHistory(): void {
    this.speaking.dailyHistory().subscribe({ next: (h) => this.history.set(h), error: () => {} });
  }

  dayLabel(day: string): string {
    const d = day.slice(0, 10);
    if (d === this.today) return 'Today';
    if (d === shiftDay(this.today, -1)) return 'Yesterday';
    return `${d.slice(8, 10)}/${d.slice(5, 7)}/${d.slice(0, 4)}`;
  }

  fmt(ms: number): string {
    const s = Math.floor(ms / 1000);
    return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
  }

  private load(): void {
    this.loading.set(true);
    this.error.set('');
    this.draftStart = 0;
    this.draftMs.set(0);
    this.sessionStart = 0;
    this.sessionMs.set(0);
    this.speaking.dailyDay(this.day()).subscribe({
      next: (v) => { this.loading.set(false); this.apply(v); },
      error: (e) => { this.loading.set(false); this.error.set(e?.error?.error ?? 'Could not load this day.'); }
    });
  }

  private apply(v: DailyDayView): void {
    this.view.set(v);
    this.teams.set(v.teams);
    this.teamDraft = [...v.teams];
    this.notes = v.teams.map((t) => v.items.find((i) => i.team === t)?.notes_pt ?? '');
    this.items.set(v.items);
    const keep = v.items.find((i) => i.id === this.selected()?.id);
    this.selected.set(keep ?? v.items.find((i) => !i.attempts) ?? v.items[0] ?? null);
  }

  startSession(): void {
    if (!this.sessionStart) this.sessionStart = Date.now();
  }
}
