import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../../environments/environment';
import {
  AttemptInput, AttemptResult, DailyDayView, DailyHistoryDay, ResumeTalk, SpeechAttempt,
  SpeechItem, SpeechItemInput, SpeechModule, SpeechStats
} from '../models/speaking.model';

/** Daily Practice, Resume Talk and the speaking engine they share. */
@Injectable({ providedIn: 'root' })
export class SpeakingService {
  private readonly http = inject(HttpClient);
  private readonly api = environment.apiUrl;

  // Daily Practice
  dailyTeams(): Observable<{ teams: string[] }> {
    return this.http.get<{ teams: string[] }>(`${this.api}/daily/teams`);
  }
  saveDailyTeams(teams: string[]): Observable<{ teams: string[] }> {
    return this.http.put<{ teams: string[] }>(`${this.api}/daily/teams`, { teams });
  }
  dailyHistory(): Observable<DailyHistoryDay[]> {
    return this.http.get<DailyHistoryDay[]>(`${this.api}/daily/history`);
  }
  dailyDay(day: string): Observable<DailyDayView> {
    return this.http.get<DailyDayView>(`${this.api}/daily/days/${day}`);
  }
  saveDailyNotes(day: string, notes: { team: string; notes_pt: string }[]): Observable<DailyDayView> {
    return this.http.put<DailyDayView>(`${this.api}/daily/days/${day}/notes`, { notes });
  }
  prepareDaily(day: string, force = false): Observable<DailyDayView> {
    const params = force ? new HttpParams().set('force', 'true') : undefined;
    return this.http.post<DailyDayView>(`${this.api}/daily/days/${day}/prepare`, {}, { params });
  }

  // Resume Talk
  resumeTalk(): Observable<ResumeTalk> {
    return this.http.get<ResumeTalk>(`${this.api}/resume-talk`);
  }
  generateResumeTalk(): Observable<ResumeTalk> {
    return this.http.post<ResumeTalk>(`${this.api}/resume-talk/generate`, {});
  }
  pitchForJob(jobId: string): Observable<SpeechItem> {
    return this.http.post<SpeechItem>(`${this.api}/resume-talk/pitch`, { job_id: jobId });
  }
  createResumeItem(input: SpeechItemInput): Observable<SpeechItem> {
    return this.http.post<SpeechItem>(`${this.api}/resume-talk/items`, input);
  }

  // Shared engine
  updateItem(id: string, input: SpeechItemInput): Observable<SpeechItem> {
    return this.http.put<SpeechItem>(`${this.api}/speaking/items/${id}`, input);
  }
  deleteItem(id: string): Observable<void> {
    return this.http.delete<void>(`${this.api}/speaking/items/${id}`);
  }
  rewrite(id: string): Observable<SpeechItem> {
    return this.http.post<SpeechItem>(`${this.api}/speaking/items/${id}/rewrite`, {});
  }
  attempts(id: string): Observable<SpeechAttempt[]> {
    return this.http.get<SpeechAttempt[]>(`${this.api}/speaking/items/${id}/attempts`);
  }
  recordAttempt(id: string, input: AttemptInput): Observable<AttemptResult> {
    return this.http.post<AttemptResult>(`${this.api}/speaking/items/${id}/attempts`, input);
  }
  correct(attemptId: string): Observable<SpeechAttempt> {
    return this.http.post<SpeechAttempt>(`${this.api}/speaking/attempts/${attemptId}/correct`, {});
  }
  stats(module: SpeechModule, days = 28): Observable<SpeechStats> {
    const tz = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
    const params = new HttpParams().set('module', module).set('tz', tz).set('days', days);
    return this.http.get<SpeechStats>(`${this.api}/speaking/stats`, { params });
  }
}
