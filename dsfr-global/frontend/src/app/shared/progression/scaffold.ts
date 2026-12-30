import { ScaffoldLevel } from '../../core/models/progression.model';

/** What the draft looks like at each scaffolding level. */
export interface Scaffold {
  level: ScaffoldLevel;
  /** Level 1: the whole model answer. */
  full: string;
  /** Level 2: each sentence reduced to its opening words. */
  partial: string[];
  /** Level 3: 3-5 word anchors. */
  anchors: string[];
}

export const LEVELS: { value: ScaffoldLevel; icon: string; label: string; hint: string }[] = [
  { value: 1, icon: '📜', label: 'Full draft', hint: 'The whole model answer, to read along.' },
  { value: 2, icon: '✂️', label: 'Partial draft', hint: 'Only the start of each sentence — you complete it.' },
  { value: 3, icon: '⚓', label: 'Anchors', hint: '3-5 word anchors to guide you.' },
  { value: 4, icon: '🎯', label: 'No draft', hint: 'Nothing on screen, like the real situation.' }
];

export function sentences(text: string): string[] {
  return (text || '')
    .replace(/\s+/g, ' ')
    .split(/(?<=[.!?])\s+(?=[A-Z0-9"“[])/)
    .map((s) => s.trim())
    .filter(Boolean);
}

/** Sentences cut at commas, semicolons and colons: one line per idea. */
export function clauses(text: string): string[] {
  return sentences(text)
    .flatMap((s) => s.split(/(?<=[,;:])\s+|\s+(?:—|–)\s+/))
    .map((c) => c.trim())
    .filter((c) => c.split(' ').length >= 2);
}

/** Opening words of a clause: enough to start talking, not to read it. */
export function opening(sentence: string): string {
  const words = sentence.split(' ');
  const keep = words.length <= 4 ? 2 : words.length <= 9 ? 3 : 4;
  return words.length <= keep ? sentence : words.slice(0, keep).join(' ') + ' …';
}

const STOP = new Set(['i', 'we', 'you', 'a', 'an', 'the', 'and', 'or', 'but', 'so', 'with', 'for', 'on', 'in', 'to', 'of',
  'at', 'by', 'my', 'our', 'is', 'are', 'was', 'were', 'it', 'that', 'this', 'then', 'also', 'just', 'really', 'very', "i'm", "we're"]);

/** 3-5 meaningful words from a clause: stop words trimmed from both ends. */
function anchorOf(clause: string): string {
  let words = clause.replace(/[.,;:!?"“”]+/g, '').split(/\s+/).filter(Boolean);
  while (words.length && STOP.has(words[0].toLowerCase())) words = words.slice(1);
  words = words.slice(0, 5);
  while (words.length > 1 && STOP.has(words[words.length - 1].toLowerCase())) words = words.slice(0, -1);
  return words.join(' ');
}

export function buildScaffold(script: string, points: string[] | undefined, level: ScaffoldLevel): Scaffold {
  const parts = clauses(script);
  let anchors = (points ?? []).map(anchorOf).filter(Boolean);
  if (!anchors.length) anchors = parts.map(anchorOf).filter((a) => a.split(' ').length >= 2);
  return { level, full: script, partial: parts.map(opening), anchors: [...new Set(anchors)].slice(0, 6) };
}
