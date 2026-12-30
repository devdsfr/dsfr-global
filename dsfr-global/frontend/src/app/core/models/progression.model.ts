/** Shared progression engine: one 1-4 level per spoken module. */

export type ProgressModule = 'daily' | 'interview' | 'resume';
export type ScaffoldLevel = 1 | 2 | 3 | 4;

export interface ProgressRequirement {
  key: 'sessions' | 'days' | 'flow' | 'score' | 'pauses' | 'speaking';
  current: number;
  target: number;
  lower_is_better: boolean;
  met: boolean;
}

export interface ProgressEvent {
  level_up: boolean;
  from: number;
  to: number;
  new_unlock: boolean;
}

export interface ModuleProgress {
  module: ProgressModule;
  level: ScaffoldLevel;
  unlocked: ScaffoldLevel;
  /** 0 at the top level. */
  next_level: number;
  requirements: ProgressRequirement[];
  samples_at_level: number;
  /** Flow collapsed at this level: suggest going back one step. */
  step_down: boolean;
  event?: ProgressEvent;
}

export interface FlowDay {
  day: string;
  samples: number;
  avg_flow: number;
  avg_score: number;
  speaking_ms: number;
  long_pauses: number;
  max_level: number;
}

export interface FlowHistory {
  module: ProgressModule;
  days: FlowDay[];
}
