import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../../environments/environment';
import { AISettings, AITestResult, JobSearchFilters, JobSearchResult, JobSourceSettings, SourceJob, ProgressOverview, ProgressReport, CoachMessage, Debrief, GapReport, Journey, Evaluation, Interview, InterviewFocus, Job, JobInput, MatchAnalysis, PracticeSession, PrepPack, Resume, Scores, SessionScore, Tailoring, Topic, TopicScore } from '../models/practice.model';

/** Resume, target job and AI interview scripts. */
@Injectable({ providedIn: 'root' })
export class PracticeService {
  private readonly http = inject(HttpClient);
  private readonly api = environment.apiUrl;

  getResume(): Observable<Resume> {
    return this.http.get<Resume>(`${this.api}/resume`);
  }

  saveResume(resume: Resume): Observable<Resume> {
    return this.http.put<Resume>(`${this.api}/resume`, resume);
  }

  listJobs(): Observable<Job[]> {
    return this.http.get<Job[]>(`${this.api}/jobs`);
  }

  createJob(job: JobInput): Observable<Job> {
    return this.http.post<Job>(`${this.api}/jobs`, job);
  }

  updateJob(id: string, job: JobInput): Observable<Job> {
    return this.http.put<Job>(`${this.api}/jobs/${id}`, job);
  }

  deleteJob(id: string): Observable<void> {
    return this.http.delete<void>(`${this.api}/jobs/${id}`);
  }

  activateJob(id: string): Observable<void> {
    return this.http.post<void>(`${this.api}/jobs/${id}/activate`, {});
  }

  getScores(): Observable<Scores> {
    return this.http.get<Scores>(`${this.api}/scores`);
  }

  /** Catalogue of practice topics. Served by the API so ids never drift from the prompts. */
  listTopics(): Observable<Topic[]> {
    return this.http.get<Topic[]>(`${this.api}/interview/topics`);
  }

  /** Per-topic averages across the user's evaluated answers. */
  getTopicBreakdown(): Observable<TopicScore[]> {
    return this.http.get<TopicScore[]>(`${this.api}/scores/topics`);
  }

  evaluateAnswer(payload: { interview_id: string; turn_index: number; transcript: string }): Observable<Evaluation> {
    return this.http.post<Evaluation>(`${this.api}/interview/evaluate`, payload);
  }

  /** Grades a whole session at once, so nothing interrupts the interview. */
  scoreSession(payload: {
    interview_id: string;
    answers: { turn_index: number; transcript: string; duration_ms?: number; long_pauses?: number; longest_pause_ms?: number }[];
    /** Scaffolding level the session was spoken at (progression engine). */
    level?: number;
    follow_ups?: { turn_index: number; question: string; transcript: string; duration_ms: number; long_pauses: number; longest_pause_ms: number }[];
  }): Observable<SessionScore> {
    return this.http.post<SessionScore>(`${this.api}/interview/score-session`, payload);
  }

  listSessions(): Observable<PracticeSession[]> {
    return this.http.get<PracticeSession[]>(`${this.api}/sessions`);
  }

  /** Turns a job screenshot or a resume PDF/DOCX into editable text. */
  extractDocument(kind: 'job' | 'resume', mimeType: string, base64: string): Observable<{ text: string }> {
    return this.http.post<{ text: string }>(`${this.api}/tailor/extract`, {
      kind,
      mime_type: mimeType,
      data: base64
    });
  }

  analyzeMatch(jobText: string, resumeText: string, jobId?: string): Observable<MatchAnalysis> {
    return this.http.post<MatchAnalysis>(`${this.api}/tailor/analyze`, {
      job_text: jobText,
      resume_text: resumeText,
      ...(jobId ? { job_id: jobId } : {})
    });
  }

  /** Stores a resume version as the one used for a job (interviews, prep, debrief). */
  saveJobResume(jobId: string, resumeText: string, score: number): Observable<void> {
    return this.http.put<void>(`${this.api}/jobs/${jobId}/resume`, { resume_text: resumeText, score });
  }

  /** Makes a job fall back to the base resume. */
  clearJobResume(jobId: string): Observable<void> {
    return this.http.delete<void>(`${this.api}/jobs/${jobId}/resume`);
  }

  tailorResume(payload: {
    job_id?: string;
    job_title: string;
    job_text: string;
    resume_text: string;
    confirmations: { requirement: string; note: string }[];
    before: MatchAnalysis | null;
  }): Observable<Tailoring> {
    return this.http.post<Tailoring>(`${this.api}/tailor`, payload);
  }

  listTailorings(): Observable<Tailoring[]> {
    return this.http.get<Tailoring[]>(`${this.api}/tailor`);
  }

  getPrepPack(jobId: string): Observable<PrepPack> {
    return this.http.get<PrepPack>(`${this.api}/prep/${jobId}`);
  }

  generatePrepPack(jobId: string): Observable<PrepPack> {
    return this.http.post<PrepPack>(`${this.api}/prep/generate`, { job_id: jobId });
  }

  listDebriefs(): Observable<Debrief[]> {
    return this.http.get<Debrief[]>(`${this.api}/debrief`);
  }

  createDebrief(payload: { job_id?: string; notes: string }): Observable<Debrief> {
    return this.http.post<Debrief>(`${this.api}/debrief`, payload);
  }

  latestInterview(): Observable<Interview> {
    return this.http.get<Interview>(`${this.api}/interview/latest`);
  }

  generateInterview(
    level: string,
    jobId?: string,
    topics: string[] = [],
    focus: InterviewFocus = 'mixed'
  ): Observable<Interview> {
    return this.http.post<Interview>(`${this.api}/interview/generate`, {
      level,
      focus,
      ...(jobId ? { job_id: jobId } : {}),
      ...(topics.length ? { topics } : {})
    });
  }

  getAISettings(): Observable<AISettings> {
    return this.http.get<AISettings>(`${this.api}/ai-settings`);
  }

  /** Sends a tiny prompt through the saved provider to check it really answers. */
  testAI(): Observable<AITestResult> {
    return this.http.post<AITestResult>(`${this.api}/ai-settings/test`, {});
  }

  saveAISettings(payload: { provider: string; api_key: string; model: string }): Observable<AISettings> {
    return this.http.put<AISettings>(`${this.api}/ai-settings`, payload);
  }

  getGap(jobId: string): Observable<GapReport> {
    return this.http.get<GapReport>(`${this.api}/gap/${jobId}`);
  }

  generateGap(jobId: string): Observable<GapReport> {
    return this.http.post<GapReport>(`${this.api}/gap/generate`, { job_id: jobId });
  }

  getJourney(): Observable<Journey> {
    return this.http.get<Journey>(`${this.api}/journey`);
  }

  coachHistory(): Observable<CoachMessage[]> {
    return this.http.get<CoachMessage[]>(`${this.api}/coach/messages`);
  }

  askCoach(message: string): Observable<{ user: CoachMessage; assistant: CoachMessage }> {
    return this.http.post<{ user: CoachMessage; assistant: CoachMessage }>(`${this.api}/coach/messages`, { message });
  }

  clearCoach(): Observable<void> {
    return this.http.delete<void>(`${this.api}/coach/messages`);
  }

  getProgress(): Observable<ProgressOverview> {
    return this.http.get<ProgressOverview>(`${this.api}/progress`);
  }

  getProgressReport(id: string): Observable<ProgressReport> {
    return this.http.get<ProgressReport>(`${this.api}/progress/reports/${id}`);
  }

  generateReportCorrections(id: string): Observable<ProgressReport> {
    return this.http.post<ProgressReport>(`${this.api}/progress/reports/${id}/corrections`, {});
  }

  searchJobs(f: JobSearchFilters): Observable<JobSearchResult> {
    const params: Record<string, string> = {
      q: f.q,
      country: f.country,
      remote_only: String(f.remote_only),
      date_posted: f.date_posted,
      page: String(f.page)
    };
    if (f.exact) params['exact'] = 'true';
    return this.http.get<JobSearchResult>(`${this.api}/job-source/search`, { params });
  }

  importSourceJob(job: SourceJob): Observable<{ id: string; title: string; company: string }> {
    return this.http.post<{ id: string; title: string; company: string }>(`${this.api}/job-source/import`, {
      title: job.title,
      company: job.company,
      location: job.location,
      work_mode: job.work_mode,
      publisher: job.publisher,
      source: job.source,
      salary: job.salary,
      description: job.description,
      apply_url: job.apply_url
    });
  }

  getJobSourceSettings(): Observable<JobSourceSettings> {
    return this.http.get<JobSourceSettings>(`${this.api}/job-source/settings`);
  }

  saveJobSourceKey(apiKey: string): Observable<JobSourceSettings> {
    return this.http.put<JobSourceSettings>(`${this.api}/job-source/settings`, { api_key: apiKey });
  }

  deleteJobSourceKey(): Observable<void> {
    return this.http.delete<void>(`${this.api}/job-source/settings`);
  }
}
