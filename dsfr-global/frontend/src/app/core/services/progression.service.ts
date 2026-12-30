import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../../environments/environment';
import { FlowHistory, ModuleProgress, ProgressModule } from '../models/progression.model';

@Injectable({ providedIn: 'root' })
export class ProgressionService {
  private readonly http = inject(HttpClient);
  private readonly api = environment.apiUrl;

  all(): Observable<ModuleProgress[]> {
    return this.http.get<ModuleProgress[]>(`${this.api}/progression`);
  }
  module(module: ProgressModule): Observable<ModuleProgress> {
    return this.http.get<ModuleProgress>(`${this.api}/progression/${module}`);
  }
  setLevel(module: ProgressModule, level: number): Observable<ModuleProgress> {
    return this.http.put<ModuleProgress>(`${this.api}/progression/${module}/level`, { level });
  }
  history(module: ProgressModule, days = 90): Observable<FlowHistory> {
    const tz = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
    return this.http.get<FlowHistory>(`${this.api}/progression/${module}/history`, {
      params: new HttpParams().set('tz', tz).set('days', days)
    });
  }
}
