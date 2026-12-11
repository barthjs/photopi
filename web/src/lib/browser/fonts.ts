import type { TextMeasure } from '@/lib/editor/textLayout';

// The size characters are measured at, large enough that rounding of the browser does not matter
const MEASURE_SIZE_PX = 100;
// The characters that tabular-nums sets at equal width
const FIGURE = /^[0-9]$/;

/** Loads a font file under a family name for the page and resolves once the browser can draw with it. */
export async function loadFontFace(family: string, url: string): Promise<void> {
  const face = new FontFace(family, `url("${url}")`);
  await face.load();
  document.fonts.add(face);
}

/**
 * Returns a measure of a loaded font family that sums the advances of single characters at a font size of 1,
 * leaving out kerning and ligatures like textLayout expects, or null without a canvas.
 */
export function characterMeasure(family: string): TextMeasure | null {
  const context = document.createElement('canvas').getContext('2d');
  if (!context) return null;
  context.font = `${MEASURE_SIZE_PX}px "${family}"`;

  const advances = new Map<string, number>();
  return (text) => {
    let width = 0;
    for (const character of text) {
      let advance = advances.get(character);
      if (advance === undefined) {
        advance = context.measureText(character).width / MEASURE_SIZE_PX;
        advances.set(character, advance);
      }
      width += advance;
    }
    return width;
  };
}

/**
 * Returns a measure that takes the figures of a loaded font family at equal width, as tabular-nums draws them,
 * and every other character from measure, which has to sum single characters like characterMeasure.
 */
export function tabularMeasure(family: string, measure: TextMeasure): TextMeasure {
  const figures = new Map<string, number>();
  return (text) => {
    let width = 0;
    let rest = '';
    for (const character of text) {
      if (!FIGURE.test(character)) {
        rest += character;
        continue;
      }
      let advance = figures.get(character);
      if (advance === undefined) {
        advance = figureAdvance(family, character);
        figures.set(character, advance);
      }
      width += advance;
    }
    return width + measure(rest);
  };
}

/** Returns the advance of a figure at equal width at a font size of 1, measured in the page. */
function figureAdvance(family: string, figure: string): number {
  // A canvas knows no font-variant-numeric
  const probe = document.createElement('span');
  Object.assign(probe.style, {
    position: 'absolute',
    visibility: 'hidden',
    whiteSpace: 'pre',
    fontFamily: `"${family}"`,
    fontSize: `${MEASURE_SIZE_PX}px`,
    fontVariantNumeric: 'tabular-nums',
  });
  probe.textContent = figure;
  document.body.append(probe);
  const width = probe.getBoundingClientRect().width;
  probe.remove();
  return width / MEASURE_SIZE_PX;
}
