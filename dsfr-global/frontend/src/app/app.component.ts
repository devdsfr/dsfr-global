import { Component, OnInit, inject } from '@angular/core';
import { RouterOutlet } from '@angular/router';

import { I18nService } from './core/i18n/i18n.service';
import { environment } from '../environments/environment';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [RouterOutlet],
  template: `<router-outlet />`
})
export class AppComponent implements OnInit {
  private readonly i18n = inject(I18nService);

  ngOnInit(): void {
    this.i18n.start();
    this.wakeApi();
  }

  /**
   * The API sleeps when idle on the hosting plan and takes a few seconds to
   * wake. Ping it as soon as the app opens (usually on the login screen), so
   * the first real request doesn't pay that wait.
   */
  private wakeApi(): void {
    const base = environment.apiUrl.replace(/\/api\/v1\/?$/, '');
    fetch(`${base}/healthz`, { mode: 'no-cors', cache: 'no-store' }).catch(() => void 0);
  }
}
