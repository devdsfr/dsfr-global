export interface Resume {
  headline: string;
  raw_text: string;
  updated_at?: string;
}

export interface Job {
  id: string;
  title: string;
  company: string;
  seniority: string;
  stack: string;
  raw_text: string;
  is_active: boolean;
  updated_at?: string;
  /** Resume tailored for this job; empty = the base resume is used. */
  resume_text: string;
  /** Latest 0-10 match score of whichever resume this job uses (0 = never scored). */
  resume_score: number;
  has_tailored_resume: boolean;
  resume_updated_at?: string | null;
}

export type JobInput = Pick<Job, 'title' | 'company' | 'seniority' | 'stack' | 'raw_text'>;

export interface InterviewTurn {
  interviewer: string;
  answer: string;
  /** Topic id from the catalogue. Absent on scripts generated before topics existed. */
  topic?: string;
  /** Grading rubric for the answer — never shown to the candidate. */
  expected_points?: string[];
}

/** One subject a practice question can target. Served by GET /interview/topics. */
export interface Topic {
  id: string;
  label: string;
  description: string;
}

/** What the generated script should optimise for. */
export type InterviewFocus = 'language' | 'technical' | 'mixed';

/** Aggregated performance for one topic across the practice history. */
export interface TopicScore {
  topic: string;
  label: string;
  answers: number;
  average_score: number;
  average_content: number;
}

export interface Interview {
  id: string;
  level: string;
  job_id?: string;
  turns: InterviewTurn[];
  created_at: string;
}

export interface AISettings {
  provider: string;
  model: string;
  has_key: boolean;
  masked_key: string;
  server_default: boolean;
}

export interface Evaluation {
  score: number;
  fluency: number;
  grammar: number;
  vocabulary: number;
  /** 0-100 on the turn's rubric. 0 with empty covered/missed = language-only feedback. */
  content: number;
  topic: string;
  covered: string[];
  missed: string[];
  tips: string[];
  improved: string;
}

export interface Scores {
  overall_readiness: number;
  interview: number;
  speaking: number;
  /** Speech read along a full/partial draft (levels 1-2). */
  speaking_read: number;
  /** Spontaneous speech: anchors or no draft (levels 3-4). */
  speaking_spontaneous: number;
  speaking_read_samples: number;
  speaking_spontaneous_samples: number;
  /** False until an answer was spoken and timed: then it is a text estimate. */
  speaking_measured: boolean;
  technical_communication: number;
  answers_practiced: number;
  real_interviews: number;
  sessions_practiced: number;
}

export interface PrepQuestion {
  question: string;
  why: string;
  model_answer: string;
}

export interface WeakPoint {
  gap: string;
  how_to_address: string;
}

export interface PrepContent {
  opening_pitch: string;
  likely_questions: PrepQuestion[];
  questions_to_ask: string[];
  weak_points: WeakPoint[];
}

export interface PrepPack {
  id: string;
  job_id: string;
  content: PrepContent;
  created_at: string;
}

export interface SessionAnswerScore {
  turn_index: number;
  question: string;
  transcript: string;
  score: number;
  fluency: number;
  grammar: number;
  vocabulary: number;
  content: number;
  /** Pauses, pace and fillers when the answer was timed. */
  flow: number;
  long_pauses: number;
  topic: string;
  covered: string[];
  missed: string[];
  tips: string[];
}

export interface FollowUpScore {
  turn_index: number;
  question: string;
  transcript: string;
  score: number;
  flow: number;
  grammar: number;
  tips: string[];
}

export interface SessionScore {
  score: number;
  fluency: number;
  grammar: number;
  vocabulary: number;
  content: number;
  answered: number;
  answers: SessionAnswerScore[];
  flow: number;
  follow_ups: FollowUpScore[];
  /** The 10-interview report counter after this session. */
  progress?: ProgressCounter;
  /** The Interview module's level after this session (progression engine). */
  progression?: import('./progression.model').ModuleProgress;
}

export type RequirementStatus = 'met' | 'partial' | 'missing';

export interface MatchRequirement {
  requirement: string;
  status: RequirementStatus;
  evidence: string;
}

export interface MatchAnalysis {
  score: number;
  breakdown: { hard_skills: number; experience: number; keywords: number; impact: number };
  summary: string;
  requirements: MatchRequirement[];
  missing_keywords: string[];
}

export interface Tailoring {
  id: string;
  job_id: string;
  job_title: string;
  job_text: string;
  original_resume: string;
  before: MatchAnalysis;
  tailored_resume: string;
  after: MatchAnalysis;
  changes: string[];
  created_at: string;
}

export interface PracticeSession {
  id: string;
  job_title: string;
  answers: number;
  score: number;
  created_at: string;
}

export interface DebriefQuestion {
  question: string;
  your_answer: string;
  assessment: string;
  better_answer: string;
}

export interface DebriefContent {
  score: number;
  summary: string;
  went_well: string[];
  to_improve: string[];
  questions: DebriefQuestion[];
  study_next: string[];
  follow_up_email: string;
}

export interface Debrief {
  id: string;
  job_id: string;
  notes: string;
  score: number;
  analysis: DebriefContent;
  created_at: string;
}

// ---- GAP Analysis ----------------------------------------------------------

export type GapStatus = 'strong' | 'partial' | 'missing';

export interface GapSkill {
  skill: string;
  status: GapStatus;
  evidence: string;
}

export interface GapTechnology {
  name: string;
  importance: 'must' | 'nice';
  how_to_close: string;
}

export interface GapVocabulary {
  term: string;
  meaning: string;
  example: string;
}

export interface GapSoftSkill {
  skill: string;
  status: GapStatus;
  tip: string;
}

export interface GapContent {
  technical_score: number;
  summary: string;
  skills: GapSkill[];
  missing_technologies: GapTechnology[];
  vocabulary: GapVocabulary[];
  soft_skills: GapSoftSkill[];
  action_plan: string[];
}

/** Language fit measured from real practice answers — never estimated by the AI. */
export interface LinguisticFit {
  measured: boolean;
  score: number;
  fluency: number;
  grammar: number;
  vocabulary: number;
  answers: number;
}

export interface GapReport {
  id: string;
  job_id: string;
  created_at: string;
  overall: number;
  technical: number;
  linguistic: LinguisticFit;
  weak_topics: TopicScore[];
  content: GapContent;
}

// ---- My Journey ------------------------------------------------------------

export interface JourneyStage {
  id: string;
  title: string;
  description: string;
  status: 'done' | 'current' | 'todo';
  detail: string;
  link: string;
  query?: Record<string, string>;
  link_label: string;
}

export interface JourneyMission {
  id: string;
  kind: 'setup' | 'drill' | 'english' | 'study' | 'resume' | 'gap' | 'prep' | 'debrief';
  title: string;
  why: string;
  link: string;
  query?: Record<string, string>;
  link_label: string;
}

export interface Journey {
  job_id: string;
  job_title: string;
  progress: number;
  readiness: number;
  sessions: number;
  stages: JourneyStage[];
  missions: JourneyMission[];
  mastered: TopicScore[];
  improving: TopicScore[];
}

// ---- Coach -----------------------------------------------------------------

export interface CoachMessage {
  id: string;
  role: 'user' | 'assistant';
  content: string;
  created_at: string;
}

/** Result of POST /ai-settings/test — a real call through the configured AI. */
export interface AITestResult {
  ok: boolean;
  source: 'user' | 'server' | 'none';
  provider: string;
  model: string;
  model_ignored: boolean;
  latency_ms: number;
  reply?: string;
  error?: string;
}

// ---- Progress reports (every 10 interviews) --------------------------------

export interface ProgressCounter {
  total: number;
  cycle_size: number;
  in_cycle: number;
  next_in: number;
  report_id?: string;
  /** True on the session that closed a cycle. */
  just_completed: boolean;
}

export interface ReportSummary {
  id: string;
  cycle: number;
  from_interview: number;
  to_interview: number;
  period_start: string;
  period_end: string;
  score: number;
  delta: number | null;
  has_corrections: boolean;
}

export interface ProgressOverview {
  counter: ProgressCounter;
  reports: ReportSummary[];
}

export interface DimScores {
  score: number;
  fluency: number;
  grammar: number;
  vocabulary: number;
  content: number;
}

export interface ReportAnswer {
  question: string;
  transcript: string;
  model_answer: string;
  score: number;
  content: number;
  missed: string[];
}

export interface ReportStats {
  sessions: number;
  answers: number;
  averages: DimScores;
  previous: DimScores | null;
  trend: { date: string; job_title: string; score: number }[];
  topics: { topic: string; label: string; answers: number; content: number }[];
  recurring_issues: { category: 'grammar' | 'fluency' | 'length'; tip: string; count: number }[];
  missed_points: { point: string; topic: string; count: number }[];
  best: ReportAnswer | null;
  worst: ReportAnswer | null;
  weakest: ReportAnswer[];
}

export interface ReportCorrections {
  summary: string;
  corrections: {
    question: string;
    you_said: string;
    corrected: string;
    errors: { wrong: string; right: string; why: string }[];
  }[];
  tips: string[];
  focus_next: string[];
  generated_at: string;
}

export interface ProgressReport {
  id: string;
  cycle: number;
  from_interview: number;
  to_interview: number;
  period_start: string;
  period_end: string;
  stats: ReportStats;
  corrections: ReportCorrections | null;
}

// ---- Source Job --------------------------------------------------------------

export interface SourceJob {
  id: string;
  source: 'jsearch' | 'himalayas';
  publisher: string;
  title: string;
  company: string;
  logo: string;
  location: string;
  country: string;
  work_mode: 'remote' | 'hybrid' | 'onsite' | 'unknown';
  employment_type: string;
  description: string;
  apply_url: string;
  posted_at: string;
  salary: string;
  /** 0-100, or -1 when the posting names no technology the matcher knows. */
  match: number;
  matched_skills: string[];
  missing_skills: string[];
  imported_job_id?: string;
}

export interface JobSearchResult {
  source: 'jsearch' | 'himalayas';
  keywords: string;
  jobs: SourceJob[];
  page: number;
  has_more: boolean;
  resume_skills: string[];
  note?: string;
  /** Set when an empty search was widened to show openings. */
  applied?: {
    keywords: string;
    country: string;
    date_posted: JobSearchFilters['date_posted'];
    widened: ('keywords' | 'country' | 'date')[];
  };
}

export interface JobSearchFilters {
  q: string;
  country: string;
  remote_only: boolean;
  date_posted: 'today' | '3days' | 'week' | 'month' | 'all';
  page: number;
  /** Don't widen an empty search. */
  exact?: boolean;
}

export interface JobSourceSettings {
  has_key: boolean;
  masked_key: string;
  default_keywords: string;
  resume_skills: string[];
}
