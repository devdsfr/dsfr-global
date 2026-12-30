import { I18nService } from '../../core/i18n/i18n.service';
import { Component, OnDestroy, OnInit, computed, inject, signal } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { forkJoin, of } from 'rxjs';
import { catchError } from 'rxjs/operators';

import {
  Evaluation,
  Interview,
  InterviewFocus,
  Job,
  SessionAnswerScore,
  ProgressCounter,
  SessionScore,
  Topic,
  TopicScore
} from '../../core/models/practice.model';
import { PracticeService } from '../../core/services/practice.service';
import { ProgressCounterComponent } from '../progress/progress-counter.component';
import { ProgressStore } from '../../core/services/progress-store.service';
import { ModuleProgress, ScaffoldLevel } from '../../core/models/progression.model';
import { ProgressionService } from '../../core/services/progression.service';
import { LevelPanelComponent } from '../../shared/progression/level-panel.component';
import { LEVELS, buildScaffold } from '../../shared/progression/scaffold';

/** A silence this long between recognition results counts as a freeze. */
const LONG_PAUSE_MS = 2500;

/**
 * Probing questions an interviewer improvises after an answer. Asked at the
 * higher levels so the candidate can't rely on a memorised script.
 */
const FOLLOW_UPS = [
  'Can you give me a concrete example of that?',
  'What would you do differently if you did it again?',
  'How did you measure the impact?',
  'Why did you choose that approach over the alternatives?',
  'What was the hardest part, and how did you handle it?',
  'How would you explain that to a non-technical stakeholder?',
  'What trade-offs did you consider?',
  'What happens if that service goes down in production?',
  'How did your team react to that decision?',
  'What did you learn from that experience?',
  'How would that work at ten times the scale?',
  'Who else was involved, and what was your specific part?'
];

interface TimedAnswer {
  turn_index: number;
  transcript: string;
  duration_ms: number;
  long_pauses: number;
  longest_pause_ms: number;
}

interface FollowUpAnswer extends TimedAnswer {
  question: string;
}

type Stage = 'loading' | 'setup' | 'ready' | 'generating' | 'practicing' | 'finished';

/** Minimal typing for the browser SpeechRecognition API (not in lib.dom). */
interface SpeechRecognitionLike extends EventTarget {
  lang: string;
  continuous: boolean;
  interimResults: boolean;
  maxAlternatives: number;
  start(): void;
  stop(): void;
  onresult: ((e: any) => void) | null;
  onerror: ((e: any) => void) | null;
  onend: (() => void) | null;
}

@Component({
  selector: 'app-interviews',
  standalone: true,
  imports: [RouterLink, ProgressCounterComponent, LevelPanelComponent],
  template: `
    <!-- Practice happens in English: this screen is never translated. -->
    @if (i18n.lang() === 'pt') {
      <p class="max-w-4xl mx-auto px-4 sm:px-8 pt-4 sm:pt-6 -mb-2 text-xs text-gray-400">
        🇺🇸 This screen stays in English on purpose: it is your interview practice. The rest of the site follows the language you chose.
      </p>
    }
    <div class="p-4 sm:p-8 max-w-4xl mx-auto" data-i18n-skip>
      @switch (stage()) {

        @case ('loading') {
          <!-- Same shape as the screen that is coming, never an empty card. -->
          <header class="mb-8">
            <h1 class="text-2xl font-bold">DSFR Interview</h1>
            <p class="text-gray-400 mt-1">Loading your resume, target jobs and level…</p>
          </header>
          <div class="space-y-6" aria-busy="true" aria-live="polite">
            <div class="card space-y-3 animate-pulse">
              <div class="h-3 w-28 rounded bg-surface-border"></div>
              <div class="h-5 w-56 rounded bg-surface-border"></div>
              <div class="grid grid-cols-2 gap-4 pt-2">
                @for (i of [1, 2, 3, 4]; track i) { <div class="h-2 rounded bg-surface-border"></div> }
              </div>
            </div>
            <div class="card space-y-4 animate-pulse">
              <div class="h-3 w-24 rounded bg-surface-border"></div>
              <div class="h-10 rounded-lg bg-surface-border"></div>
              <div class="flex gap-2">@for (i of [1, 2, 3]; track i) { <div class="h-8 w-24 rounded-lg bg-surface-border"></div> }</div>
              <div class="h-11 w-56 rounded-lg bg-surface-border"></div>
            </div>
          </div>
        }

        @case ('setup') {
          <header class="mb-8">
            <h1 class="text-2xl font-bold">DSFR Interview</h1>
            <p class="text-gray-400 mt-1">Practice a realistic interview, speak your answers, and get scored.</p>
          </header>
          <div class="card">
            <h2 class="font-semibold mb-3">Before you start</h2>
            <ul class="space-y-2 text-sm">
              <li class="flex items-center gap-2">
                <span [class]="hasResume() ? 'text-emerald-400' : 'text-gray-400'">{{ hasResume() ? '✓' : '○' }}</span>
                <a routerLink="/resume" class="text-brand hover:text-brand-hover">Upload your CV</a>
              </li>
              <li class="flex items-center gap-2">
                <span [class]="jobs().length ? 'text-emerald-400' : 'text-gray-400'">{{ jobs().length ? '✓' : '○' }}</span>
                <a routerLink="/job" class="text-brand hover:text-brand-hover">Add a target job</a>
              </li>
            </ul>
          </div>
        }

        @case ('ready') {
          <header class="mb-8">
            <h1 class="text-2xl font-bold">DSFR Interview</h1>
            <p class="text-gray-400 mt-1">The interviewer speaks, the teleprompter guides you, and the AI scores what you say.</p>
          </header>

          <div class="mb-6">
            <app-level-panel [progress]="flowLevel()" title="Mock interview" (progressChange)="flowLevel.set($event)" />
          </div>

          @if (!aiReady()) {
            <div class="card mb-4 border-l-4 border-l-amber-500">
              <p class="text-sm text-gray-300">
                ⚠️ No AI provider connected.
                <a routerLink="/ai-settings" class="text-brand hover:text-brand-hover">Connect your API key</a> first.
              </p>
            </div>
          }
          @if (!micSupported()) {
            <div class="card mb-4 border-l-4 border-l-amber-500">
              <p class="text-sm text-gray-300">
                ⚠️ Voice recording needs Chrome or Edge. You can still practice reading aloud, but answers won't be scored.
              </p>
            </div>
          }

          <div class="card space-y-4">
            <div>
              <label class="label" for="jobSelect">Practice for</label>
              <select id="jobSelect" class="input" [value]="selectedJobId()"
                      (change)="selectJob($any($event.target).value)">
                @for (job of jobs(); track job.id) {
                  <option [value]="job.id">{{ job.title }}@if (job.company) { — {{ job.company }} }</option>
                }
              </select>
              @if (jobById(selectedJobId()); as sj) {
                <p class="text-xs text-gray-400 mt-2">
                  📄 Resume: {{ sj.has_tailored_resume ? 'tailored for this job' : 'your base resume' }}
                  @if (sj.resume_score > 0) { ({{ sj.resume_score.toFixed(1) }}/10) }
                  · <a [routerLink]="['/tailor']" [queryParams]="{ job: sj.id }" class="text-brand hover:text-brand-hover">
                    {{ sj.has_tailored_resume ? 'Re-match' : 'Tailor it in Resume Match' }}</a>
                </p>
              }
            </div>

            <div>
              <label class="label">Focus</label>
              <div class="flex flex-wrap gap-2">
                @for (f of focusOptions; track f.value) {
                  <button type="button" [title]="f.hint"
                          class="px-3 py-1.5 rounded-lg text-sm border transition-colors"
                          [class]="focus() === f.value
                            ? 'bg-brand border-brand text-white'
                            : 'border-surface-border text-gray-400 hover:text-gray-200'"
                          (click)="setFocus(f.value)">{{ f.label }}</button>
                }
              </div>
            </div>

            <div>
              <label class="label">English level</label>
              <div class="flex flex-wrap gap-2">
                @for (l of levelOptions; track l.value) {
                  <button type="button" [title]="l.hint"
                          class="px-3 py-1.5 rounded-lg text-sm border transition-colors"
                          [class]="level() === l.value
                            ? 'bg-brand border-brand text-white'
                            : 'border-surface-border text-gray-400 hover:text-gray-200'"
                          (click)="setLevel(l.value)">{{ l.label }}</button>
                }
              </div>
            </div>

            @if (topics().length) {
              <div>
                <div class="flex items-baseline justify-between mb-2">
                  <label class="label mb-0">Topics</label>
                  <button type="button" class="text-xs text-brand hover:text-brand-hover"
                          (click)="clearTopics()"
                          [disabled]="!selectedTopics().length">Clear</button>
                </div>
                <div class="flex flex-wrap gap-2">
                  @for (t of topics(); track t.id) {
                    <button type="button" [title]="t.description"
                            class="px-3 py-1.5 rounded-full text-sm border transition-colors"
                            [class]="selectedTopics().includes(t.id)
                              ? 'bg-brand border-brand text-white'
                              : 'border-surface-border text-gray-400 hover:text-gray-200'"
                            (click)="toggleTopic(t.id)">{{ t.label }}</button>
                  }
                </div>
                <p class="text-xs text-gray-400 mt-2">
                  {{ selectedTopics().length
                      ? 'Technical questions will stay inside these subjects.'
                      : 'No selection — the job posting decides the subjects.' }}
                </p>
              </div>
            }

            @if (weakTopics().length) {
              <div class="rounded-lg bg-black/30 border border-surface-border p-3">
                <p class="text-xs uppercase tracking-wider text-gray-400 mb-2">Weakest so far</p>
                <div class="space-y-2">
                  @for (t of weakTopics(); track t.topic) {
                    <div>
                      <div class="flex justify-between text-sm mb-1">
                        <button type="button" class="text-gray-300 hover:text-brand"
                                (click)="toggleTopic(t.topic)">{{ t.label }}</button>
                        <span class="text-gray-400">{{ t.average_content }} · {{ t.answers }}x</span>
                      </div>
                      <div class="h-1 bg-surface-border rounded-full overflow-hidden">
                        <div class="h-full bg-amber-500 rounded-full"
                             [style.width.%]="t.average_content"></div>
                      </div>
                    </div>
                  }
                </div>
                <p class="text-xs text-gray-400 mt-2">Click a topic to add it to the next session.</p>
              </div>
            }

            @if (interview() && filtersChanged()) {
              <p class="text-sm text-amber-300/90" role="status">
                Filters changed — generate a new interview to apply them. Replaying the saved
                script would repeat the same questions.
              </p>
            } @else if (interview()) {
              <p class="text-sm text-gray-400">
                Saved script: {{ interview()!.turns.length }} questions ({{ interview()!.level }}).
                Each new interview avoids the questions you were already asked.
              </p>
            }
            <div class="flex flex-wrap gap-3">
              <!-- Generating fresh is the default action; replaying the last
                   script is secondary, so new filters are never silently ignored. -->
              <button class="btn-primary" (click)="generate()">
                {{ interview() ? '✨ Generate new interview' : '✨ Generate my interview' }}
              </button>
              @if (interview()) {
                <button class="btn-primary bg-surface-border hover:bg-surface-border/70"
                        (click)="startPractice()">↻ Replay last script</button>
              }
            </div>
            @if (error()) { <p class="text-red-400 text-sm">{{ error() }}</p> }
            @if (progress()) {
              <div class="pt-4 mt-2 border-t border-surface-border">
                <app-progress-counter [counter]="progress()" />
              </div>
            }
          </div>
        }

        @case ('generating') {
          <div class="card text-center py-16">
            <div class="inline-block h-8 w-8 border-2 border-brand border-t-transparent rounded-full animate-spin mb-4"></div>
            <p class="font-semibold">Building your interview…</p>
            <p class="text-gray-400 text-sm mt-1">Reading your resume and the job posting. ~20 seconds.</p>
          </div>
        }

        @case ('practicing') {
          <div class="mb-6 flex items-center justify-between">
            <p class="text-sm text-gray-400">Question {{ current() + 1 }} of {{ interview()!.turns.length }}</p>
            <button class="text-sm text-gray-400 hover:text-gray-300" (click)="endSession()">End session</button>
          </div>
          <div class="h-1.5 bg-surface-border rounded-full mb-8 overflow-hidden">
            <div class="h-full bg-brand rounded-full transition-all duration-500"
                 [style.width.%]="((current() + 1) / interview()!.turns.length) * 100"></div>
          </div>

          <div class="card mb-6 border-l-4 border-l-brand">
            <div class="flex items-start justify-between gap-4">
              <div>
                <div class="flex items-center gap-2 mb-2">
                  <p class="text-xs uppercase tracking-wider text-gray-400">🎙 Interviewer</p>
                  @if (turn().topic) {
                    <span class="text-xs px-2 py-0.5 rounded-full bg-brand/15 text-brand border border-brand/30">
                      {{ topicLabel(turn().topic) }}
                    </span>
                  }
                </div>
                <p class="text-lg">{{ turn().interviewer }}</p>
              </div>
              <button class="shrink-0 text-sm text-brand hover:text-brand-hover"
                      (click)="speak()" [disabled]="speaking()">
                {{ speaking() ? '🔊 Speaking…' : '🔊 Repeat' }}
              </button>
            </div>
          </div>

          <div class="card bg-black/40 border-brand/30 mb-6">
            <div class="flex flex-wrap items-center justify-between gap-2 mb-4">
              <p class="text-xs uppercase tracking-wider text-gray-400">{{ teleprompterTitle() }}</p>
              <span class="text-xs px-2 py-0.5 rounded-full border border-brand/40 text-brand">Level {{ sessionLevel() }} · {{ levelLabel(sessionLevel()) }}</span>
            </div>
            @switch (sessionLevel()) {
              @case (1) { <p class="text-2xl leading-relaxed font-medium tracking-wide">{{ turn().answer }}</p> }
              @case (2) {
                <ol class="space-y-2 text-xl leading-relaxed font-medium">
                  @for (line of scaffold().partial; track $index) { <li>{{ line }}</li> }
                </ol>
              }
              @case (3) {
                <ul class="flex flex-wrap gap-2">
                  @for (a of scaffold().anchors; track $index) { <li class="text-base px-3 py-1.5 rounded-lg bg-brand/15 text-brand">{{ a }}</li> }
                </ul>
              }
              @default {
                <p class="text-lg text-gray-300">No draft — answer directly, like in the real interview.</p>
                @if (transcript()) {
                  <details class="mt-3">
                    <summary class="text-sm text-gray-400 cursor-pointer">Show the model answer</summary>
                    <p class="text-base leading-relaxed text-gray-200 mt-2">{{ turn().answer }}</p>
                  </details>
                }
              }
            }
          </div>

          <!-- Recorder -->
          <div class="card mb-6">
            <div class="flex items-center justify-between gap-4 mb-3">
              <p class="text-xs uppercase tracking-wider text-gray-400" id="answerLabel">
                <span aria-hidden="true">🎤</span> Your answer
              </p>
              @if (micSupported()) {
                <button class="px-4 py-2 rounded-lg text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand focus-visible:ring-offset-2 focus-visible:ring-offset-surface-card"
                        [class]="recording()
                          ? 'bg-red-500/20 text-red-300 border border-red-500/50 motion-safe:animate-pulse'
                          : 'bg-brand text-white hover:bg-brand-hover'"
                        (click)="toggleRecording()">
                  {{ recording() ? '⏹ Stop and score' : '● Record my answer' }}
                </button>
              }
            </div>

            @if (transcript()) {
              <!-- Editable: speech-to-text mangles technical terms, and the score
                   should reflect what you said, not what the engine misheard. -->
              <textarea rows="3" aria-labelledby="answerLabel"
                        class="input text-sm bg-black/30 mb-2"
                        [value]="transcript()"
                        (input)="onTranscriptEdit($any($event.target).value)"></textarea>
              <p class="text-xs text-gray-400 mb-3">
                Misheard a technical term? Fix it above and re-score.
              </p>
            } @else if (recording()) {
              <p class="text-sm text-gray-400 italic">Listening… speak now.</p>
            } @else {
              <p class="text-sm text-gray-400 italic">{{ sessionLevel() === 1 ? 'Press record and read the teleprompter out loud.' : 'Press record and answer out loud.' }}</p>
            }

            <div aria-live="polite" class="min-h-[1.25rem]">
              @if (transcript()) {
                <p class="text-sm text-emerald-300/90">
                  Answer saved. Press next — you get one score at the end.
                </p>
              }
              @if (evalError()) {
                <p class="text-red-400 text-sm" role="alert">{{ evalError() }}</p>
              }
            </div>
          </div>

          <!-- Unpredictable follow-up (levels 3-4) -->
          @if (followUp(); as fq) {
            <div class="card mb-6 border-l-4 border-l-amber-400" aria-live="polite">
              <div class="flex items-start justify-between gap-4 mb-3">
                <div>
                  <p class="text-xs uppercase tracking-wider text-gray-400 mb-1">🎲 Follow-up — not in the script</p>
                  <p class="text-lg">{{ fq.question }}</p>
                </div>
                <button class="shrink-0 text-sm text-brand hover:text-brand-hover" (click)="say(fq.question)">🔊 Repeat</button>
              </div>
              @if (micSupported()) {
                <button class="px-4 py-2 rounded-lg text-sm font-medium transition-colors"
                        [class]="followRecording() ? 'bg-red-500/20 text-red-300 border border-red-500/50' : 'bg-brand text-white hover:bg-brand-hover'"
                        (click)="toggleFollowUpRecording()" [disabled]="recording()">
                  {{ followRecording() ? '⏹ Stop' : '● Answer the follow-up' }}
                </button>
              }
              @if (followTranscript()) {
                <textarea rows="2" class="input text-sm bg-black/30 mt-3" [value]="followTranscript()"
                          (input)="onFollowUpEdit($any($event.target).value)" aria-label="Follow-up answer"></textarea>
                <p class="text-sm text-emerald-300/90 mt-1">Follow-up answer saved — it is scored at the end.</p>
              }
            </div>
          }

          <!-- Feedback -->
          @if (evaluation(); as ev) {
            <div class="card mb-6 border-l-4 border-l-emerald-500">
              <div class="flex items-baseline gap-3 mb-4">
                <span class="text-3xl font-bold">{{ ev.score }}</span>
                <span class="text-gray-400">/100</span>
              </div>
              <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 mb-5">
                @for (m of metrics(ev); track m.label) {
                  <div>
                    <p class="text-xs text-gray-400 mb-1">{{ m.label }}</p>
                    <div class="h-1.5 bg-surface-border rounded-full overflow-hidden">
                      <div class="h-full rounded-full"
                           [class]="m.label === 'Content' ? 'bg-amber-400' : 'bg-brand'"
                           [style.width.%]="m.value"></div>
                    </div>
                    <p class="text-xs text-gray-400 mt-1">{{ m.value }}</p>
                  </div>
                }
              </div>

              @if (hasContentGrade(ev)) {
                <div class="grid sm:grid-cols-2 gap-4 mb-5">
                  @if (ev.covered.length) {
                    <div>
                      <p class="text-xs uppercase tracking-wider text-gray-400 mb-2">Points you covered</p>
                      <ul class="space-y-1">
                        @for (point of ev.covered; track point) {
                          <li class="text-sm text-emerald-300/90 flex gap-2">
                            <span class="shrink-0">✓</span><span>{{ point }}</span>
                          </li>
                        }
                      </ul>
                    </div>
                  }
                  @if (ev.missed.length) {
                    <div>
                      <p class="text-xs uppercase tracking-wider text-gray-400 mb-2">Points you missed</p>
                      <ul class="space-y-1">
                        @for (point of ev.missed; track point) {
                          <li class="text-sm text-amber-300/90 flex gap-2">
                            <span class="shrink-0">○</span><span>{{ point }}</span>
                          </li>
                        }
                      </ul>
                    </div>
                  }
                </div>
              } @else {
                <p class="text-xs text-gray-400 mb-5">
                  This question has no content rubric — language feedback only. Generate a new
                  interview to get technical scoring.
                </p>
              }
              @if (ev.tips.length) {
                <p class="text-xs uppercase tracking-wider text-gray-400 mb-2">Tips</p>
                <ul class="space-y-1.5 mb-4">
                  @for (tip of ev.tips; track tip) {
                    <li class="text-sm text-gray-300">• {{ tip }}</li>
                  }
                </ul>
              }
              @if (ev.improved) {
                <p class="text-xs uppercase tracking-wider text-gray-400 mb-2">Better way to say it</p>
                <p class="text-sm text-emerald-300/90 italic">"{{ ev.improved }}"</p>
              }
            </div>
          }

          <div class="flex justify-between">
            <button class="btn-primary bg-surface-border hover:bg-surface-border/70"
                    (click)="previous()" [disabled]="current() === 0">← Previous</button>
            <button class="btn-primary" (click)="next()">
              {{ current() === interview()!.turns.length - 1 ? 'Finish ✓' : 'Next question →' }}
            </button>
          </div>
        }

        @case ('finished') {
          @if (scoring()) {
            <div class="card text-center py-16" aria-live="polite">
              <div class="inline-block h-8 w-8 border-2 border-brand border-t-transparent rounded-full motion-safe:animate-spin mb-4"></div>
              <p class="font-semibold">Scoring your interview…</p>
            </div>
          } @else if (sessionReport()) {
            @if (sessionReport(); as report) {
            <div class="card mb-6 text-center py-10">
              <p class="text-4xl mb-3">🎉</p>
              <h1 class="text-2xl font-bold mb-1">Session complete!</h1>
              <p class="text-gray-400 text-sm mb-6">
                {{ report.answered }} {{ report.answered === 1 ? 'answer' : 'answers' }} recorded.
              </p>
              <p class="text-5xl font-bold">{{ report.score }}<span class="text-xl text-gray-400">/100</span></p>
              <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 max-w-lg mx-auto mt-8 text-left">
                @for (m of reportMetrics(report); track m.label) {
                  <div>
                    <p class="text-xs text-gray-400 mb-1">{{ m.label }}</p>
                    <div class="h-1.5 bg-surface-border rounded-full overflow-hidden">
                      <div class="h-full rounded-full"
                           [class]="m.label === 'Content' ? 'bg-amber-400' : 'bg-brand'"
                           [style.width.%]="m.value"></div>
                    </div>
                    <p class="text-xs text-gray-400 mt-1">{{ m.value }}</p>
                  </div>
                }
              </div>
            </div>

            @if (report.progression) {
              <div class="mb-6">
                <app-level-panel [progress]="report.progression" title="Mock interview" (progressChange)="flowLevel.set($event)" />
              </div>
            }

            @if (report.follow_ups.length) {
              <div class="card mb-6">
                <p class="text-xs uppercase tracking-wider text-gray-400 mb-3">🎲 Follow-up questions</p>
                @for (f of report.follow_ups; track $index) {
                  <div class="py-2 border-t border-surface-border first:border-t-0">
                    <p class="text-sm font-medium">{{ f.question }}</p>
                    <p class="text-sm text-gray-400 mt-1">"{{ f.transcript }}"</p>
                    <p class="text-xs text-gray-400 mt-1">Score {{ f.score }} · Flow {{ f.flow }} · Grammar {{ f.grammar }}</p>
                    @for (tip of f.tips; track tip) { <p class="text-xs text-amber-200/90 mt-1">💡 {{ tip }}</p> }
                  </div>
                }
              </div>
            }

            @if (report.progress) {
              <div class="mb-6">
                <app-progress-counter [counter]="report.progress" [boxed]="true" />
              </div>
            }

            <p class="text-xs uppercase tracking-wider text-gray-400 mb-3">Answer by answer</p>
            @for (answer of report.answers; track answer.turn_index) {
              <div class="card mb-3">
                <div class="flex items-start justify-between gap-3 mb-3">
                  <p class="text-sm font-medium">
                    {{ answer.turn_index + 1 }}. {{ answer.question }}
                    @if (answer.topic) {
                      <span class="ml-1 text-xs px-2 py-0.5 rounded-full bg-brand/15 text-brand border border-brand/30">
                        {{ topicLabel(answer.topic) }}
                      </span>
                    }
                  </p>
                  <span class="shrink-0 text-lg font-bold"
                        [class]="answer.score >= 70 ? 'text-emerald-400'
                                 : answer.score >= 50 ? 'text-amber-400' : 'text-red-400'">
                    {{ answer.score }}
                  </span>
                </div>

                <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 mb-3">
                  @for (m of answerMetrics(answer); track m.label) {
                    <div>
                      <p class="text-xs text-gray-400 mb-1">{{ m.label }}</p>
                      <div class="h-1 bg-surface-border rounded-full overflow-hidden">
                        <div class="h-full rounded-full"
                             [class]="m.label === 'Content' ? 'bg-amber-400' : 'bg-brand'"
                             [style.width.%]="m.value"></div>
                      </div>
                      <p class="text-xs text-gray-400 mt-1">{{ m.value }}</p>
                    </div>
                  }
                </div>

                @if (answer.transcript) {
                  <p class="text-xs uppercase tracking-wider text-gray-400 mb-1">You said</p>
                  <p class="text-sm text-gray-300 bg-black/30 rounded-lg p-3 mb-3">{{ answer.transcript }}</p>
                }

                @if (answer.covered?.length || answer.missed?.length) {
                  <div class="grid sm:grid-cols-2 gap-4 mb-3">
                    @if (answer.covered?.length) {
                      <div>
                        <p class="text-xs uppercase tracking-wider text-gray-400 mb-1">Covered</p>
                        @for (point of answer.covered; track point) {
                          <p class="text-sm text-emerald-300/90">✓ {{ point }}</p>
                        }
                      </div>
                    }
                    @if (answer.missed?.length) {
                      <div>
                        <p class="text-xs uppercase tracking-wider text-gray-400 mb-1">Missed</p>
                        @for (point of answer.missed; track point) {
                          <p class="text-sm text-amber-300/90">○ {{ point }}</p>
                        }
                      </div>
                    }
                  </div>
                }

                @if (answer.tips?.length) {
                  <p class="text-xs uppercase tracking-wider text-gray-400 mb-1">Tips</p>
                  @for (tip of answer.tips; track tip) {
                    <p class="text-sm text-gray-300">• {{ tip }}</p>
                  }
                }
              </div>
            }

            <div class="flex flex-wrap justify-center gap-3 mt-6">
              <button class="btn-primary" (click)="startPractice()">↻ Practice again</button>
              <button class="btn-primary bg-surface-border hover:bg-surface-border/70" (click)="generate()">
                ✨ New interview
              </button>
            </div>
            }
          } @else {
          <div class="card text-center py-14">
            <p class="text-4xl mb-4">🎉</p>
            <h1 class="text-2xl font-bold mb-2">Session complete!</h1>
            @if (evalError()) {
              <p class="text-red-400 text-sm mb-6" role="alert">{{ evalError() }}</p>
            }
            @if (sessionScores().length) {
              <p class="text-gray-400 text-sm mb-6">
                You scored {{ sessionAverage() }}/100 across {{ sessionScores().length }} evaluated
                {{ sessionScores().length === 1 ? 'answer' : 'answers' }}.
              </p>
              <div class="max-w-xs mx-auto mb-8">
                <div class="h-2 bg-surface-border rounded-full overflow-hidden">
                  <div class="h-full bg-brand rounded-full" [style.width.%]="sessionAverage()"></div>
                </div>
              </div>
            } @else {
              <p class="text-gray-400 text-sm mb-8">
                You practiced {{ interview()!.turns.length }} answers. Record your answers next time
                to get scored feedback.
              </p>
            }
            @if (breakdown().length) {
              <div class="max-w-md mx-auto mb-8 text-left">
                <p class="text-xs uppercase tracking-wider text-gray-400 mb-3">Content by topic</p>
                <div class="space-y-2.5">
                  @for (t of breakdown(); track t.topic) {
                    <div>
                      <div class="flex justify-between text-sm mb-1">
                        <span class="text-gray-300">{{ t.label }}</span>
                        <span class="text-gray-400">{{ t.average_content }} · {{ t.answers }}x</span>
                      </div>
                      <div class="h-1.5 bg-surface-border rounded-full overflow-hidden">
                        <div class="h-full rounded-full"
                             [class]="t.average_content >= 70 ? 'bg-emerald-500'
                                      : t.average_content >= 50 ? 'bg-amber-500' : 'bg-red-500'"
                             [style.width.%]="t.average_content"></div>
                      </div>
                    </div>
                  }
                </div>
                @if (weakTopics().length) {
                  <p class="text-sm text-gray-400 mt-4">
                    Drill next: <span class="text-gray-200">{{ weakTopicLabels() }}</span>.
                  </p>
                }
              </div>
            }

            <div class="flex justify-center gap-3">
              <button class="btn-primary" (click)="startPractice()">↻ Practice again</button>
              <button class="btn-primary bg-surface-border hover:bg-surface-border/70" (click)="generate()">
                ✨ New interview
              </button>
            </div>
          </div>
          }
        }
      }
    </div>
  `
})
export class InterviewsComponent implements OnInit, OnDestroy {
  readonly i18n = inject(I18nService);
  private readonly practice = inject(PracticeService);
  private readonly route = inject(ActivatedRoute);

  readonly stage = signal<Stage>('loading');
  readonly interview = signal<Interview | null>(null);
  readonly jobs = signal<Job[]>([]);

  jobById(id: string): Job | undefined {
    return this.jobs().find((j) => j.id === id);
  }
  readonly selectedJobId = signal<string>('');
  readonly current = signal(0);
  readonly speaking = signal(false);
  readonly error = signal<string | null>(null);
  readonly hasResume = signal(false);
  readonly aiReady = signal(false);

  readonly recording = signal(false);
  readonly transcript = signal('');
  readonly evaluation = signal<Evaluation | null>(null);
  readonly evaluating = signal(false);
  readonly evalError = signal<string | null>(null);
  readonly sessionScores = signal<number[]>([]);

  readonly turn = computed(() => this.interview()!.turns[this.current()]);
  readonly micSupported = signal(false);

  readonly topics = signal<Topic[]>([]);
  readonly selectedTopics = signal<string[]>([]);
  readonly focus = signal<InterviewFocus>('mixed');
  readonly level = signal('beginner');
  /** True once any filter moved since the saved script was generated — replaying
   *  that script would silently ignore the new filters. */
  readonly filtersChanged = signal(false);

  readonly levelOptions: ReadonlyArray<{ value: string; label: string; hint: string }> = [
    { value: 'beginner', label: 'Beginner', hint: 'Short, simple sentences (A2).' },
    { value: 'intermediate', label: 'Intermediate', hint: 'Natural, moderate complexity (B1-B2).' },
    { value: 'advanced', label: 'Advanced', hint: 'Rich professional English (C1).' }
  ];
  readonly breakdown = signal<TopicScore[]>([]);

  /** Topics scoring under 70 on content are what the candidate should drill next. */
  readonly weakTopics = computed(() =>
    this.breakdown()
      .filter((t) => t.answers > 0 && t.average_content > 0 && t.average_content < 70)
      .slice(0, 3)
  );

  readonly focusOptions: ReadonlyArray<{ value: InterviewFocus; label: string; hint: string }> = [
    { value: 'language', label: 'English', hint: 'Fluent delivery, light technical depth.' },
    { value: 'mixed', label: 'Balanced', hint: 'Fluency plus real technical experience.' },
    { value: 'technical', label: 'Technical', hint: 'Trade-offs, incidents, decisions you regret.' }
  ];

  private recognition: SpeechRecognitionLike | null = null;
  /** Set while an answer is being recorded; cleared when navigating away so
   *  leaving a question never triggers a stray evaluation. */
  private autoScoreOnStop = false;

  readonly transcriptEdited = signal(false);
  /** Answers banked during the session, graded together at the end. */
  readonly answers = signal<TimedAnswer[]>([]);
  readonly followUps = signal<FollowUpAnswer[]>([]);
  readonly followUp = signal<{ turn_index: number; question: string } | null>(null);
  readonly followTranscript = signal('');
  readonly followRecording = signal(false);
  /** Shared progression engine: the Interview module's level. */
  readonly flowLevel = signal<ModuleProgress | null>(null);
  /** Level this session is spoken at (fixed when the session starts). */
  readonly sessionLevel = signal<ScaffoldLevel>(1);
  readonly scaffold = computed(() => buildScaffold(this.turn().answer, this.turn().expected_points, this.sessionLevel()));
  readonly teleprompterTitle = computed(() => ({
    1: '📺 Teleprompter — read this aloud',
    2: '✂️ Partial draft — complete each sentence',
    3: '⚓ Anchors — build the answer around them',
    4: '🎯 No draft'
  })[this.sessionLevel()]);
  private readonly progression = inject(ProgressionService);
  private timing = { startedAt: 0, lastHeardAt: 0, pauses: 0, longest: 0 };
  private answerTiming = new Map<number, Omit<TimedAnswer, 'turn_index' | 'transcript'>>();
  private askedFollowUps = new Set<string>();
  private followRecognition: SpeechRecognitionLike | null = null;
  private followTiming = { startedAt: 0, lastHeardAt: 0, pauses: 0, longest: 0 };
  readonly sessionReport = signal<SessionScore | null>(null);
  /** 10-interview report counter shown on the setup screen. */
  readonly progress = signal<ProgressCounter | null>(null);
  private readonly progressStore = inject(ProgressStore);
  readonly scoring = signal(false);

  metrics(ev: Evaluation) {
    const base = [
      { label: 'Fluency', value: ev.fluency },
      { label: 'Grammar', value: ev.grammar },
      { label: 'Vocabulary', value: ev.vocabulary }
    ];
    // Content only appears when the turn carried a rubric; otherwise a 0 would
    // read as "you covered nothing" rather than "nothing was graded".
    return this.hasContentGrade(ev) ? [...base, { label: 'Content', value: ev.content }] : base;
  }

  /** True when the answer was graded on substance, not just on language. */
  hasContentGrade(ev: Evaluation): boolean {
    return (ev.covered?.length ?? 0) + (ev.missed?.length ?? 0) > 0;
  }

  weakTopicLabels(): string {
    return this.weakTopics()
      .map((t) => t.label)
      .join(', ');
  }

  topicLabel(id: string | undefined): string {
    if (!id) return '';
    return this.topics().find((t) => t.id === id)?.label ?? id;
  }

  toggleTopic(id: string): void {
    this.selectedTopics.update((list) =>
      list.includes(id) ? list.filter((t) => t !== id) : [...list, id]
    );
    this.filtersChanged.set(true);
  }

  clearTopics(): void {
    this.selectedTopics.set([]);
    this.filtersChanged.set(true);
  }

  setFocus(value: InterviewFocus): void {
    this.focus.set(value);
    this.filtersChanged.set(true);
  }

  setLevel(value: string): void {
    this.level.set(value);
    this.filtersChanged.set(true);
  }

  answerMetrics(answer: SessionAnswerScore) {
    const base = [
      { label: 'Fluency', value: answer.fluency },
      { label: 'Grammar', value: answer.grammar },
      { label: 'Vocabulary', value: answer.vocabulary }
    ];
    // Content only when the turn carried a rubric; a 0 would read as "you
    // covered nothing" instead of "nothing was graded".
    return answer.content > 0 ? [...base, { label: 'Content', value: answer.content }] : base;
  }

  reportMetrics(report: SessionScore) {
    const base = [
      { label: 'Fluency', value: report.fluency },
      { label: 'Grammar', value: report.grammar },
      { label: 'Vocabulary', value: report.vocabulary },
      // Flow: pauses, pace and fillers, measured while speaking.
      ...(report.answers.some((a) => a.long_pauses > 0 || a.flow !== a.fluency) ? [{ label: 'Flow', value: report.flow }] : [])
    ];
    return report.content > 0 ? [...base, { label: 'Content', value: report.content }] : base;
  }

  sessionAverage(): number {
    const s = this.sessionScores();
    return s.length ? Math.round(s.reduce((a, b) => a + b, 0) / s.length) : 0;
  }

  private loadBreakdown(): void {
    this.practice
      .getTopicBreakdown()
      .pipe(catchError(() => of([] as TopicScore[])))
      .subscribe((rows) => this.breakdown.set(rows));
  }

  ngOnInit(): void {
    this.progression.module('interview').subscribe({ next: (p) => this.flowLevel.set(p), error: () => void 0 });
    this.practice.getProgress().subscribe({ next: (o) => this.progress.set(o.counter), error: () => void 0 });
    const SR = (window as any).SpeechRecognition ?? (window as any).webkitSpeechRecognition;
    this.micSupported.set(!!SR);

    forkJoin({
      resume: this.practice.getResume().pipe(catchError(() => of(null))),
      jobs: this.practice.listJobs().pipe(catchError(() => of([] as Job[]))),
      script: this.practice.latestInterview().pipe(catchError(() => of(null))),
      aiSettings: this.practice.getAISettings().pipe(catchError(() => of(null))),
      topics: this.practice.listTopics().pipe(catchError(() => of([] as Topic[]))),
      breakdown: this.practice.getTopicBreakdown().pipe(catchError(() => of([] as TopicScore[])))
    }).subscribe(({ resume, jobs, script, aiSettings, topics, breakdown }) => {
      this.hasResume.set(!!resume);
      this.jobs.set(jobs);
      this.aiReady.set(!!aiSettings && (aiSettings.has_key || aiSettings.server_default));
      this.interview.set(script);
      this.topics.set(topics);
      this.breakdown.set(breakdown);

      const queryJob = this.route.snapshot.queryParamMap.get('job');
      const active = jobs.find((j) => j.is_active) ?? jobs[0];
      this.selectedJobId.set(queryJob ?? active?.id ?? '');

      // Deep links from My Journey ("drill this topic") preselect the filters.
      const params = this.route.snapshot.queryParamMap;
      const queryTopics = (params.get('topics') ?? '')
        .split(',')
        .filter((id) => topics.some((t) => t.id === id));
      if (queryTopics.length) {
        this.selectedTopics.set(queryTopics);
        this.filtersChanged.set(true);
      }
      const queryFocus = params.get('focus');
      if (queryFocus === 'language' || queryFocus === 'technical' || queryFocus === 'mixed') {
        this.focus.set(queryFocus);
        this.filtersChanged.set(true);
      }
      this.stage.set(resume && jobs.length ? 'ready' : 'setup');
    });
  }

  ngOnDestroy(): void {
    speechSynthesis.cancel();
    this.stopRecognition(false);
  }

  selectJob(id: string): void {
    this.selectedJobId.set(id);
    this.filtersChanged.set(true);
  }

  generate(): void {
    this.stage.set('generating');
    this.error.set(null);
    this.practice
      .generateInterview(
        this.level(),
        this.selectedJobId() || undefined,
        this.selectedTopics(),
        this.focus()
      )
      .subscribe({
        next: (script) => {
          this.interview.set(script);
          this.filtersChanged.set(false);
          this.startPractice();
        },
        error: (err) => {
          this.stage.set('ready');
          const serverMessage: string | undefined = err.error?.error;
          if (err.status === 503) {
            this.error.set('AI is not configured yet. Connect your API key in AI Settings.');
          } else if (serverMessage) {
            this.error.set(serverMessage);
          } else {
            this.error.set('Could not generate the interview. Please try again.');
          }
        }
      });
  }

  startPractice(): void {
    this.current.set(0);
    this.sessionScores.set([]);
    this.answers.set([]);
    this.followUps.set([]);
    this.answerTiming.clear();
    this.askedFollowUps.clear();
    this.sessionLevel.set((this.flowLevel()?.level ?? 1) as ScaffoldLevel);
    this.sessionReport.set(null);
    this.resetAnswerState();
    this.stage.set('practicing');
    this.speak();
  }

  next(): void {
    speechSynthesis.cancel();
    this.stopRecognition(false);
    this.bankAnswer();
    if (this.current() === this.interview()!.turns.length - 1) {
      this.finishSession();
      return;
    }
    this.current.update((i) => i + 1);
    this.resetAnswerState();
    this.speak();
  }

  previous(): void {
    if (this.current() === 0) return;
    speechSynthesis.cancel();
    this.stopRecognition(false);
    this.bankAnswer();
    this.current.update((i) => i - 1);
    this.restoreAnswerState();
    this.speak();
  }

  /** Brings back an answer already recorded for this question, if any. */
  private restoreAnswerState(): void {
    const saved = this.answers().find((a) => a.turn_index === this.current());
    this.transcript.set(saved?.transcript ?? '');
    this.evalError.set(null);
    this.transcriptEdited.set(false);
  }

  /** Ends the interview and grades everything in a single request. */
  private finishSession(): void {
    const script = this.interview();
    const recorded = this.answers();
    this.stage.set('finished');
    this.loadBreakdown();
    if (!script || recorded.length === 0) return;

    this.scoring.set(true);
    this.evalError.set(null);
    this.practice.scoreSession({ interview_id: script.id, answers: recorded, level: this.sessionLevel(),
      follow_ups: this.followUps().filter((f) => f.transcript.trim()) }).subscribe({
      next: (report) => {
        this.scoring.set(false);
        this.sessionReport.set(report);
        if (report.progression) this.flowLevel.set(report.progression);
        if (report.progress) {
          this.progress.set({ ...report.progress, just_completed: false });
          this.progressStore.set(report.progress);
        }
        this.loadBreakdown();
      },
      error: (err) => {
        this.scoring.set(false);
        this.evalError.set(err.error?.error ?? 'Could not score this session. Try again.');
      }
    });
  }

  endSession(): void {
    speechSynthesis.cancel();
    this.stopRecognition(false);
    this.stage.set('ready');
  }

  private resetAnswerState(): void {
    this.followRecognition?.stop();
    this.followRecognition = null;
    this.followRecording.set(false);
    this.followUp.set(null);
    this.followTranscript.set('');
    this.transcript.set('');
    this.evaluation.set(null);
    this.evalError.set(null);
    this.evaluating.set(false);
    this.transcriptEdited.set(false);
  }

  /** The interviewer reads the current question aloud (browser TTS, English voice). */
  speak(): void {
    speechSynthesis.cancel();
    const utterance = new SpeechSynthesisUtterance(this.turn().interviewer);
    utterance.lang = 'en-US';
    utterance.rate = 0.92;
    const voice =
      speechSynthesis.getVoices().find((v) => v.lang.startsWith('en') && /female|samantha|zira|aria|jenny/i.test(v.name)) ??
      speechSynthesis.getVoices().find((v) => v.lang.startsWith('en'));
    if (voice) utterance.voice = voice;
    utterance.onstart = () => this.speaking.set(true);
    utterance.onend = () => this.speaking.set(false);
    utterance.onerror = () => this.speaking.set(false);
    speechSynthesis.speak(utterance);
  }

  toggleRecording(): void {
    this.recording() ? this.stopRecognition() : this.startRecognition();
  }

  /**
   * Picks the alternative that best matches the vocabulary of the expected
   * answer. Speech recognition is trained on everyday language, so technical
   * terms get mangled into common words ("GraphQL" → "black girl"). Because we
   * already know what the candidate was meant to say, the alternative sharing
   * the most words with it is almost always the correct reading.
   */
  private bestAlternative(result: any): string {
    const expected = new Set(
      (this.turn().answer.toLowerCase().match(/[a-z][a-z0-9+#.]{2,}/g) ?? [])
    );
    let best = result[0]?.transcript ?? '';
    let bestScore = -Infinity;
    for (let i = 0; i < result.length; i++) {
      const alt: string = result[i].transcript;
      const words = alt.toLowerCase().match(/[a-z][a-z0-9+#.]{2,}/g) ?? [];
      const overlap = words.reduce((n, w) => n + (expected.has(w) ? 1 : 0), 0);
      // Weight vocabulary overlap heavily, then fall back to the engine's own
      // confidence ranking (earlier alternatives are its preferred reading).
      const score = overlap * 10 - i;
      if (score > bestScore) {
        bestScore = score;
        best = alt;
      }
    }
    return best;
  }

  private startRecognition(): void {
    const SR = (window as any).SpeechRecognition ?? (window as any).webkitSpeechRecognition;
    if (!SR) return;
    speechSynthesis.cancel(); // don't let the interviewer's voice bleed into the mic

    const rec: SpeechRecognitionLike = new SR();
    rec.lang = 'en-US';
    rec.continuous = true;
    rec.interimResults = true;
    // Ask for several readings so bestAlternative() can rescue technical terms.
    rec.maxAlternatives = 3;

    let finalText = '';
    rec.onresult = (e: any) => {
      this.trackPause(this.timing);
      let interim = '';
      for (let i = e.resultIndex; i < e.results.length; i++) {
        if (e.results[i].isFinal) finalText += this.bestAlternative(e.results[i]) + ' ';
        else interim += e.results[i][0].transcript;
      }
      this.transcript.set((finalText + interim).trim());
    };
    rec.onerror = () => {
      this.autoScoreOnStop = false;
      this.recording.set(false);
      this.evalError.set('Microphone error. Check that the browser has permission to use it.');
    };
    // Nothing is graded mid-interview: the answer is just banked and the
    // candidate moves on. The whole session is scored once, at the end.
    rec.onend = () => {
      this.recording.set(false);
      const t = this.timing;
      if (t.lastHeardAt > t.startedAt) {
        this.answerTiming.set(this.current(), { duration_ms: t.lastHeardAt - t.startedAt, long_pauses: t.pauses, longest_pause_ms: t.longest });
      }
      this.bankAnswer();
      this.maybeAskFollowUp();
    };

    this.recognition = rec;
    this.autoScoreOnStop = true;
    this.evaluation.set(null);
    this.evalError.set(null);
    this.transcript.set('');
    this.timing = { startedAt: Date.now(), lastHeardAt: Date.now(), pauses: 0, longest: 0 };
    this.recording.set(true);
    rec.start();
  }

  /** @param autoScore keep the auto-evaluation on stop (false when navigating away). */
  private stopRecognition(autoScore = true): void {
    this.autoScoreOnStop = autoScore;
    this.recognition?.stop();
    this.recognition = null;
    this.recording.set(false);
  }

  onTranscriptEdit(value: string): void {
    this.transcript.set(value);
    this.transcriptEdited.set(true);
    this.bankAnswer();
  }

  /** Stores the current answer against its question, replacing any earlier take. */
  private bankAnswer(): void {
    const text = this.transcript().trim();
    if (!text) return;
    const index = this.current();
    const timing = this.answerTiming.get(index) ?? { duration_ms: 0, long_pauses: 0, longest_pause_ms: 0 };
    this.answers.update((list) => {
      const next = list.filter((a) => a.turn_index !== index);
      next.push({ turn_index: index, transcript: text, ...timing });
      return next;
    });
  }

  /** Counts a freeze when the gap since the last recognised words is long. */
  private trackPause(t: { startedAt: number; lastHeardAt: number; pauses: number; longest: number }): void {
    const now = Date.now();
    const gap = now - t.lastHeardAt;
    if (t.lastHeardAt !== t.startedAt && gap >= LONG_PAUSE_MS) {
      t.pauses++;
      t.longest = Math.max(t.longest, gap);
    }
    t.lastHeardAt = now;
  }

  levelLabel(l: number): string {
    return LEVELS[l - 1]?.label ?? '';
  }

  /** Levels 3-4: after an answer, the interviewer improvises a follow-up. */
  private maybeAskFollowUp(): void {
    if (this.sessionLevel() < 3 || !this.transcript().trim() || this.followUp()) return;
    const index = this.current();
    if (this.followUps().some((f) => f.turn_index === index)) return;
    const pool = FOLLOW_UPS.filter((q) => !this.askedFollowUps.has(q));
    const question = (pool.length ? pool : FOLLOW_UPS)[Math.floor(Math.random() * (pool.length || FOLLOW_UPS.length))];
    this.askedFollowUps.add(question);
    this.followUp.set({ turn_index: index, question });
    this.say(question);
  }

  say(text: string): void {
    speechSynthesis.cancel();
    const u = new SpeechSynthesisUtterance(text);
    u.lang = 'en-US';
    u.rate = 0.92;
    const voice = speechSynthesis.getVoices().find((v) => v.lang.startsWith('en'));
    if (voice) u.voice = voice;
    speechSynthesis.speak(u);
  }

  toggleFollowUpRecording(): void {
    if (this.followRecording()) {
      this.followRecognition?.stop();
      return;
    }
    const SR = (window as any).SpeechRecognition ?? (window as any).webkitSpeechRecognition;
    const fq = this.followUp();
    if (!SR || !fq) return;
    speechSynthesis.cancel();
    const rec: SpeechRecognitionLike = new SR();
    rec.lang = 'en-US';
    rec.continuous = true;
    rec.interimResults = true;
    rec.maxAlternatives = 1;
    let finalText = '';
    rec.onresult = (e: any) => {
      this.trackPause(this.followTiming);
      let interim = '';
      for (let i = e.resultIndex; i < e.results.length; i++) {
        if (e.results[i].isFinal) finalText += e.results[i][0].transcript + ' ';
        else interim += e.results[i][0].transcript;
      }
      this.followTranscript.set((finalText + interim).trim());
    };
    rec.onerror = () => this.followRecording.set(false);
    rec.onend = () => {
      this.followRecording.set(false);
      this.bankFollowUp();
    };
    this.followRecognition = rec;
    this.followTranscript.set('');
    this.followTiming = { startedAt: Date.now(), lastHeardAt: Date.now(), pauses: 0, longest: 0 };
    this.followRecording.set(true);
    rec.start();
  }

  onFollowUpEdit(value: string): void {
    this.followTranscript.set(value);
    this.bankFollowUp();
  }

  private bankFollowUp(): void {
    const fq = this.followUp();
    const text = this.followTranscript().trim();
    if (!fq || !text) return;
    const t = this.followTiming;
    const timed = t.lastHeardAt > t.startedAt;
    this.followUps.update((list) => [
      ...list.filter((f) => f.turn_index !== fq.turn_index),
      { turn_index: fq.turn_index, question: fq.question, transcript: text,
        duration_ms: timed ? t.lastHeardAt - t.startedAt : 0, long_pauses: timed ? t.pauses : 0, longest_pause_ms: timed ? t.longest : 0 }
    ]);
  }

  evaluate(): void {
    const script = this.interview();
    if (!script || !this.transcript().trim()) return;
    this.evaluating.set(true);
    this.evalError.set(null);
    this.transcriptEdited.set(false);
    const scoredTurn = this.current();
    this.practice
      .evaluateAnswer({ interview_id: script.id, turn_index: scoredTurn, transcript: this.transcript().trim() })
      .subscribe({
        next: (ev) => {
          this.evaluating.set(false);
          // Guard against a late response landing on a different question.
          if (this.current() !== scoredTurn) return;
          this.evaluation.set(ev);
          this.sessionScores.update((s) => [...s, ev.score]);
        },
        error: (err) => {
          this.evaluating.set(false);
          this.evalError.set(err.error?.error ?? 'Could not evaluate your answer. Try again.');
        }
      });
  }
}
