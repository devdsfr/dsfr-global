import { Component, OnDestroy, computed, effect, inject, input, output, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';

import { AttemptResult, SpeechAttempt, SpeechItem, SupportLevel } from '../../core/models/speaking.model';
import { SpeakingService } from '../../core/services/speaking.service';

/** A silence this long between recognition results counts as a freeze. */
const LONG_PAUSE_MS = 2500;

/**
 * One spoken drill: pick the support level, speak, get flow / coverage /
 * grammar metrics, see the model only after speaking, then answer an
 * unpredictable follow-up from the tech lead or recruiter.
 */
@Component({
  selector: 'app-speaking-drill',
  standalone: true,
  imports: [FormsModule],
  template: `
    @let it = item();
    <div class="space-y-4">
      <!-- Level progression -->
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap gap-2" role="radiogroup" aria-label="Support level">
          @for (lvl of levels; track lvl.value) {
            <button type="button" role="radio" [attr.aria-checked]="support() === lvl.value"
                    class="text-xs px-3 py-1.5 rounded-full border transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
                    [class]="support() === lvl.value ? 'border-brand bg-brand/15 text-brand' : 'border-surface-border text-gray-300 hover:border-brand'"
                    [disabled]="lvl.value > unlockedLevel() || recording()"
                    [title]="lvl.value > unlockedLevel() ? lockedHint : ''"
                    (click)="support.set(lvl.value)">
              @if (lvl.value > unlockedLevel()) { <span aria-hidden="true">🔒 </span> }<span>{{ lvl.label }}</span>
            </button>
          }
        </div>
        <div class="flex items-center gap-2 text-xs text-gray-400">
          <span class="text-amber-300 tracking-widest" [attr.aria-label]="'level ' + it.level">{{ stars() }}</span>
          @if (it.level >= 4) { <span class="text-emerald-300">Mastered</span> }
          @if (it.attempts) {
            <span>·</span><span>Best</span><span>{{ it.best_score }}</span><span>·</span><span>{{ it.attempts }}</span><span>attempts</span>
          }
        </div>
      </div>

      <!-- What to say -->
      <div class="rounded-xl border border-surface-border bg-surface/60 p-4">
        <p class="text-xs uppercase tracking-wide text-gray-400 mb-1">Question</p>
        <p class="text-sm text-gray-200" data-i18n-skip>{{ it.prompt }}</p>
        @if (support() === 1) {
          @if (it.script) {
            <p class="text-xs uppercase tracking-wide text-gray-400 mt-3 mb-1">Read it aloud, then try to look away</p>
            <p class="text-sm leading-relaxed text-gray-100 whitespace-pre-line" data-i18n-skip>{{ it.script }}</p>
          } @else {
            <p class="text-sm text-amber-300 mt-3">There is no English version yet. Prepare it first, or train with no support.</p>
          }
        } @else if (support() === 2) {
          <p class="text-xs uppercase tracking-wide text-gray-400 mt-3 mb-1">Keywords only</p>
          <ul class="flex flex-wrap gap-2" data-i18n-skip>
            @for (p of it.points; track p) { <li class="text-xs px-2 py-1 rounded bg-brand/10 text-brand">{{ p }}</li> }
          </ul>
        } @else {
          <p class="text-sm text-gray-400 mt-3">No support: speak from memory. The model appears after you speak.</p>
          @if (it.notes_pt && it.module === 'daily') {
            <p class="text-xs text-gray-400 mt-2 whitespace-pre-line">{{ it.notes_pt }}</p>
          }
        }
        @if (it.phrases.length && support() < 3) {
          <details class="mt-3">
            <summary class="text-xs text-gray-400 cursor-pointer">Anchor phrases</summary>
            <ul class="mt-2 space-y-1 text-sm">
              @for (ph of it.phrases; track ph.en) {
                <li><span class="text-gray-400">{{ ph.pt }}</span> → <span class="text-gray-100" data-i18n-skip>{{ ph.en }}</span></li>
              }
            </ul>
          </details>
        }
        @if (it.target_max_sec) {
          <p class="text-xs text-gray-400 mt-3"><span>Target length:</span>&ngsp;<span>{{ it.target_min_sec }}–{{ it.target_max_sec }}s</span></p>
        }
      </div>

      <!-- Recorder -->
      <div class="rounded-xl border border-surface-border p-4">
        <div class="flex flex-wrap items-center gap-3">
          @if (micSupported) {
            <button type="button" class="btn-primary" (click)="toggleRecording()" [disabled]="saving()"
                    [attr.aria-pressed]="recording()">
              @if (recording()) { <span>⏹ Stop</span> } @else { <span>🎙 Speak</span> }
            </button>
          }
          <span class="font-mono text-lg tabular-nums" aria-live="off">{{ clock() }}</span>
          @if (recording()) {
            <span class="flex items-center gap-1.5 text-xs text-red-300"><span class="h-2 w-2 rounded-full bg-red-400 animate-pulse"></span><span>Listening…</span></span>
            <span class="text-xs text-gray-400"><span>Freezes:</span>&ngsp;<span>{{ pauses() }}</span></span>
          }
          @if (!micSupported) {
            <span class="text-xs text-amber-300">Your browser has no speech recognition. Use Chrome, or type what you said.</span>
          }
        </div>
        <label class="block mt-3">
          <span class="sr-only">Transcript</span>
          <textarea class="input min-h-[96px] text-sm" [(ngModel)]="transcript" [readonly]="recording()"
                    [placeholder]="micSupported ? 'Your words appear here. You can fix recognition mistakes before saving.' : 'Type what you said…'"></textarea>
        </label>
        <div class="flex flex-wrap gap-2 mt-3">
          <button type="button" class="btn-primary" (click)="submit()" [disabled]="!canSubmit()">
            @if (saving()) { <span>Scoring…</span> } @else { <span>Score my answer</span> }
          </button>
          @if (transcript && !recording()) {
            <button type="button" class="btn-secondary" (click)="reset()">Try again</button>
          }
        </div>
        @if (error()) { <p class="text-sm text-red-300 mt-2" role="alert">{{ error() }}</p> }
      </div>

      <!-- Result -->
      @if (result(); as r) {
        <div class="rounded-xl border border-brand/40 bg-brand/5 p-4 space-y-3" aria-live="polite">
          @if (r.unlocked) { <p class="text-sm text-emerald-300">🔓 Next support level unlocked — try with less help.</p> }
          @if (r.mastered) { <p class="text-sm text-emerald-300">🏆 Mastered: you said it with no support.</p> }
          <div class="grid grid-cols-2 sm:grid-cols-4 gap-2 text-center">
            <div class="rounded-lg bg-surface p-2"><p class="text-2xl font-bold">{{ r.attempt.score }}</p><p class="text-xs text-gray-400">Score</p></div>
            <div class="rounded-lg bg-surface p-2"><p class="text-2xl font-bold">{{ r.attempt.flow }}</p><p class="text-xs text-gray-400">Flow</p></div>
            <div class="rounded-lg bg-surface p-2"><p class="text-2xl font-bold">{{ r.attempt.coverage < 0 ? '—' : r.attempt.coverage }}</p><p class="text-xs text-gray-400">Coverage</p></div>
            <div class="rounded-lg bg-surface p-2"><p class="text-2xl font-bold">{{ r.attempt.grammar }}</p><p class="text-xs text-gray-400">Grammar</p></div>
          </div>
          <div class="flex flex-wrap gap-x-4 gap-y-1 text-xs text-gray-400">
            <span><span>Time:</span>&ngsp;<span>{{ seconds(r.attempt.duration_ms) }}s</span></span>
            <span><span>Pace:</span>&ngsp;<span>{{ r.attempt.wpm }} wpm</span></span>
            <span><span>Freezes:</span>&ngsp;<span>{{ r.attempt.long_pauses }}</span></span>
            <span><span>Fillers:</span>&ngsp;<span>{{ r.attempt.fillers }}</span></span>
            <span class="text-amber-300">+{{ r.attempt.xp }} XP</span>
          </div>
          @if (r.attempt.missed.length) {
            <div><p class="text-xs text-gray-400 mb-1">Missing points</p>
              <ul class="flex flex-wrap gap-2" data-i18n-skip>@for (m of r.attempt.missed; track m) { <li class="text-xs px-2 py-1 rounded bg-red-500/10 text-red-300">{{ m }}</li> }</ul>
            </div>
          }
          @if (r.attempt.tips.length) {
            <ul class="list-disc pl-5 text-sm text-gray-200 space-y-1" data-i18n-skip>@for (t of r.attempt.tips; track t) { <li>{{ t }}</li> }</ul>
          }
          @if (it.script) {
            <details [open]="support() === 3">
              <summary class="text-sm text-gray-300 cursor-pointer">Model answer</summary>
              <p class="text-sm leading-relaxed text-gray-100 whitespace-pre-line mt-2" data-i18n-skip>{{ it.script }}</p>
              <button type="button" class="text-xs text-gray-400 hover:text-gray-200 mt-1" (click)="speak(it.script)">🔊 Listen</button>
            </details>
          }
          @if (r.attempt.correction; as c) {
            <div class="rounded-lg bg-surface p-3 text-sm space-y-2">
              <p class="text-xs text-gray-400">AI correction</p>
              <p class="text-gray-100" data-i18n-skip>{{ c.corrected }}</p>
              <ul class="space-y-1">
                @for (e of c.errors; track e.wrong) {
                  <li><span class="line-through text-red-300" data-i18n-skip>{{ e.wrong }}</span> → <span class="text-emerald-300" data-i18n-skip>{{ e.right }}</span>&ngsp;<span class="text-gray-400" data-i18n-skip>— {{ e.why }}</span></li>
                }
              </ul>
              @if (c.tip) { <p class="text-gray-300" data-i18n-skip>💡 {{ c.tip }}</p> }
            </div>
          } @else {
            <button type="button" class="btn-secondary" (click)="correct(r.attempt)" [disabled]="correcting()">
              @if (correcting()) { <span>Correcting…</span> } @else { <span>✨ AI correction</span> }
            </button>
          }

          <!-- Unpredictable follow-up -->
          @if (it.follow_ups.length && r.attempt.kind === 'main') {
            <div class="border-t border-surface-border pt-3">
              @if (followUp(); as q) {
                <p class="text-xs text-gray-400 mb-1">Follow-up question — answer by voice</p>
                <p class="text-sm text-gray-100" data-i18n-skip>{{ q }}</p>
                <button type="button" class="text-xs text-gray-400 hover:text-gray-200 mt-1" (click)="speak(q)">🔊 Listen again</button>
              } @else {
                <button type="button" class="btn-secondary" (click)="askFollowUp()">🎲 Follow-up from the tech lead</button>
              }
            </div>
          }
        </div>
      }

      @if (followResult(); as f) {
        <div class="rounded-xl border border-surface-border p-4 text-sm" aria-live="polite">
          <p class="text-xs text-gray-400 mb-1">Follow-up answer</p>
          <div class="flex flex-wrap gap-x-4 gap-y-1">
            <span><span>Score</span>&ngsp;<strong>{{ f.score }}</strong></span>
            <span><span>Flow</span>&ngsp;<strong>{{ f.flow }}</strong></span>
            <span><span>Grammar</span>&ngsp;<strong>{{ f.grammar }}</strong></span>
            <span class="text-amber-300">+{{ f.xp }} XP</span>
          </div>
          @if (f.tips.length) { <ul class="list-disc pl-5 mt-2 text-gray-200" data-i18n-skip>@for (t of f.tips; track t) { <li>{{ t }}</li> }</ul> }
          <button type="button" class="btn-secondary mt-2" (click)="askFollowUp()">🎲 Another follow-up</button>
        </div>
      }

      @if (history().length) {
        <details>
          <summary class="text-xs text-gray-400 cursor-pointer">Previous attempts</summary>
          <ul class="mt-2 space-y-1 text-xs text-gray-400">
            @for (a of history(); track a.id) {
              <li class="flex flex-wrap gap-x-3">
                <span>{{ a.created_at.slice(0, 10) }}</span>
                <span>{{ a.kind === 'follow_up' ? '🎲' : levelIcon(a.support) }}</span>
                <span><span>Score</span> {{ a.score }}</span>
                <span><span>Flow</span> {{ a.flow }}</span>
                <span>{{ seconds(a.duration_ms) }}s</span>
              </li>
            }
          </ul>
        </details>
      }
    </div>
  `
})
export class SpeakingDrillComponent implements OnDestroy {
  private readonly speaking = inject(SpeakingService);

  readonly item = input.required<SpeechItem>();
  /** Level the module recommends for today (e.g. after 3 good runs). */
  readonly suggestedSupport = input<SupportLevel>(1);
  readonly itemChange = output<SpeechItem>();
  /** Fired after every scored attempt so the page can refresh its stats. */
  readonly practiced = output<void>();

  readonly levels: { value: SupportLevel; label: string }[] = [
    { value: 1, label: '📜 Full script' },
    { value: 2, label: '🔑 Keywords' },
    { value: 3, label: '🎯 No support' }
  ];
  readonly lockedHint = 'Score 75+ on the previous level to unlock';
  readonly micSupported = !!((window as any).SpeechRecognition ?? (window as any).webkitSpeechRecognition);

  readonly support = signal<SupportLevel>(1);
  readonly recording = signal(false);
  readonly saving = signal(false);
  readonly correcting = signal(false);
  readonly error = signal('');
  readonly elapsed = signal(0);
  readonly pauses = signal(0);
  readonly result = signal<AttemptResult | null>(null);
  readonly followUp = signal<string | null>(null);
  readonly followResult = signal<SpeechAttempt | null>(null);
  readonly history = signal<SpeechAttempt[]>([]);
  transcript = '';

  readonly unlockedLevel = computed(() => Math.min(Math.max(this.item().level, 1), 3) as SupportLevel);
  readonly stars = computed(() => '★'.repeat(Math.min(this.item().level, 4)) + '☆'.repeat(Math.max(0, 4 - this.item().level)));
  readonly clock = computed(() => {
    const s = Math.floor(this.elapsed() / 1000);
    return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
  });

  private recognition: any = null;
  private timer: ReturnType<typeof setInterval> | null = null;
  private startedAt = 0;
  private lastHeardAt = 0;
  private longestPause = 0;
  private typingStartedAt = 0;
  private loadedFor = '';

  constructor() {
    // New item → reset the drill and start at the suggested, unlocked level.
    effect(() => {
      const it = this.item();
      if (it.id === this.loadedFor) return;
      this.loadedFor = it.id;
      this.reset();
      this.result.set(null);
      this.support.set(Math.min(this.suggestedSupport(), this.unlockedLevel()) as SupportLevel);
      this.loadHistory();
    }, { allowSignalWrites: true });
  }

  canSubmit(): boolean {
    return !this.recording() && !this.saving() && this.transcript.trim().split(/\s+/).length >= 3;
  }

  toggleRecording(): void {
    if (this.recording()) {
      this.recognition?.stop();
      return;
    }
    const SR = (window as any).SpeechRecognition ?? (window as any).webkitSpeechRecognition;
    if (!SR) return;
    speechSynthesis.cancel();
    this.transcript = '';
    this.error.set('');
    this.pauses.set(0);
    this.longestPause = 0;
    this.elapsed.set(0);
    const rec = new SR();
    rec.lang = 'en-US';
    rec.continuous = true;
    rec.interimResults = true;
    let finalText = '';
    rec.onresult = (e: any) => {
      const now = Date.now();
      const gap = now - this.lastHeardAt;
      // The first result's gap is reaction time, not a freeze.
      if (this.lastHeardAt !== this.startedAt && gap >= LONG_PAUSE_MS) {
        this.pauses.update((n) => n + 1);
        this.longestPause = Math.max(this.longestPause, gap);
      }
      this.lastHeardAt = now;
      let interim = '';
      for (let i = e.resultIndex; i < e.results.length; i++) {
        const t = e.results[i][0].transcript.trim();
        if (e.results[i].isFinal) finalText += t + ' ';
        else interim += t + ' ';
      }
      this.transcript = (finalText + interim).trim();
    };
    rec.onerror = (e: any) => {
      if (e.error === 'not-allowed' || e.error === 'service-not-allowed') this.error.set('Microphone blocked. Allow it in the browser and try again.');
      else if (e.error === 'no-speech') this.error.set('No speech detected. Check your microphone.');
    };
    rec.onend = () => {
      this.recording.set(false);
      this.stopTimer();
      this.transcript = this.transcript.trim();
    };
    this.recognition = rec;
    this.startedAt = this.lastHeardAt = Date.now();
    this.recording.set(true);
    this.timer = setInterval(() => this.elapsed.set(Date.now() - this.startedAt), 250);
    rec.start();
  }

  submit(): void {
    if (!this.canSubmit()) return;
    const it = this.item();
    const followUp = this.followUp();
    const words = this.transcript.trim().split(/\s+/).length;
    // Speaking time ends at the last word heard, not when Stop was pressed.
    let duration = this.lastHeardAt > this.startedAt ? this.lastHeardAt - this.startedAt : 0;
    if (!duration) duration = Math.round((words / 130) * 60000); // typed: assume a natural pace
    this.saving.set(true);
    this.error.set('');
    this.speaking.recordAttempt(it.id, {
      support: followUp ? 3 : this.support(),
      kind: followUp ? 'follow_up' : 'main',
      prompt: followUp ?? it.prompt,
      transcript: this.transcript.trim(),
      duration_ms: duration,
      long_pauses: this.pauses(),
      longest_pause_ms: this.longestPause
    }).subscribe({
      next: (r) => {
        this.saving.set(false);
        if (followUp) {
          this.followResult.set(r.attempt);
          this.followUp.set(null);
        } else {
          this.result.set(r);
          this.followResult.set(null);
          this.itemChange.emit(r.item);
        }
        this.history.update((h) => [r.attempt, ...h].slice(0, 20));
        this.practiced.emit();
        this.clearRecording();
      },
      error: (e) => {
        this.saving.set(false);
        this.error.set(e?.error?.error ?? 'Could not score this attempt. Try again.');
      }
    });
  }

  askFollowUp(): void {
    const qs = this.item().follow_ups;
    if (!qs.length) return;
    let q = qs[Math.floor(Math.random() * qs.length)];
    if (qs.length > 1 && q === this.lastFollowUp) q = qs[(qs.indexOf(q) + 1) % qs.length];
    this.lastFollowUp = q;
    this.followUp.set(q);
    this.followResult.set(null);
    this.clearRecording();
    this.speak(q);
  }
  private lastFollowUp = '';

  correct(a: SpeechAttempt): void {
    this.correcting.set(true);
    this.speaking.correct(a.id).subscribe({
      next: (fixed) => {
        this.correcting.set(false);
        this.result.update((r) => (r ? { ...r, attempt: fixed } : r));
      },
      error: (e) => {
        this.correcting.set(false);
        this.error.set(e?.error?.error ?? 'The AI could not correct this attempt. Check AI Settings.');
      }
    });
  }

  reset(): void {
    this.recognition?.abort?.();
    this.clearRecording();
    this.followUp.set(null);
    this.followResult.set(null);
    this.error.set('');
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

  seconds(ms: number): number {
    return Math.round(ms / 1000);
  }

  levelIcon(s: number): string {
    return s === 1 ? '📜' : s === 2 ? '🔑' : '🎯';
  }

  ngOnDestroy(): void {
    this.recognition?.abort?.();
    this.stopTimer();
    speechSynthesis.cancel();
  }

  private clearRecording(): void {
    this.transcript = '';
    this.pauses.set(0);
    this.elapsed.set(0);
    this.longestPause = 0;
    this.startedAt = this.lastHeardAt = this.typingStartedAt = 0;
    this.stopTimer();
  }

  private stopTimer(): void {
    if (this.timer) clearInterval(this.timer);
    this.timer = null;
  }

  private loadHistory(): void {
    this.history.set([]);
    this.speaking.attempts(this.item().id).subscribe({ next: (h) => this.history.set(h), error: () => {} });
  }
}
