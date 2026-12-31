import { I18nService } from '../../core/i18n/i18n.service';
import { Component, OnInit, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';

import { JobSearchFilters, JobSearchResult, JobSourceSettings, SourceJob } from '../../core/models/practice.model';
import { PracticeService } from '../../core/services/practice.service';

const FILTERS_KEY = 'dsfr.sourceJob.filters';

@Component({
  selector: 'app-source-job',
  standalone: true,
  imports: [FormsModule, RouterLink],
  template: `
    <div class="p-4 sm:p-8 max-w-5xl mx-auto">
      <header class="mb-6 flex flex-col sm:flex-row sm:items-start sm:justify-between gap-4">
        <div>
          <h1 class="text-2xl font-bold">Source Job</h1>
          <p class="text-gray-400 mt-1">
            Openings that match your profile, from job boards across the web. Add the ones you like to your target jobs and start practicing for them.
          </p>
        </div>
        <button type="button" class="shrink-0 text-sm text-gray-400 hover:text-gray-200" (click)="showSettings.set(!showSettings())"
                [attr.aria-expanded]="showSettings()">⚙️ <span>Source settings</span></button>
      </header>

      <!-- Source settings -->
      @if (showSettings()) {
        <section class="card mb-6">
          <h2 class="font-semibold mb-1">Where the openings come from</h2>
          <p class="text-sm text-gray-400 mb-4">
            With a JSearch key, results come from Google for Jobs — LinkedIn, Indeed, Glassdoor and company career pages, including hybrid roles. Without it, the free source (Himalayas) is used: remote roles only.
          </p>
          @if (settings()?.has_key) {
            <p class="text-sm mb-3">
              <span class="text-emerald-400">✓</span> <span>Using Google for Jobs (JSearch)</span>
              <span class="text-gray-400"> · {{ settings()!.masked_key }}</span>
              <button type="button" class="ml-3 text-red-400 hover:text-red-300 text-sm" (click)="removeKey()">Remove key</button>
            </p>
          }
          <label class="label" for="jsearchKey">JSearch API key</label>
          <div class="flex flex-col sm:flex-row gap-2">
            <input id="jsearchKey" type="password" class="input font-mono flex-1" [(ngModel)]="keyDraft" name="key"
                   placeholder="Your RapidAPI key" autocomplete="off" />
            <button type="button" class="btn-primary shrink-0" (click)="saveKey()" [disabled]="keyDraft.trim().length < 10">Save key</button>
          </div>
          <p class="text-xs text-gray-400 mt-2">
            <span>Get a free key (200 searches/month) at</span>
            <a href="https://rapidapi.com/letscrape-6bRBa3QguO5/api/jsearch" target="_blank" rel="noopener" class="text-brand hover:text-brand-hover">rapidapi.com → JSearch</a>.
            <span>Openings are never scraped from LinkedIn — they come from public job APIs.</span>
          </p>
          @if (keyMessage()) { <p class="text-sm mt-2" [class]="keyError() ? 'text-red-400' : 'text-emerald-400'">{{ keyMessage() }}</p> }
        </section>
      }

      <!-- Filters -->
      <form class="card mb-6 space-y-4" (ngSubmit)="search(1)">
        <div class="grid grid-cols-1 md:grid-cols-[1fr_12rem_11rem] gap-3">
          <div>
            <label class="label" for="q">Search terms</label>
            <input id="q" class="input" [(ngModel)]="filters.q" name="q" [placeholder]="settings()?.default_keywords || 'Java or Go backend engineer'" />
          </div>
          <div>
            <label class="label" for="country">Country</label>
            <select id="country" class="input" [(ngModel)]="filters.country" name="country">
              @for (c of countries; track c.code) {
                <option [value]="c.code">{{ c.label }}</option>
              }
            </select>
          </div>
          <div>
            <label class="label" for="posted">Posted</label>
            <select id="posted" class="input" [(ngModel)]="filters.date_posted" name="posted">
              <option value="today">Last 24 hours</option>
              <option value="3days">Last 3 days</option>
              <option value="week">Last week</option>
              <option value="month">Last month</option>
              <option value="all">Any time</option>
            </select>
          </div>
        </div>
        <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          @if (remoteOnlySource()) {
            <!-- The free source only has remote roles: show the filter as it really is. -->
            <label class="inline-flex items-center gap-3 select-none opacity-80" title="The free source only lists remote roles">
              <input type="checkbox" class="h-4 w-4 accent-brand" checked disabled name="remote" />
              <span class="text-sm">
                <span class="text-gray-200">Only 100% remote</span>
                <span class="block text-xs text-gray-400">Always on with the free source. Connect a JSearch key to include hybrid and on-site roles.</span>
              </span>
            </label>
          } @else {
            <label class="inline-flex items-center gap-3 cursor-pointer select-none">
              <input type="checkbox" class="h-4 w-4 accent-brand" [(ngModel)]="filters.remote_only" name="remote" />
              <span class="text-sm">
                <span class="text-gray-200">Only 100% remote</span>
                <span class="block text-xs text-gray-400">Off: hybrid and on-site openings show up too.</span>
              </span>
            </label>
          }
          <button type="submit" class="btn-primary" [disabled]="loading()">{{ loading() ? 'Searching…' : '🔎 Search' }}</button>
        </div>

        @if (settings(); as s) {
          @if (s.resume_skills.length) {
            <div class="pt-3 border-t border-surface-border">
              <p class="text-xs text-gray-400 mb-2">Your skills from the resume</p>
              <div class="flex flex-wrap gap-1.5">
                @for (skill of s.resume_skills; track skill) {
                  <span class="text-xs px-2 py-0.5 rounded-full bg-brand/15 text-brand-hover" data-i18n-skip>{{ skill }}</span>
                }
              </div>
            </div>
          } @else {
            <p class="text-xs text-amber-300/90 pt-3 border-t border-surface-border">
              Add your resume so openings can be ranked by how well they fit you.
            </p>
          }
        }
      </form>

      @if (error()) {
        <p class="text-red-400 text-sm mb-4" role="alert">{{ error() }}</p>
      }

      @if (result(); as r) {
        <div class="flex flex-wrap items-center justify-between gap-2 mb-3 text-sm">
          <p class="text-gray-400">
            {{ r.source === 'jsearch' ? 'Using Google for Jobs (JSearch)' : 'Using the free source (Himalayas)' }}
          </p>
          @if (jobs().length) {
            <p class="text-gray-400"><span>{{ jobs().length }}</span>&ngsp;<span>{{ jobs().length === 1 ? 'opening' : 'openings' }}</span></p>
          }
        </div>
        @if (widenedFrom(); as before) {
          <div class="card !py-3 mb-4 border-amber-400/30 bg-amber-500/5 text-sm flex flex-wrap items-center justify-between gap-2" role="status">
            <p class="text-amber-200">
              <span>No openings matched your filters, so the search was widened:</span>&ngsp;<strong>{{ widenedText() }}</strong>
            </p>
            <button type="button" class="text-xs underline text-gray-300 hover:text-white" (click)="restoreFilters(before)">Back to my filters</button>
          </div>
        }
        @if (r.note === 'free_source_remote_only' && !remoteOnlySource()) {
          <p class="text-xs text-amber-300/90 mb-4">
            The free source only lists 100% remote openings. Connect a JSearch key in the source settings to include hybrid roles from LinkedIn, Indeed and others.
          </p>
        }

        @if (!jobs().length && !loading()) {
          <div class="card text-center py-12">
            <p class="text-4xl mb-3" aria-hidden="true">🔎</p>
            <p class="text-sm text-gray-400">No openings found. Try fewer words, another country or a longer period.</p>
          </div>
        }

        <ul class="space-y-3">
          @for (job of jobs(); track job.id) {
            <li class="card !p-4">
              <div class="flex items-start gap-4">
                <!-- Fit -->
                <div class="shrink-0 w-14 text-center">
                  @if (job.match >= 0) {
                    <div class="h-14 w-14 rounded-xl flex items-center justify-center font-bold text-lg" [class]="matchClass(job.match)">
                      {{ job.match }}%
                    </div>
                  } @else {
                    <div class="h-14 w-14 rounded-xl flex items-center justify-center text-gray-400 bg-surface-border/60 text-lg" title="Fit unknown">?</div>
                  }
                </div>

                <div class="min-w-0 flex-1">
                  <div class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-2">
                    <div class="min-w-0">
                      <p class="font-semibold leading-snug" data-i18n-skip>{{ job.title }}</p>
                      <p class="text-sm text-gray-300 mt-0.5">
                        <span data-i18n-skip>{{ job.company }}</span>
                        @if (job.location) { <span class="text-gray-400" data-i18n-skip> · {{ job.location }}</span> }
                      </p>
                      <p class="text-xs text-gray-400 mt-1 flex flex-wrap items-center gap-x-2 gap-y-1">
                        @if (job.work_mode !== 'unknown') {
                          <span class="px-1.5 py-0.5 rounded" [class]="modeClass(job.work_mode)">{{ modeLabel(job.work_mode) }}</span>
                        }
                        @if (job.publisher) { <span>via {{ job.publisher }}</span> }
                        @if (job.posted_at && !job.posted_at.startsWith('0001')) { <span>· {{ formatDate(job.posted_at) }}</span> }
                        @if (job.salary) { <span data-i18n-skip>· {{ job.salary }}</span> }
                      </p>
                    </div>
                    <div class="flex gap-2 shrink-0">
                      @if (job.imported_job_id) {
                        <span class="text-sm px-3 py-1.5 rounded-lg bg-emerald-500/15 text-emerald-300">Added ✓</span>
                        <a [routerLink]="['/interviews']" [queryParams]="{ job: job.imported_job_id }"
                           class="text-sm px-3 py-1.5 rounded-lg border border-surface-border hover:border-brand text-gray-200">🎤 <span>Practice</span></a>
                      } @else {
                        <button type="button" class="btn-primary text-sm !py-1.5" (click)="add(job)" [disabled]="adding().has(job.id)">
                          {{ adding().has(job.id) ? 'Adding…' : '+ Add' }}
                        </button>
                      }
                      @if (job.apply_url) {
                        <a [href]="job.apply_url" target="_blank" rel="noopener"
                           class="text-sm px-3 py-1.5 rounded-lg border border-surface-border hover:border-brand text-gray-200">Apply ↗</a>
                      }
                    </div>
                  </div>

                  @if (job.matched_skills.length || job.missing_skills.length) {
                    <div class="mt-3 flex flex-wrap gap-1.5 text-xs">
                      @for (s of job.matched_skills; track s) {
                        <span class="px-2 py-0.5 rounded-full bg-emerald-500/15 text-emerald-300" data-i18n-skip>✓ {{ s }}</span>
                      }
                      @for (s of job.missing_skills; track s) {
                        <span class="px-2 py-0.5 rounded-full bg-surface-border text-gray-300" data-i18n-skip>{{ s }}</span>
                      }
                    </div>
                  } @else {
                    <p class="mt-2 text-xs text-gray-400">Stack not detected</p>
                  }

                  <button type="button" class="mt-3 text-xs text-brand hover:text-brand-hover" (click)="toggle(job.id)"
                          [attr.aria-expanded]="open().has(job.id)">
                    {{ open().has(job.id) ? 'Hide details' : 'Details' }}
                  </button>
                  @if (open().has(job.id)) {
                    <p class="mt-2 text-sm text-gray-300 whitespace-pre-line max-h-96 overflow-y-auto" data-i18n-skip>{{ job.description }}</p>
                  }
                  @if (addError().get(job.id); as msg) { <p class="text-xs text-red-400 mt-2">{{ msg }}</p> }
                </div>
              </div>
            </li>
          }
        </ul>

        @if (r.has_more) {
          <div class="text-center mt-6">
            <button type="button" class="px-5 py-2 rounded-lg border border-surface-border hover:border-brand text-sm text-gray-200"
                    (click)="search(r.page + 1)" [disabled]="loading()">{{ loading() ? 'Searching…' : 'Load more' }}</button>
          </div>
        }
        @if (r.source === 'himalayas') {
          <p class="text-xs text-gray-400 text-center mt-6">
            Remote jobs via <a href="https://himalayas.app" target="_blank" rel="noopener" class="text-brand hover:text-brand-hover">Himalayas</a>
          </p>
        }
      } @else if (loading()) {
        <div class="space-y-3">
          <div class="card h-28 animate-pulse"></div><div class="card h-28 animate-pulse"></div><div class="card h-28 animate-pulse"></div>
        </div>
      }
    </div>
  `
})
export class SourceJobComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly practice = inject(PracticeService);

  readonly countries = [
    { code: 'US', label: 'United States' },
    { code: 'CA', label: 'Canada' },
    { code: 'GB', label: 'United Kingdom' },
    { code: 'IE', label: 'Ireland' },
    { code: 'DE', label: 'Germany' },
    { code: 'NL', label: 'Netherlands' },
    { code: 'PT', label: 'Portugal' },
    { code: 'ES', label: 'Spain' },
    { code: 'PL', label: 'Poland' },
    { code: 'AU', label: 'Australia' },
    { code: '', label: 'Any country' }
  ];

  filters: JobSearchFilters = this.savedFilters();
  keyDraft = '';

  readonly settings = signal<JobSourceSettings | null>(null);
  readonly result = signal<JobSearchResult | null>(null);
  readonly jobs = signal<SourceJob[]>([]);
  readonly loading = signal(false);
  readonly error = signal<string | null>(null);
  readonly showSettings = signal(false);
  readonly keyMessage = signal<string | null>(null);
  readonly keyError = signal(false);
  readonly adding = signal<Set<string>>(new Set());
  readonly addError = signal<Map<string, string>>(new Map());
  readonly open = signal<Set<string>>(new Set());

  ngOnInit(): void {
    this.practice.getJobSourceSettings().subscribe({
      next: (s) => {
        this.settings.set(s);
        this.search(1);
      },
      error: () => this.search(1)
    });
  }

  /** No JSearch key: the free source only has fully remote roles. */
  remoteOnlySource(): boolean {
    return !this.settings()?.has_key;
  }

  /** The filters the user had before an empty search was widened. */
  readonly widenedFrom = signal<JobSearchFilters | null>(null);

  widenedText(): string {
    const a = this.result()?.applied;
    if (!a) return '';
    const parts: string[] = [];
    if (a.widened.includes('keywords')) parts.push(a.keywords ? `“${a.keywords}”` : this.i18n.t('all recent roles'));
    if (a.widened.includes('country')) parts.push(this.i18n.t('any country'));
    if (a.widened.includes('date')) parts.push(this.i18n.t('last month'));
    return parts.join(' · ');
  }

  restoreFilters(before: JobSearchFilters): void {
    this.widenedFrom.set(null);
    this.filters = { ...before };
    this.search(1, true);
  }

  search(page: number, exact = false): void {
    this.loading.set(true);
    this.error.set(null);
    if (page === 1 && !exact) this.widenedFrom.set(null);
    if (this.remoteOnlySource()) this.filters.remote_only = true;
    const f = { ...this.filters, page, exact };
    this.saveFilters();
    this.practice.searchJobs(f).subscribe({
      next: (r) => {
        this.loading.set(false);
        if (r.applied && page === 1) {
          // Show the filters that actually produced these results, so what
          // is on screen matches what was searched (and "Load more" agrees).
          this.widenedFrom.set({ ...this.filters });
          this.filters = { ...this.filters, q: r.applied.keywords, country: r.applied.country, date_posted: r.applied.date_posted };
          this.saveFilters();
        }
        this.result.set(r);
        this.jobs.set(page === 1 ? r.jobs : [...this.jobs(), ...r.jobs.filter((j) => !this.jobs().some((x) => x.id === j.id))]);
      },
      error: (err) => {
        this.loading.set(false);
        this.error.set(err.error?.error ?? 'Could not search. Please try again.');
      }
    });
  }

  add(job: SourceJob): void {
    this.adding.update((s) => new Set(s).add(job.id));
    this.addError.update((m) => {
      const next = new Map(m);
      next.delete(job.id);
      return next;
    });
    this.practice.importSourceJob(job).subscribe({
      next: (created) => {
        this.adding.update((s) => {
          const next = new Set(s);
          next.delete(job.id);
          return next;
        });
        this.jobs.update((list) =>
          list.map((j) => (j.apply_url && j.apply_url === job.apply_url) || j.id === job.id ? { ...j, imported_job_id: created.id } : j)
        );
      },
      error: (err) => {
        this.adding.update((s) => {
          const next = new Set(s);
          next.delete(job.id);
          return next;
        });
        this.addError.update((m) => new Map(m).set(job.id, err.error?.error ?? 'Could not add this opening.'));
      }
    });
  }

  saveKey(): void {
    this.keyMessage.set(null);
    this.practice.saveJobSourceKey(this.keyDraft.trim()).subscribe({
      next: (s) => {
        this.settings.set(s);
        this.keyDraft = '';
        this.keyError.set(false);
        this.keyMessage.set('Key saved ✓');
        this.search(1);
      },
      error: (err) => {
        this.keyError.set(true);
        this.keyMessage.set(err.error?.error ?? 'Could not save the key.');
      }
    });
  }

  removeKey(): void {
    this.practice.deleteJobSourceKey().subscribe(() => {
      this.settings.update((s) => (s ? { ...s, has_key: false, masked_key: '' } : s));
      this.search(1);
    });
  }

  toggle(id: string): void {
    this.open.update((s) => {
      const next = new Set(s);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  matchClass(match: number): string {
    if (match >= 70) return 'bg-emerald-500/15 text-emerald-300';
    if (match >= 40) return 'bg-amber-500/15 text-amber-300';
    return 'bg-red-500/10 text-red-300';
  }

  modeClass(mode: string): string {
    switch (mode) {
      case 'remote':
        return 'bg-emerald-500/15 text-emerald-300';
      case 'hybrid':
        return 'bg-sky-500/15 text-sky-300';
      default:
        return 'bg-surface-border text-gray-300';
    }
  }

  modeLabel(mode: string): string {
    return mode === 'remote' ? 'Remote' : mode === 'hybrid' ? 'Hybrid' : 'On-site';
  }

  formatDate(iso: string): string {
    return this.i18n.formatDate(iso, { day: 'numeric', month: 'short' });
  }

  private savedFilters(): JobSearchFilters {
    const defaults: JobSearchFilters = { q: '', country: 'US', remote_only: false, date_posted: 'month', page: 1 };
    try {
      const raw = localStorage.getItem(FILTERS_KEY);
      return raw ? { ...defaults, ...JSON.parse(raw), page: 1 } : defaults;
    } catch {
      return defaults;
    }
  }

  private saveFilters(): void {
    try {
      localStorage.setItem(FILTERS_KEY, JSON.stringify(this.filters));
    } catch {
      // storage unavailable: filters reset next visit
    }
  }
}
