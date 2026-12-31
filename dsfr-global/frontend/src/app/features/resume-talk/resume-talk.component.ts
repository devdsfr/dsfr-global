import { SkeletonCardComponent } from '../../shared/ui/skeleton-card.component';
import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';

import { Job } from '../../core/models/practice.model';
import { ResumeTalk, SpeechItem, SpeechStats } from '../../core/models/speaking.model';
import { PracticeService } from '../../core/services/practice.service';
import { SpeakingService } from '../../core/services/speaking.service';
import { SpeakingDrillComponent } from '../../shared/speaking/speaking-drill.component';
import { SpeakingStatsComponent } from '../../shared/speaking/speaking-stats.component';
import { LevelPanelComponent } from '../../shared/progression/level-panel.component';
import { ModuleProgress } from '../../core/models/progression.model';
import { ProgressionService } from '../../core/services/progression.service';

type Section = 'pitches' | 'experiences' | 'stars' | 'questions';
type NewKind = 'experience' | 'star' | 'question';

/**
 * Resume Talk: say your résumé out loud — the 60-90s pitch (base and per
 * job), each experience, STAR stories and the classic questions — with the
 * same support levels and metrics as Daily Practice.
 */
@Component({
  selector: 'app-resume-talk',
  standalone: true,
  imports: [SkeletonCardComponent, FormsModule, RouterLink, SpeakingDrillComponent, SpeakingStatsComponent, LevelPanelComponent],
  template: `
    <div class="p-4 sm:p-8 max-w-6xl mx-auto">
      <header class="mb-6 flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 class="text-2xl font-bold">Resume Talk</h1>
          <p class="text-gray-400 mt-1 text-sm max-w-2xl">
            Your resume, spoken. Train the 60–90 second pitch, walk through each experience, tell STAR stories and
            answer the classic questions until you can say them without reading.
          </p>
        </div>
        @if (data(); as d) {
          @if (missing() && !isEmpty()) {
            <button type="button" class="btn-primary" (click)="generate()" [disabled]="generating() || !d.has_resume">
              @if (generating()) { <span>Writing your scripts…</span> } @else { <span>✨ Generate from my resume</span> }
            </button>
          }
        }
      </header>

      @if (data(); as d) {
        @if (!d.has_resume) {
          <p class="card text-sm text-amber-300 mb-6">Add your resume first so the scripts use your real experience. <a routerLink="/resume" class="underline">My Resume</a></p>
        } @else if (isEmpty()) {
          <!-- Nothing generated yet: one clear next step instead of empty tabs. -->
          <section class="card mb-6 border-brand/40 bg-brand/5 text-center py-8">
            <p class="text-3xl mb-2" aria-hidden="true">🎙️</p>
            <h2 class="text-lg font-semibold">Start with your pitch</h2>
            <p class="text-sm text-gray-300 mt-1 max-w-xl mx-auto">
              One click writes your 60–90 second pitch, a walkthrough of each experience, 3 STAR stories and the 4 classic questions — from your resume, without inventing anything. Then you train them out loud, with less draft each time.
            </p>
            <button type="button" class="btn-primary mt-5" (click)="generate()" [disabled]="generating()">
              @if (generating()) { <span>Writing your scripts…</span> } @else { <span>✨ Generate from my resume</span> }
            </button>
            <p class="text-xs text-gray-400 mt-3">Takes about half a minute. Needs a working key in AI Settings.</p>
          </section>
        }
      }
      @if (error()) {
        <p class="text-sm text-red-300 mb-4" role="alert">{{ error() }} @if (aiError()) { <a routerLink="/ai-settings" class="underline">AI Settings</a> }</p>
      }

      <div class="grid lg:grid-cols-[1fr_320px] gap-6">
        <div class="space-y-6 min-w-0">
          <app-level-panel [progress]="level()" title="Resume Talk · Pitch" (progressChange)="level.set($event)" />

          <div class="flex flex-wrap gap-2" role="tablist" aria-label="Resume Talk sections">
            @for (s of sections; track s.id) {
              <button type="button" role="tab" [attr.aria-selected]="section() === s.id"
                      class="px-3 py-1.5 rounded-lg text-sm border transition-colors"
                      [class]="section() === s.id ? 'border-brand bg-brand/10 text-brand' : 'border-surface-border text-gray-300 hover:border-brand'"
                      (click)="openSection(s.id)">
                <span aria-hidden="true">{{ s.icon }} </span><span>{{ s.label }}</span>&ngsp;<span class="text-xs text-gray-400">{{ list(s.id).length }}</span>
              </button>
            }
          </div>

          @if (loading()) {
            <app-skeleton-card [lines]="6" />
          } @else {
            <section class="card">
              <!-- Items of this section -->
              <div class="flex flex-wrap gap-2 mb-4">
                @for (it of list(section()); track it.id) {
                  <button type="button" class="text-sm px-3 py-1.5 rounded-lg border transition-colors text-left"
                          [class]="selected()?.id === it.id ? 'border-brand bg-brand/10 text-brand' : 'border-surface-border text-gray-300 hover:border-brand'"
                          (click)="select(it)">
                    <span data-i18n-skip>{{ it.title }}</span>
                    <span class="text-amber-300 text-xs ml-1" aria-hidden="true">{{ '★'.repeat(Math.min(it.level, 4)) }}</span>
                  </button>
                }
                @if (section() !== 'pitches') {
                  <button type="button" class="text-sm px-3 py-1.5 rounded-lg border border-dashed border-surface-border text-gray-400 hover:border-brand"
                          (click)="startAdd()">+ Add</button>
                }
              </div>

              @if (section() === 'pitches') {
                <div class="flex flex-wrap items-end gap-2 mb-4">
                  <label class="flex-1 min-w-[200px]">
                    <span class="label">Pitch variation for a target job</span>
                    <select class="input" [(ngModel)]="jobId">
                      <option value="">Choose a target job…</option>
                      @for (j of jobs(); track j.id) { <option [value]="j.id">{{ j.title }}{{ j.company ? ' — ' + j.company : '' }}</option> }
                    </select>
                  </label>
                  <button type="button" class="btn-secondary" (click)="pitchForJob()" [disabled]="!jobId || working()">
                    @if (working()) { <span>Writing…</span> } @else { <span>Create / update pitch</span> }
                  </button>
                </div>
                @if (!jobs().length) { <p class="text-xs text-gray-400 mb-4">Add jobs in <a routerLink="/job" class="underline">Target Job</a> to get a pitch tailored to each one.</p> }
              }

              @if (adding()) {
                <form class="rounded-xl border border-surface-border p-4 mb-4 space-y-3" (ngSubmit)="add()">
                  <p class="font-medium text-sm">{{ addTitle() }}</p>
                  <label class="block"><span class="label">Title</span>
                    <input class="input" name="t" [(ngModel)]="newTitle" maxlength="200" required
                           [placeholder]="newKind() === 'question' ? 'e.g. Why do you want to work abroad?' : 'e.g. Migrating Sefaz to microservices'" />
                  </label>
                  <label class="block"><span class="label">What happened, in Portuguese (situation, task, what you did, result)</span>
                    <textarea class="input min-h-[100px]" name="n" [(ngModel)]="newNotes" maxlength="4000"></textarea>
                  </label>
                  <div class="flex gap-2">
                    <button type="submit" class="btn-primary" [disabled]="!newTitle.trim() || working()">
                      @if (working()) { <span>Writing the English version…</span> } @else { <span>Save and write in English</span> }
                    </button>
                    <button type="button" class="btn-secondary" (click)="adding.set(false)">Cancel</button>
                  </div>
                </form>
              }

              @if (selected(); as it) {
                <app-speaking-drill [item]="it" [progress]="level()" (itemChange)="replace($event)" (practiced)="level.set($event.progress); loadStats()" />

                <details class="mt-6 border-t border-surface-border pt-4" [open]="!it.script">
                  <summary class="text-sm text-gray-300 cursor-pointer">✏️ Edit script</summary>
                  <div class="space-y-3 mt-3">
                    <label class="block"><span class="label">Title</span><input class="input" [(ngModel)]="edit.title" maxlength="200" /></label>
                    <label class="block"><span class="label">Notes in Portuguese</span>
                      <textarea class="input min-h-[80px]" [(ngModel)]="edit.notes_pt" maxlength="4000"></textarea></label>
                    <label class="block"><span class="label">English script</span>
                      <textarea class="input min-h-[140px]" [(ngModel)]="edit.script" maxlength="6000"></textarea></label>
                    <label class="block"><span class="label">Key points (one per line)</span>
                      <textarea class="input min-h-[80px]" [(ngModel)]="edit.points"></textarea></label>
                    <div class="flex flex-wrap gap-2">
                      <button type="button" class="btn-primary" (click)="save(it)" [disabled]="working()">Save</button>
                      <button type="button" class="btn-secondary" (click)="rewrite(it)" [disabled]="working() || !edit.notes_pt.trim()">✨ Rewrite from my notes</button>
                      @if (confirmDelete()) {
                        <button type="button" class="btn-secondary !text-red-300" (click)="remove(it)">Confirm delete</button>
                        <button type="button" class="btn-secondary" (click)="confirmDelete.set(false)">Cancel</button>
                      } @else {
                        <button type="button" class="btn-secondary" (click)="confirmDelete.set(true)">🗑 Delete</button>
                      }
                    </div>
                  </div>
                </details>
              } @else if (!adding()) {
                <p class="text-sm text-gray-400">Nothing here yet. Generate from your resume or add one.</p>
              }
            </section>
          }
        </div>
        <aside><app-speaking-stats [stats]="stats()" /></aside>
      </div>
    </div>
  `
})
export class ResumeTalkComponent implements OnInit {
  private readonly speaking = inject(SpeakingService);
  private readonly progression = inject(ProgressionService);
  readonly level = signal<ModuleProgress | null>(null);
  private readonly practice = inject(PracticeService);
  protected readonly Math = Math;

  readonly sections: { id: Section; label: string; icon: string }[] = [
    { id: 'pitches', label: 'Pitch', icon: '🎙' },
    { id: 'experiences', label: 'Experiences', icon: '💼' },
    { id: 'stars', label: 'STAR stories', icon: '⭐' },
    { id: 'questions', label: 'Classic questions', icon: '❓' }
  ];

  readonly data = signal<ResumeTalk | null>(null);
  readonly jobs = signal<Job[]>([]);
  readonly stats = signal<SpeechStats | null>(null);
  readonly section = signal<Section>('pitches');
  readonly selected = signal<SpeechItem | null>(null);
  readonly loading = signal(true);
  readonly generating = signal(false);
  readonly working = signal(false);
  readonly adding = signal(false);
  readonly confirmDelete = signal(false);
  readonly error = signal('');
  readonly aiError = signal(false);
  readonly newKind = computed<NewKind>(() => ({ experiences: 'experience', stars: 'star', questions: 'question' } as const)[this.section() as Exclude<Section, 'pitches'>] ?? 'star');
  readonly addTitle = computed(() => ({ experience: 'New experience', star: 'New STAR story', question: 'New question' })[this.newKind()]);
  /** Nothing at all yet (no pitch, experience, story or question). */
  readonly isEmpty = computed(() => {
    const d = this.data();
    return !!d && !d.pitches.length && !d.experiences.length && !d.stars.length && !d.questions.length;
  });

  /** Something the generator would still create. */
  readonly missing = computed(() => {
    const d = this.data();
    return !!d && (!d.pitches.some((p) => !p.job_id) || !d.experiences.length || d.stars.length < 3 || d.questions.length < 4);
  });

  jobId = '';
  newTitle = '';
  newNotes = '';
  edit = { title: '', notes_pt: '', script: '', points: '' };

  ngOnInit(): void {
    this.load();
    this.loadStats();
    this.progression.module('resume').subscribe({ next: (p) => this.level.set(p), error: () => {} });
    this.practice.listJobs().subscribe({ next: (j) => this.jobs.set(j), error: () => {} });
  }

  list(s: Section): SpeechItem[] {
    return this.data()?.[s] ?? [];
  }

  openSection(s: Section): void {
    this.section.set(s);
    this.adding.set(false);
    this.select(this.list(s)[0] ?? null);
  }

  select(it: SpeechItem | null): void {
    this.selected.set(it);
    this.confirmDelete.set(false);
    if (it) this.edit = { title: it.title, notes_pt: it.notes_pt, script: it.script, points: it.points.join('\n') };
  }

  generate(): void {
    this.generating.set(true);
    this.clearError();
    this.speaking.generateResumeTalk().subscribe({
      next: (d) => { this.generating.set(false); this.setData(d); },
      error: (e) => { this.generating.set(false); this.fail(e, 'Could not generate your scripts.', true); }
    });
  }

  pitchForJob(): void {
    if (!this.jobId) return;
    this.working.set(true);
    this.clearError();
    this.speaking.pitchForJob(this.jobId).subscribe({
      next: (p) => { this.working.set(false); this.reload(p.id); },
      error: (e) => { this.working.set(false); this.fail(e, 'Could not write the pitch for this job.', true); }
    });
  }

  startAdd(): void {
    this.newTitle = '';
    this.newNotes = '';
    this.adding.set(true);
  }

  add(): void {
    const kind = this.newKind();
    this.working.set(true);
    this.clearError();
    this.speaking.createResumeItem({ kind, title: this.newTitle.trim(), notes_pt: this.newNotes.trim() }).subscribe({
      next: (it) => {
        this.adding.set(false);
        if (!it.notes_pt) { this.working.set(false); this.reload(it.id); return; }
        this.speaking.rewrite(it.id).subscribe({
          next: (r) => { this.working.set(false); this.reload(r.id); },
          error: (e) => { this.working.set(false); this.reload(it.id); this.fail(e, 'Saved, but the AI could not write the English version.', true); }
        });
      },
      error: (e) => { this.working.set(false); this.fail(e, 'Could not add it.'); }
    });
  }

  save(it: SpeechItem): void {
    this.working.set(true);
    this.clearError();
    const points = this.edit.points.split('\n').map((p) => p.trim()).filter(Boolean);
    this.speaking.updateItem(it.id, { title: this.edit.title, notes_pt: this.edit.notes_pt, script: this.edit.script, points }).subscribe({
      next: (u) => { this.working.set(false); this.replace(u); this.select(u); },
      error: (e) => { this.working.set(false); this.fail(e, 'Could not save.'); }
    });
  }

  rewrite(it: SpeechItem): void {
    this.working.set(true);
    this.clearError();
    // Save the notes first so the AI rewrites what is on screen.
    this.speaking.updateItem(it.id, { title: this.edit.title, notes_pt: this.edit.notes_pt }).subscribe({
      next: () => this.speaking.rewrite(it.id).subscribe({
        next: (r) => { this.working.set(false); this.replace(r); this.select(r); },
        error: (e) => { this.working.set(false); this.fail(e, 'The AI could not rewrite it.', true); }
      }),
      error: (e) => { this.working.set(false); this.fail(e, 'Could not save.'); }
    });
  }

  remove(it: SpeechItem): void {
    this.speaking.deleteItem(it.id).subscribe({
      next: () => this.reload(),
      error: (e) => this.fail(e, 'Could not delete.')
    });
  }

  replace(it: SpeechItem): void {
    const d = this.data();
    if (!d) return;
    const swap = (l: SpeechItem[]) => l.map((x) => (x.id === it.id ? it : x));
    this.data.set({ ...d, pitches: swap(d.pitches), experiences: swap(d.experiences), stars: swap(d.stars), questions: swap(d.questions) });
    if (this.selected()?.id === it.id) this.selected.set(it);
  }

  loadStats(): void {
    this.speaking.stats('resume').subscribe({ next: (s) => this.stats.set(s), error: () => {} });
  }

  private load(): void {
    this.speaking.resumeTalk().subscribe({
      next: (d) => { this.loading.set(false); this.setData(d); },
      error: (e) => { this.loading.set(false); this.fail(e, 'Could not load Resume Talk.'); }
    });
  }

  private reload(selectId?: string): void {
    this.speaking.resumeTalk().subscribe({ next: (d) => this.setData(d, selectId), error: () => {} });
  }

  private setData(d: ResumeTalk, selectId?: string): void {
    this.data.set(d);
    const id = selectId ?? this.selected()?.id;
    for (const s of this.sections) {
      const found = d[s.id].find((x) => x.id === id);
      if (found) { this.section.set(s.id); this.select(found); return; }
    }
    this.select(this.list(this.section())[0] ?? null);
  }

  private clearError(): void {
    this.error.set('');
    this.aiError.set(false);
  }

  private fail(e: any, fallback: string, ai = false): void {
    this.error.set(e?.error?.error ?? fallback);
    this.aiError.set(ai);
  }
}
