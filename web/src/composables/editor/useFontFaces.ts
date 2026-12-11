import { shallowRef } from 'vue';

import { characterMeasure, loadFontFace } from '@/lib/browser/fonts';
import type { TextMeasure } from '@/lib/editor/textLayout';

export type FontFaces = ReturnType<typeof useFontFaces>;

/**
 * Loads fonts by their names into the page, each once under a family name of its own,
 * and measures them once they are ready, so texts break like they are rendered.
 * url returns the address of the file of a font.
 */
export function useFontFaces(url: (name: string) => string) {
  // The measures of the fonts the page has loaded by their names, replaced whenever one more is ready
  const measures = shallowRef(new Map<string, TextMeasure>());
  // The family names the fonts are loaded under, since the names of the server may hold any character
  const families = new Map<string, string>();
  const requested = new Set<string>();

  /** Returns the family name a font is shown under on the page. */
  function familyOf(name: string): string {
    let family = families.get(name);
    if (family === undefined) {
      family = `editor-font-${families.size + 1}`;
      families.set(name, family);
    }
    return family;
  }

  /** Loads a font into the page once, after which measureOf returns its measure. */
  async function ensureFont(name: string): Promise<void> {
    if (requested.has(name)) return;
    requested.add(name);
    try {
      await loadFontFace(familyOf(name), url(name));
    } catch {
      // A font that cannot load is shown in the fallback font of the browser
      return;
    }
    const measure = characterMeasure(familyOf(name));
    if (!measure) return;
    measures.value = new Map(measures.value).set(name, measure);
  }

  /** Returns the measure of a loaded font, or null while it loads. */
  function measureOf(name: string): TextMeasure | null {
    return measures.value.get(name) ?? null;
  }

  return {
    familyOf,
    ensureFont,
    measureOf,
  };
}
