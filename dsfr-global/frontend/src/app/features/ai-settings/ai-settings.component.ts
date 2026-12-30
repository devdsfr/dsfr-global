import { Component, OnInit, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';

import { PracticeService } from '../../core/services/practice.service';
import { AITestResult } from '../../core/models/practice.model';

interface ProviderOption {
  id: string;
  label: string;
  keyHint: string;
  defaultModel: string;
  consoleUrl: string;
  /** Short note shown under the key field. */
  note: string;
}

/** Same rule as the server: model names start with a letter (gpt-4o-mini, gemini-…, openai/gpt-oss-120b). */
const MODEL_NAME = /^[A-Za-z][A-Za-z0-9._/-]{1,79}$/;

@Component({
  selector: 'app-ai-settings',
  standalone: true,
  imports: [ReactiveFormsModule],
  template: `
    <div class="p-8 max-w-3xl mx-auto">
      <header class="mb-8">
        <h1 class="text-2xl font-bold">AI Settings</h1>
        <p class="text-gray-400 mt-1">
          Connect your own AI provider. Your key is stored encrypted and used only to
          generate your interview practice.
        </p>
      </header>

      @if (current()) {
        <div class="card mb-6 border-l-4" [class]="testResult() && !testResult()!.ok ? 'border-l-red-500' : 'border-l-emerald-500'">
          <p class="text-sm">
            <span class="text-gray-300">🔑 Saved:</span>
            <span class="font-medium"> {{ providerLabel(current()!.provider) }}</span>
            <span class="text-gray-400"> · key {{ current()!.masked_key }}</span>
            @if (current()!.model) {
              <span class="text-gray-400"> · model {{ current()!.model }}</span>
            }
          </p>
          @if (current()!.model && !validModel(current()!.model)) {
            <p class="text-amber-400 text-xs mt-2" role="alert">
              <span>The saved model doesn't look like a model name, so the default model is used instead. To fix it, paste your key again below, leave Model empty and save.</span>
            </p>
          }

          <div class="mt-4 flex flex-col sm:flex-row sm:items-center gap-3">
            <button type="button" class="shrink-0 rounded-lg border border-surface-border px-4 py-2 text-sm text-gray-200 hover:border-brand transition-colors disabled:opacity-50"
                    (click)="test()" [disabled]="testing()">
              {{ testing() ? 'Testing…' : '⚡ Test connection' }}
            </button>
            <div aria-live="polite" class="text-sm min-w-0">
              @if (testing()) {
                <span class="text-gray-400">Sending a test message to {{ providerLabel(current()!.provider) }}…</span>
              } @else if (testResult()) {
                @if (testResult(); as t) {
                  @if (t.ok) {
                    <span class="text-emerald-400">✓ Working</span>
                    <span class="text-gray-400"> — {{ providerLabel(t.provider) || 'Server AI' }} · {{ t.model || 'default model' }} answered in {{ seconds(t.latency_ms) }}s</span>
                  } @else {
                    <span class="text-red-400 break-words">✗ Not working — {{ t.error }}</span>
                  }
                }
              }
            </div>
          </div>
          @if (testResult()?.model_ignored) {
            <p class="text-xs text-amber-300/90 mt-2">
              The saved model "{{ current()!.model }}" is not a valid model name, so {{ testResult()!.model }} was used.
              Leave the Model field empty and save again to clear it.
            </p>
          }
          @if (testResult(); as t) {
            @if (!t.ok && t.error && isAuthError(t.error)) {
              <p class="text-xs text-gray-400 mt-2">
                The provider rejected the key. Check that it is active and copied in full at
                <a [href]="consoleFor(t.provider)" target="_blank" rel="noopener" class="text-brand hover:text-brand-hover">{{ consoleFor(t.provider) }}</a>,
                then paste it again below.
              </p>
            }
          }
        </div>
      }

      <form [formGroup]="form" (ngSubmit)="save()" class="card space-y-5" autocomplete="off">
        <div>
          <label class="label">Provider</label>
          <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
            @for (p of providers; track p.id) {
              <button type="button"
                      (click)="selectProvider(p.id)"
                      class="rounded-lg border px-4 py-3 text-sm text-left transition-colors"
                      [class]="form.value.provider === p.id
                        ? 'border-brand bg-brand/10 text-brand'
                        : 'border-surface-border text-gray-300 hover:bg-white/5'">
                <span class="font-semibold block">{{ p.label }}</span>
                <span class="text-xs text-gray-400">{{ p.defaultModel }}</span>
              </button>
            }
          </div>
        </div>

        <div>
          <label class="label" for="api_key">API key</label>
          <!-- new-password: browsers won't fill a saved site password in here. -->
          <input id="api_key" name="ai-api-key" type="password" class="input font-mono" formControlName="api_key"
                 [placeholder]="selectedProvider().keyHint" autocomplete="new-password" spellcheck="false"
                 data-lpignore="true" data-1p-ignore />
          <p class="text-xs text-gray-400 mt-1.5">
            Create one at
            <a [href]="selectedProvider().consoleUrl" target="_blank" rel="noopener"
               class="text-brand hover:text-brand-hover">{{ selectedProvider().consoleUrl }}</a>.
            {{ selectedProvider().note }}
          </p>
        </div>

        @if (keyWarning(); as warning) {
          <p class="text-amber-400 text-sm">{{ warning }}</p>
        }

        <div>
          <label class="label" for="model">Model <span class="text-gray-400">(optional)</span></label>
          <!-- Not a username: keep the browser's autofill out of this field. -->
          <input id="model" name="ai-model-name" type="text" class="input font-mono" formControlName="model"
                 [placeholder]="'default: ' + selectedProvider().defaultModel"
                 autocomplete="off" autocapitalize="off" spellcheck="false" data-lpignore="true" data-1p-ignore
                 [attr.aria-invalid]="modelInvalid()" aria-describedby="model-help" />
          @if (modelInvalid()) {
            <p id="model-help" class="text-amber-400 text-xs mt-1.5" role="alert">
              <span>This doesn't look like a model name — model names start with a letter (e.g.</span>&ngsp;<code>{{ selectedProvider().defaultModel }}</code><span>). Clear it to use the default.</span>
              &ngsp;<button type="button" class="underline" (click)="form.controls.model.setValue('')">Clear</button>
            </p>
          } @else {
            <p id="model-help" class="text-xs text-gray-400 mt-1.5">Leave it empty to use the recommended model.</p>
          }
        </div>

        @if (error()) {
          <p class="text-red-400 text-sm">{{ error() }}</p>
        }
        @if (saved()) {
          <p class="text-emerald-400 text-sm">AI provider connected ✓ — you can now generate interviews.</p>
        }

        <button type="submit" class="btn-primary" [disabled]="form.invalid || saving()">
          {{ saving() ? 'Saving…' : 'Save & connect' }}
        </button>
      </form>
    </div>
  `
})
export class AiSettingsComponent implements OnInit {
  private readonly fb = inject(FormBuilder);
  private readonly practice = inject(PracticeService);

  readonly providers: ProviderOption[] = [
    { id: 'groq', label: 'Groq (free)', keyHint: 'gsk_...', defaultModel: 'openai/gpt-oss-120b',
      consoleUrl: 'https://console.groq.com/keys',
      note: 'Free plan, no card: ~1,000 requests/day. Text only — it cannot read screenshots or PDFs (paste the text instead).' },
    { id: 'gemini', label: 'Google Gemini', keyHint: 'AIza...', defaultModel: 'gemini-flash-latest',
      consoleUrl: 'https://aistudio.google.com',
      note: 'Free plan is small (~20 requests/day per model). Reads screenshots and PDFs.' },
    { id: 'deepseek', label: 'DeepSeek', keyHint: 'sk-...', defaultModel: 'deepseek-flash',
      consoleUrl: 'https://platform.deepseek.com/api_keys',
      note: 'Paid but very cheap — a few dollars of credit lasts a long time. Text only — it cannot read screenshots or PDFs (paste the text instead).' },
    { id: 'openai', label: 'OpenAI', keyHint: 'sk-...', defaultModel: 'gpt-4o-mini',
      consoleUrl: 'https://platform.openai.com', note: 'Paid — the account needs credits.' },
    { id: 'anthropic', label: 'Anthropic', keyHint: 'sk-ant-...', defaultModel: 'claude-haiku-4.5',
      consoleUrl: 'https://console.anthropic.com', note: 'Paid — the account needs credits.' }
  ];

  readonly saving = signal(false);
  readonly saved = signal(false);
  readonly error = signal<string | null>(null);
  readonly testing = signal(false);
  readonly testResult = signal<AITestResult | null>(null);
  readonly current = signal<{ provider: string; masked_key: string; model: string } | null>(null);

  readonly form = this.fb.nonNullable.group({
    provider: ['groq', [Validators.required]],
    api_key: ['', [Validators.required, Validators.minLength(20)]],
    model: ['', [Validators.pattern(MODEL_NAME), Validators.maxLength(80)]]
  });

  validModel(m: string): boolean {
    return MODEL_NAME.test(m);
  }

  /** A value is there but it can't be a model name (e.g. a stray number). */
  modelInvalid(): boolean {
    const c = this.form.controls.model;
    return !!c.value && c.invalid;
  }

  /** Display name without the "(free)" suffix, e.g. "DeepSeek", "Groq". */
  providerLabel(id: string): string {
    const label = this.providers.find((p) => p.id === id)?.label ?? id;
    return label.replace(/\s*\(.*\)$/, '');
  }

  selectedProvider(): ProviderOption {
    return this.providers.find((p) => p.id === this.form.value.provider) ?? this.providers[0];
  }

  selectProvider(id: string): void {
    this.form.patchValue({ provider: id });
  }

  /**
   * A light format check so an obviously wrong value (a project number, a
   * pasted URL) is caught here instead of failing later as an opaque provider
   * error. Gemini keys come in more than one valid shape, so it is only a hint.
   */
  keyWarning(): string | null {
    const { provider, api_key } = this.form.getRawValue();
    if (!api_key) return null;
    if (provider === 'gemini' && !api_key.startsWith('AIza') && !api_key.startsWith('AQ.')) {
      return 'That does not look like a Gemini API key — create one in AI Studio → Get API key.';
    }
    if (provider === 'groq' && !api_key.startsWith('gsk_')) {
      return 'Groq API keys start with "gsk_".';
    }
    if (provider === 'deepseek' && !api_key.startsWith('sk-')) {
      return 'DeepSeek API keys start with "sk-".';
    }
    if (provider === 'openai' && !api_key.startsWith('sk-')) {
      return 'OpenAI API keys start with "sk-".';
    }
    if (provider === 'anthropic' && !api_key.startsWith('sk-ant-')) {
      return 'Anthropic API keys start with "sk-ant-".';
    }
    return null;
  }

  ngOnInit(): void {
    this.practice.getAISettings().subscribe({
      next: (s) => {
        if (s.has_key) {
          this.current.set({ provider: s.provider, masked_key: s.masked_key, model: s.model });
          this.form.patchValue({ provider: s.provider, model: s.model });
        }
      },
      error: () => void 0
    });
  }

  test(): void {
    this.testing.set(true);
    this.testResult.set(null);
    this.practice.testAI().subscribe({
      next: (r) => {
        this.testing.set(false);
        this.testResult.set(r);
      },
      error: (err) => {
        this.testing.set(false);
        this.testResult.set({
          ok: false, source: 'none', provider: '', model: '', model_ignored: false, latency_ms: 0,
          error: err.error?.error ?? 'Could not reach the server.'
        });
      }
    });
  }

  seconds(ms: number): string {
    return (ms / 1000).toFixed(1);
  }

  isAuthError(message: string): boolean {
    return /auth|invalid.*key|api key|unauthori[sz]ed|permission|401|403/i.test(message);
  }

  consoleFor(provider: string): string {
    return this.providers.find((p) => p.id === provider)?.consoleUrl ?? '';
  }

  save(): void {
    if (this.form.invalid) return;
    this.saving.set(true);
    this.saved.set(false);
    this.error.set(null);
    this.practice.saveAISettings(this.form.getRawValue()).subscribe({
      next: (s) => {
        this.saving.set(false);
        this.saved.set(true);
        this.current.set({ provider: s.provider, masked_key: s.masked_key, model: s.model });
        this.form.patchValue({ api_key: '' });
        // Saving only stores the key; testing proves the provider accepts it.
        this.test();
      },
      error: (err) => {
        this.saving.set(false);
        this.error.set(err.error?.error ?? 'Could not save. Check the key and try again.');
      }
    });
  }
}
