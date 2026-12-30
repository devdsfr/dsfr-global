import { ModuleProgress } from './progression.model';

/** Spoken practice shared by Daily Practice and Resume Talk. */

export type SpeechModule = 'daily' | 'resume';
export type SpeechKind = 'daily' | 'pitch' | 'experience' | 'star' | 'question';
/** Scaffolding level 1-4: full draft, partial draft, anchors, no draft. */
export type SupportLevel = 1 | 2 | 3 | 4;

export interface SpeechPhrase { pt: string; en: string; }

export interface SpeechItem {
  id: string;
  module: SpeechModule;
  kind: SpeechKind;
  title: string;
  prompt: string;
  notes_pt: string;
  script: string;
  points: string[];
  phrases: SpeechPhrase[];
  follow_ups: string[];
  day?: string;
  team?: string;
  job_id?: string;
  level: number;
  best_score: number;
  attempts: number;
  target_min_sec?: number;
  target_max_sec?: number;
}

export interface SpeechCorrection {
  corrected: string;
  errors: { wrong: string; right: string; why: string }[];
  tip: string;
}

export interface SpeechAttempt {
  id: string;
  item_id: string;
  support: SupportLevel;
  kind: 'main' | 'follow_up';
  prompt: string;
  transcript: string;
  duration_ms: number;
  long_pauses: number;
  longest_pause_ms: number;
  words: number;
  wpm: number;
  fillers: number;
  flow: number;
  /** -1 when the attempt had no reference (follow-up questions). */
  coverage: number;
  grammar: number;
  score: number;
  xp: number;
  covered: string[];
  missed: string[];
  tips: string[];
  correction: SpeechCorrection | null;
  created_at: string;
}

export interface AttemptInput {
  support: SupportLevel;
  kind?: 'main' | 'follow_up';
  prompt?: string;
  transcript: string;
  duration_ms: number;
  long_pauses: number;
  longest_pause_ms: number;
}

export interface AttemptResult {
  attempt: SpeechAttempt;
  item: SpeechItem;
  /** The module's level after this attempt (level-ups included). */
  progress: ModuleProgress;
}

export interface SpeechDayStat {
  day: string;
  attempts: number;
  avg_score: number;
  avg_flow: number;
  speaking_ms: number;
  long_pauses: number;
  xp: number;
}

export interface WeekStat {
  attempts: number;
  speaking_ms: number;
  avg_score: number;
  avg_flow: number;
  long_pauses: number;
  pauses_per_min: number;
}

export interface SpeechStats {
  days: SpeechDayStat[];
  streak: number;
  xp_total: number;
  rank: string;
  this_week: WeekStat;
  last_week: WeekStat;
}

export interface DailyDayView {
  day: string;
  teams: string[];
  items: SpeechItem[];
  suggested_support: SupportLevel;
  prepared: boolean;
}

export interface DailyHistoryDay {
  day: string;
  entries: number;
  practiced: number;
  attempts: number;
  best_avg: number;
}

export interface ResumeTalk {
  pitches: SpeechItem[];
  experiences: SpeechItem[];
  stars: SpeechItem[];
  questions: SpeechItem[];
  has_resume: boolean;
}

export interface SpeechItemInput {
  kind?: Exclude<SpeechKind, 'daily'>;
  title?: string;
  prompt?: string;
  notes_pt?: string;
  script?: string;
  points?: string[];
}
