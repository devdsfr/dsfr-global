import { Component, ElementRef, OnDestroy, OnInit, ViewChild, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';

import { CoachMessage } from '../../core/models/practice.model';
import { PracticeService } from '../../core/services/practice.service';

/** A message on screen. Pending ones are shown before the API confirms them. */
interface ChatLine extends CoachMessage {
  pending?: boolean;
  failed?: boolean;
}

@Component({
  selector: 'app-coach',
  standalone: true,
  imports: [FormsModule, RouterLink],
  template: `
    <div class="p-4 sm:p-8 max-w-3xl mx-auto flex flex-col h-[calc(100dvh-4rem)] lg:h-dvh">
      <header class="mb-4 flex items-start justify-between gap-4 shrink-0">
        <div>
          <h1 class="text-2xl font-bold">DSFR Coach</h1>
          <p class="text-gray-400 mt-1 text-sm">
            Your career mentor. It knows your resume, target job, scores and gaps — and remembers
            your conversations. Write in Portuguese or English.
          </p>
        </div>
        @if (messages().length) {
          <div class="shrink-0 text-sm">
            @if (confirmClear()) {
              <span class="text-gray-400 mr-2">Erase the coach's memory?</span>
              <button class="text-red-400 hover:text-red-300 mr-2" (click)="clear()">Erase</button>
              <button class="text-gray-400 hover:text-gray-200" (click)="confirmClear.set(false)">Cancel</button>
            } @else {
              <button class="text-gray-400 hover:text-gray-200" (click)="confirmClear.set(true)">🗑 Clear history</button>
            }
          </div>
        }
      </header>

      <!-- Conversation -->
      <div #scroller class="flex-1 overflow-y-auto card !p-4 sm:!p-5 space-y-4" aria-live="polite" aria-label="Conversation with the coach">
        @if (loading()) {
          <div class="space-y-3">
            <div class="h-12 w-2/3 bg-surface-border/60 rounded-xl animate-pulse"></div>
            <div class="h-12 w-1/2 ml-auto bg-surface-border/60 rounded-xl animate-pulse"></div>
          </div>
        } @else if (!messages().length) {
          <div class="h-full flex flex-col items-center justify-center text-center py-8">
            <p class="text-4xl mb-3" aria-hidden="true">🤖</p>
            <p class="font-semibold">Hi! I'm your DSFR Coach.</p>
            <p class="text-sm text-gray-400 mt-1 max-w-md">
              Ask me what to focus on, how to explain a gap, or let's do a quick mock interview right here.
            </p>
            <div class="flex flex-wrap justify-center gap-2 mt-6 max-w-lg">
              @for (s of suggestions; track s) {
                <button class="text-sm px-3 py-1.5 rounded-full border border-surface-border hover:border-brand text-gray-300 transition-colors"
                        (click)="send(s)" [disabled]="sending()">{{ s }}</button>
              }
            </div>
          </div>
        } @else {
          @for (m of messages(); track m.id) {
            <div class="flex" [class.justify-end]="m.role === 'user'">
              <div class="max-w-[85%] rounded-2xl px-4 py-2.5 text-sm leading-relaxed whitespace-pre-wrap break-words"
                   [class]="m.role === 'user'
                     ? 'bg-brand text-white rounded-br-sm'
                     : 'bg-surface border border-surface-border text-gray-200 rounded-bl-sm'"
                   [class.opacity-60]="m.pending">
                <span class="sr-only">{{ m.role === 'user' ? 'You:' : 'Coach:' }}</span><span data-i18n-skip>{{ m.content }}</span>
                @if (m.role === 'assistant') {
                  <button class="block mt-1.5 text-xs text-gray-400 hover:text-gray-200" (click)="speak(m.content)">🔊 Listen</button>
                }
                @if (m.failed) {
                  <span class="block mt-1 text-xs text-red-200">Not sent</span>
                }
              </div>
            </div>
          }
          @if (sending()) {
            <div class="flex">
              <div class="rounded-2xl rounded-bl-sm px-4 py-3 bg-surface border border-surface-border" aria-label="Coach is typing">
                <span class="inline-flex gap-1">
                  <span class="h-2 w-2 rounded-full bg-gray-400 animate-bounce"></span>
                  <span class="h-2 w-2 rounded-full bg-gray-400 animate-bounce [animation-delay:150ms]"></span>
                  <span class="h-2 w-2 rounded-full bg-gray-400 animate-bounce [animation-delay:300ms]"></span>
                </span>
              </div>
            </div>
          }
        }
      </div>

      @if (error()) {
        <p class="text-red-400 text-sm mt-3 shrink-0" role="alert">
          {{ error() }}
          @if (aiMissing()) { <a routerLink="/ai-settings" class="text-brand hover:text-brand-hover underline">Open AI Settings</a> }
        </p>
      }

      <!-- Composer -->
      <form class="mt-3 flex items-end gap-2 shrink-0" (ngSubmit)="send(draft)">
        <label for="coachInput" class="sr-only">Message to the coach</label>
        <textarea id="coachInput" #input rows="1" class="input resize-none max-h-40" [(ngModel)]="draft" name="draft"
                  placeholder="Ask your coach…" aria-describedby="coachHint" maxlength="2000"
                  (keydown.enter)="onEnter($event)" (input)="autoGrow()"></textarea>
        @if (micSupported) {
          <button type="button" class="shrink-0 h-[42px] w-[42px] rounded-lg border transition-colors"
                  [class]="listening() ? 'border-red-500 text-red-400' : 'border-surface-border text-gray-300 hover:border-brand'"
                  (click)="toggleMic()" [attr.aria-label]="listening() ? 'Stop dictation' : 'Dictate in English'"
                  [attr.aria-pressed]="listening()">🎤</button>
        }
        <span id="coachHint" class="sr-only">Enter sends, Shift+Enter adds a new line.</span>
        <button type="submit" class="btn-primary shrink-0 h-[42px]" [disabled]="sending() || !draft.trim()">Send</button>
      </form>
    </div>
  `
})
export class CoachComponent implements OnInit, OnDestroy {
  private readonly practice = inject(PracticeService);

  @ViewChild('scroller') private scroller?: ElementRef<HTMLDivElement>;
  @ViewChild('input') private input?: ElementRef<HTMLTextAreaElement>;

  readonly messages = signal<ChatLine[]>([]);
  readonly loading = signal(true);
  readonly sending = signal(false);
  readonly error = signal<string | null>(null);
  readonly aiMissing = signal(false);
  readonly confirmClear = signal(false);
  readonly listening = signal(false);

  draft = '';

  readonly suggestions = [
    'What should I focus on this week?',
    'Run a quick mock interview with me',
    'How do I explain my biggest gap for this job?',
    'Como posso melhorar meu inglês para entrevistas?'
  ];

  readonly micSupported = !!((window as any).SpeechRecognition ?? (window as any).webkitSpeechRecognition);
  private recognition: any = null;

  ngOnInit(): void {
    this.practice.coachHistory().subscribe({
      next: (list) => {
        this.messages.set(list);
        this.loading.set(false);
        this.scrollToBottom();
      },
      error: () => {
        this.loading.set(false);
        this.error.set('Could not load the conversation.');
      }
    });
  }

  ngOnDestroy(): void {
    speechSynthesis.cancel();
    this.recognition?.abort();
  }

  onEnter(event: Event): void {
    const e = event as KeyboardEvent;
    if (e.shiftKey || e.isComposing) return;
    e.preventDefault();
    this.send(this.draft);
  }

  send(text: string): void {
    const message = text.trim();
    if (!message || this.sending()) return;
    this.recognition?.stop();
    this.error.set(null);
    this.aiMissing.set(false);
    this.confirmClear.set(false);

    const tempId = `pending-${Date.now()}`;
    // A retry replaces the line that failed instead of duplicating it.
    this.messages.update((list) => [
      ...list.filter((m) => !m.failed),
      { id: tempId, role: 'user', content: message, created_at: new Date().toISOString(), pending: true }
    ]);
    this.draft = '';
    this.autoGrow();
    this.sending.set(true);
    this.scrollToBottom();

    this.practice.askCoach(message).subscribe({
      next: ({ user, assistant }) => {
        this.messages.update((list) => [...list.filter((m) => m.id !== tempId), user, assistant]);
        this.sending.set(false);
        this.scrollToBottom();
      },
      error: (err) => {
        this.sending.set(false);
        // Nothing was stored server-side: mark the line and give the text back.
        this.messages.update((list) =>
          list.map((m) => (m.id === tempId ? { ...m, pending: false, failed: true } : m))
        );
        this.draft = message;
        if (err.status === 503) {
          this.aiMissing.set(true);
          this.error.set('AI is not configured. Connect your API key to talk to the coach.');
        } else {
          this.error.set(err.error?.error ?? 'The coach could not answer. Please try again.');
        }
      }
    });
  }

  clear(): void {
    this.practice.clearCoach().subscribe({
      next: () => {
        this.messages.set([]);
        this.confirmClear.set(false);
      },
      error: () => this.error.set('Could not clear the history.')
    });
  }

  toggleMic(): void {
    if (this.listening()) {
      this.recognition?.stop();
      return;
    }
    const SR = (window as any).SpeechRecognition ?? (window as any).webkitSpeechRecognition;
    if (!SR) return;
    const rec = new SR();
    rec.lang = 'en-US';
    rec.interimResults = false;
    rec.continuous = true;
    const base = this.draft ? this.draft.trimEnd() + ' ' : '';
    let heard = '';
    rec.onresult = (e: any) => {
      for (let i = e.resultIndex; i < e.results.length; i++) {
        if (e.results[i].isFinal) heard += e.results[i][0].transcript.trim() + ' ';
      }
      this.draft = (base + heard).trimEnd();
      this.autoGrow();
    };
    rec.onend = () => this.listening.set(false);
    rec.onerror = () => this.listening.set(false);
    this.recognition = rec;
    this.listening.set(true);
    rec.start();
  }

  autoGrow(): void {
    const el = this.input?.nativeElement;
    if (!el) return;
    queueMicrotask(() => {
      el.style.height = 'auto';
      el.style.height = `${Math.min(el.scrollHeight, 160)}px`;
    });
  }

  speak(text: string): void {
    speechSynthesis.cancel();
    const u = new SpeechSynthesisUtterance(text.replace(/💬/g, ''));
    // Answers come in the language the user wrote in; let the browser pick.
    u.lang = /[ãõçéêáíóú]/i.test(text) ? 'pt-BR' : 'en-US';
    u.rate = 0.95;
    speechSynthesis.speak(u);
  }

  private scrollToBottom(): void {
    setTimeout(() => {
      const el = this.scroller?.nativeElement;
      if (el) el.scrollTop = el.scrollHeight;
    });
  }
}
