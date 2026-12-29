import { DOCUMENT } from '@angular/common';
import { Injectable, inject, signal } from '@angular/core';

import { PT_DICTIONARY, PT_PATTERNS } from './pt';

export type AppLang = 'pt' | 'en';

const STORAGE_KEY = 'dsfr.lang';
const ATTRIBUTES = ['placeholder', 'aria-label', 'title', 'alt'] as const;

/**
 * Site language.
 *
 * The UI is written in English and translated to Portuguese on the rendered
 * page, from a dictionary (English text → Portuguese) plus a few patterns for
 * sentences with values in them. This keeps templates untouched: a string
 * missing from the dictionary simply shows in English.
 *
 * Not translated:
 *  - anything inside [data-i18n-skip] — the Interviews screen (practice is in
 *    English on purpose) and content the user or the AI wrote (transcripts,
 *    answers, job postings), so a sentence there is never "corrected";
 *  - form values (only placeholders, labels, titles and alt texts are).
 *
 * The choice is saved in the browser and sent to the API (X-App-Lang), which
 * makes the AI write its explanations in the same language.
 */
@Injectable({ providedIn: 'root' })
export class I18nService {
  private readonly doc = inject(DOCUMENT);

  readonly lang = signal<AppLang>(this.initialLang());

  // Original English of every text node / attribute we changed, so switching
  // back to English restores it exactly.
  private readonly originalText = new WeakMap<Text, string>();
  private readonly originalAttr = new WeakMap<Element, Map<string, string>>();
  // What we last wrote into each node/attribute: a mutation that leaves that
  // exact value is the echo of our own write, not a new value from Angular.
  private readonly lastWritten = new WeakMap<Text, string>();
  private readonly lastWrittenAttr = new WeakMap<Element, Map<string, string>>();
  private observer: MutationObserver | null = null;

  constructor() {
    this.doc.documentElement.lang = this.lang() === 'pt' ? 'pt-BR' : 'en';
  }

  /** Starts translating the page and keeps up with Angular's updates. */
  start(): void {
    if (this.observer) return;
    this.observer = new MutationObserver((mutations) => {
      for (const m of mutations) {
        if (m.type === 'characterData' && m.target instanceof Text) {
          const node = m.target;
          if (node.data === this.lastWritten.get(node)) continue; // our own write
          // Angular rewrote a binding: the new value is English again.
          this.originalText.delete(node);
          this.translateText(node);
        } else if (m.type === 'attributes' && m.target instanceof Element && m.attributeName) {
          const el = m.target;
          const name = m.attributeName;
          if (el.getAttribute(name) === this.lastWrittenAttr.get(el)?.get(name)) continue;
          this.originalAttr.get(el)?.delete(name);
          this.translateAttr(el, name);
        } else {
          m.addedNodes.forEach((n) => this.translateTree(n));
        }
      }
    });
    this.observer.observe(this.doc.body, {
      subtree: true,
      childList: true,
      characterData: true,
      attributes: true,
      attributeFilter: [...ATTRIBUTES]
    });
    this.applyAll();
  }

  setLang(lang: AppLang): void {
    if (lang === this.lang()) return;
    this.lang.set(lang);
    try {
      localStorage.setItem(STORAGE_KEY, lang);
    } catch {
      // storage unavailable (private mode): the choice lasts this visit only
    }
    this.doc.documentElement.lang = lang === 'pt' ? 'pt-BR' : 'en';
    this.applyAll();
  }

  /** Translates one English string (for code that builds text itself). */
  t(text: string): string {
    return this.lang() === 'pt' ? translatePT(text) ?? text : text;
  }

  private initialLang(): AppLang {
    try {
      const saved = localStorage.getItem(STORAGE_KEY);
      if (saved === 'pt' || saved === 'en') return saved;
    } catch {
      // ignore
    }
    return 'pt';
  }

  private applyAll(): void {
    this.translateTree(this.doc.body);
  }

  /** Inside a no-translate zone (the element itself or an ancestor). */
  private skipped(el: Element | null): boolean {
    return !!el?.closest('[data-i18n-skip]');
  }

  /** Text that is code or user input, never UI copy. */
  private rawTextContainer(el: Element | null): boolean {
    return !!el?.closest('script, style, textarea, code, pre');
  }

  private translateTree(root: Node): void {
    if (root instanceof Text) {
      this.translateText(root);
      return;
    }
    if (!(root instanceof Element) || this.skipped(root)) return;
    for (const attr of ATTRIBUTES) {
      if (root.hasAttribute(attr)) this.translateAttr(root, attr);
    }
    const walker = this.doc.createTreeWalker(root, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT, {
      acceptNode: (node) => {
        if (node instanceof Element) {
          if (node.hasAttribute('data-i18n-skip') || ['SCRIPT', 'STYLE'].includes(node.tagName)) {
            return NodeFilter.FILTER_REJECT;
          }
          if (node.tagName === 'TEXTAREA') {
            // Its placeholder is UI copy; its content is the user's text.
            for (const attr of ATTRIBUTES) {
              if (node.hasAttribute(attr)) this.translateAttr(node, attr);
            }
            return NodeFilter.FILTER_REJECT;
          }
          return NodeFilter.FILTER_ACCEPT;
        }
        return NodeFilter.FILTER_ACCEPT;
      }
    });
    let node = walker.nextNode();
    while (node) {
      if (node instanceof Text) {
        this.translateText(node);
      } else if (node instanceof Element) {
        for (const attr of ATTRIBUTES) {
          if (node.hasAttribute(attr)) this.translateAttr(node, attr);
        }
      }
      node = walker.nextNode();
    }
  }

  private translateText(node: Text): void {
    if (this.skipped(node.parentElement) || this.rawTextContainer(node.parentElement)) return;
    const original = this.originalText.get(node) ?? node.data;
    if (!/[A-Za-z]{2,}/.test(original)) return;
    if (!this.originalText.has(node)) this.originalText.set(node, original);
    const next = this.lang() === 'pt' ? withSameSpacing(original, translatePT(original.trim())) : original;
    if (next !== node.data) {
      this.lastWritten.set(node, next);
      node.data = next;
    }
  }

  private translateAttr(el: Element, name: string): void {
    if (this.skipped(el)) return;
    let saved = this.originalAttr.get(el);
    const current = el.getAttribute(name) ?? '';
    const original = saved?.get(name) ?? current;
    if (!/[A-Za-z]{2,}/.test(original)) return;
    if (!saved) {
      saved = new Map();
      this.originalAttr.set(el, saved);
    }
    if (!saved.has(name)) saved.set(name, original);
    const next = this.lang() === 'pt' ? translatePT(original.trim()) ?? original : original;
    if (next !== current) {
      let written = this.lastWrittenAttr.get(el);
      if (!written) {
        written = new Map();
        this.lastWrittenAttr.set(el, written);
      }
      written.set(name, next);
      el.setAttribute(name, next);
    }
  }
}

/** Keeps the leading/trailing whitespace of the original text node. */
function withSameSpacing(original: string, translated: string | null): string {
  if (translated === null) return original;
  const lead = original.match(/^\s*/)?.[0] ?? '';
  const trail = original.match(/\s*$/)?.[0] ?? '';
  return lead + translated + trail;
}

function translatePT(text: string): string | null {
  const key = text.replace(/\s+/g, ' ').trim();
  const direct = lookup(key);
  if (direct !== null) return direct;
  // Separators glued to a translated phrase by the template (". note",
  // "· label", "— text"): translate the phrase and keep the separator.
  const m = key.match(/^([.•·—–:,]\s*)(.+)$/s);
  if (m) {
    const inner = lookup(m[2]);
    if (inner !== null) return m[1] + inner;
    const t = m[2].match(/^(.+?)(\s*[.·:,])$/s);
    const innerTrimmed = t ? lookup(t[1]) : null;
    if (t && innerTrimmed !== null) return m[1] + innerTrimmed + t[2];
  }
  return null;
}

function lookup(key: string): string | null {
  const hit = PT_DICTIONARY[key];
  if (hit !== undefined) return hit;
  for (const [re, replacement] of PT_PATTERNS) {
    if (re.test(key)) return key.replace(re, replacement);
  }
  return null;
}
