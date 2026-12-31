import { Component, HostListener, inject, signal } from '@angular/core';
import { NavigationEnd, Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { filter } from 'rxjs/operators';

import { AppLang, I18nService } from '../core/i18n/i18n.service';
import { AuthService } from '../core/services/auth.service';
import { ProgressStore } from '../core/services/progress-store.service';
import { LogoComponent } from '../shared/logo.component';

interface NavItem {
  label: string;
  path: string;
  icon: string;
}

@Component({
  selector: 'app-shell',
  standalone: true,
  imports: [RouterOutlet, RouterLink, RouterLinkActive, LogoComponent],
  template: `
    <a href="#main"
       class="sr-only focus:not-sr-only focus:absolute focus:top-3 focus:left-3 focus:z-50 focus:rounded-lg focus:bg-brand focus:px-4 focus:py-2 focus:text-white">
      Skip to content
    </a>

    <div class="min-h-screen lg:flex">
      <!-- Mobile top bar -->
      <div class="lg:hidden sticky top-0 z-30 flex items-center gap-3 border-b border-surface-border bg-surface-card px-4 py-3">
        <button type="button"
                class="rounded-lg p-2 text-gray-300 hover:bg-white/5 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand"
                [attr.aria-expanded]="menuOpen()"
                aria-controls="sidebar"
                (click)="toggleMenu()">
          <span class="sr-only">{{ menuOpen() ? 'Close menu' : 'Open menu' }}</span>
          <svg viewBox="0 0 24 24" class="h-5 w-5" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
            @if (menuOpen()) {
              <path d="M6 6l12 12M18 6L6 18" stroke-linecap="round" />
            } @else {
              <path d="M4 7h16M4 12h16M4 17h16" stroke-linecap="round" />
            }
          </svg>
        </button>
        <app-logo [size]="24" wordmarkClass="text-base" />
        <div class="ml-auto">
        <div class="inline-flex rounded-lg border border-surface-border p-0.5 text-xs" role="group" aria-label="Change language">
          @for (l of langs; track l.id) {
            <button type="button" (click)="setLang(l.id)" [attr.aria-pressed]="i18n.lang() === l.id"
                    class="rounded-md px-2.5 py-1 font-medium transition-colors"
                    [class]="i18n.lang() === l.id ? 'bg-brand text-white' : 'text-gray-400 hover:text-gray-200'">
              {{ l.label }}
            </button>
          }
        </div>
        </div>
      </div>

      <!-- Backdrop closes the drawer on mobile -->
      @if (menuOpen()) {
        <div class="fixed inset-0 z-30 bg-black/60 lg:hidden" (click)="closeMenu()" aria-hidden="true"></div>
      }

      <aside id="sidebar"
             class="fixed inset-y-0 left-0 z-40 flex w-64 shrink-0 flex-col border-r border-surface-border bg-surface-card transition-transform duration-200 lg:static lg:translate-x-0 motion-reduce:transition-none"
             [class]="menuOpen() ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'">
        <div class="hidden lg:block px-6 py-5 border-b border-surface-border">
          <a routerLink="/dashboard" class="rounded focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand">
            <span class="sr-only">DSFR Global — go to dashboard</span>
            <app-logo [size]="28" />
          </a>
        </div>
        <nav class="flex-1 overflow-y-auto px-3 py-4 space-y-1" aria-label="Main">
          @for (item of nav; track item.path) {
            <a
              [routerLink]="item.path"
              routerLinkActive="bg-brand/10 text-brand"
              ariaCurrentWhenActive="page"
              class="flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm text-gray-300 hover:bg-white/5 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand motion-reduce:transition-none"
            >
              <span aria-hidden="true">{{ item.icon }}</span>
              <span>{{ item.label }}</span>
              @if (item.path === '/interviews' && progress.counter(); as c) {
                <!-- Interviews in the current 10-interview cycle, labelled so
                     "0/10" next to "10 interviews trained" isn't a contradiction. -->
                <span class="ml-auto flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-semibold whitespace-nowrap"
                      [class]="c.in_cycle === 0 && c.total > 0 ? 'bg-emerald-500/20 text-emerald-300' : 'bg-white/10 text-gray-300'"
                      [attr.title]="c.total + ' ' + (c.total === 1 ? 'interview trained' : 'interviews trained') + ' · ' + c.in_cycle + '/' + c.cycle_size + ' toward the next progress report'">
                  @if (c.total >= c.cycle_size) {
                    <span>Cycle</span>&ngsp;<span>{{ cycleNumber(c) }}</span><span aria-hidden="true">·</span>
                  }
                  <span>{{ c.in_cycle }}/{{ c.cycle_size }}</span>
                </span>
              }
            </a>
          }
        </nav>
        <div class="px-3 py-4 border-t border-surface-border">
          <button (click)="logout()"
                  class="w-full text-left px-3 py-2.5 rounded-lg text-sm text-gray-300 hover:bg-white/5 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand">
            Sign out
          </button>
        </div>
      </aside>

      <!-- min-w-0: a flex child defaults to min-width:auto, so wide content
           (long job titles, transcripts) pushes the layout past the viewport
           and shifts the sidebar off-screen. -->
      <main id="main" tabindex="-1" class="min-w-0 flex-1 overflow-x-hidden overflow-y-auto focus:outline-none">
        <!-- Desktop top bar: language switch -->
        <div class="hidden lg:flex justify-end px-8 pt-4 -mb-2">
          <div class="inline-flex rounded-lg border border-surface-border p-0.5 text-xs" role="group" aria-label="Change language">
            @for (l of langs; track l.id) {
              <button type="button" (click)="setLang(l.id)" [attr.aria-pressed]="i18n.lang() === l.id"
                      class="rounded-md px-2.5 py-1 font-medium transition-colors"
                      [class]="i18n.lang() === l.id ? 'bg-brand text-white' : 'text-gray-400 hover:text-gray-200'">
                {{ l.label }}
              </button>
            }
          </div>
        </div>
        <router-outlet />
      </main>
    </div>
  `
})
export class ShellComponent {
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);

  readonly i18n = inject(I18nService);
  readonly progress = inject(ProgressStore);
  readonly menuOpen = signal(false);

  readonly langs: { id: AppLang; label: string }[] = [
    { id: 'pt', label: 'PT' },
    { id: 'en', label: 'EN' }
  ];

  readonly nav: NavItem[] = [
    { label: 'Dashboard', path: '/dashboard', icon: '📊' },
    { label: 'My Resume', path: '/resume', icon: '📄' },
    { label: 'Target Job', path: '/job', icon: '🎯' },
    { label: 'Source Job', path: '/source-job', icon: '🔎' },
    { label: 'Resume Match', path: '/tailor', icon: '🧩' },
    { label: 'Interviews', path: '/interviews', icon: '🎤' },
    { label: 'Daily Practice', path: '/daily', icon: '🗣️' },
    { label: 'Resume Talk', path: '/resume-talk', icon: '🎙️' },
    { label: 'Flow Levels', path: '/flow', icon: '📶' },
    { label: 'Progress Reports', path: '/progress', icon: '🏁' },
    { label: 'Prep Pack', path: '/prep', icon: '📋' },
    { label: 'Debrief', path: '/debrief', icon: '📝' },
    { label: 'My Journey', path: '/journey', icon: '🧭' },
    { label: 'GAP Analysis', path: '/gap', icon: '📈' },
    { label: 'Coach', path: '/coach', icon: '🤖' },
    { label: 'AI Settings', path: '/ai-settings', icon: '⚙️' }
  ];

  constructor() {
    // Close the drawer after navigating, otherwise it stays over the new page.
    this.router.events
      .pipe(filter((e): e is NavigationEnd => e instanceof NavigationEnd))
      .subscribe(() => this.menuOpen.set(false));
    this.progress.refresh();
  }

  setLang(lang: AppLang): void {
    this.i18n.setLang(lang);
  }

  @HostListener('document:keydown.escape')
  closeMenu(): void {
    this.menuOpen.set(false);
  }

  toggleMenu(): void {
    this.menuOpen.update((open) => !open);
  }

  logout(): void {
    this.auth.logout();
    this.router.navigate(['/auth/login']);
  }

  /** The cycle being filled now: after 10 interviews, cycle 2 starts at 0/10. */
  cycleNumber(c: { total: number; cycle_size: number }): number {
    return Math.floor(c.total / c.cycle_size) + 1;
  }
}
