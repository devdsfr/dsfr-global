import { Injectable, inject, signal } from '@angular/core';

import { ProgressCounter } from '../models/practice.model';
import { PracticeService } from './practice.service';

/** The 10-interview counter, shared by the menu and the Interviews screen. */
@Injectable({ providedIn: 'root' })
export class ProgressStore {
  private readonly practice = inject(PracticeService);

  readonly counter = signal<ProgressCounter | null>(null);

  refresh(): void {
    this.practice.getProgress().subscribe({
      next: (o) => this.counter.set(o.counter),
      error: () => void 0
    });
  }

  /** Called with the counter returned by a just-scored session. */
  set(counter: ProgressCounter): void {
    this.counter.set(counter);
  }
}
