/**
 * Breaks a text into lines that fit a box and finds the font size at which it fits, by rules a renderer elsewhere
 * can follow as well, so a preview breaks like the rendered text. Widths come from a function that measures
 * at a font size of 1 and scale linearly with the size.
 */

/** Measures the advance width of a string at a font size of 1, in the unit of the box. */
export type TextMeasure = (text: string) => number;

export type TextAlignY = 'top' | 'middle' | 'bottom';

/** The box and the font a text is laid out with. Sizes share one unit. */
export type TextLayoutOptions = {
  width: number;
  height: number;
  // The size the text starts with, and the only one without fit
  fontSize: number;
  // The distance of two baselines as a multiple of the font size
  lineHeight: number;
  // The extent of the font above and below the baseline at a font size of 1
  ascent: number;
  descent: number;
  // Shrinks the font in steps of fitStep down to minFontSize until the text fits
  fit: boolean;
  minFontSize: number;
  fitStep: number;
  alignY: TextAlignY;
};

/** One line of a laid-out text. */
export type TextLine = {
  text: string;
  // The advance width of the line at the font size of the result
  width: number;
  // The distance of the baseline from the top of the box
  baseline: number;
};

/** A text laid out in a box. */
export type TextLayout = {
  lines: TextLine[];
  fontSize: number;
  // False when the lines are higher than the box or a word is wider than it, the text is then clipped at the box
  fits: boolean;
};

// A tiny tolerance keeps rounding in the sums from rejecting a text that fits exactly
const FIT_TOLERANCE = 1e-9;

/**
 * Breaks a text into lines that fit the width of the box and places them vertically.
 * Lines of the text stay lines, words wrap at spaces, and a word wider than the box breaks between its characters.
 * With fit, the largest font size from fontSize down to minFontSize at which the text fits wins,
 * and the smallest one is used when none fits.
 */
export function layoutText(
  text: string,
  options: TextLayoutOptions,
  measure: TextMeasure,
): TextLayout {
  let size = options.fontSize;
  let wrapped = wrap(text, options.width / size, measure);
  // Each size is computed from the start, so repeated subtraction adds up no rounding errors
  for (let step = 1; options.fit && !fits(wrapped, size, options); step++) {
    const next = options.fontSize - step * options.fitStep;
    if (next < options.minFontSize) break;
    size = next;
    wrapped = wrap(text, options.width / size, measure);
  }

  const lineHeight = options.lineHeight * size;
  const blockHeight = wrapped.lines.length * lineHeight;
  const top = {
    top: 0,
    middle: (options.height - blockHeight) / 2,
    bottom: options.height - blockHeight,
  }[options.alignY];
  // Like CSS, the space a line has beyond the extent of the font is split evenly above and below it
  const halfLeading = (lineHeight - (options.ascent + options.descent) * size) / 2;

  return {
    lines: wrapped.lines.map((line, index) => ({
      text: line,
      width: measure(line) * size,
      baseline: top + index * lineHeight + halfLeading + options.ascent * size,
    })),
    fontSize: size,
    fits: fits(wrapped, size, options),
  };
}

type Wrapped = {
  lines: string[];
  // Whether a word had to break between its characters
  broken: boolean;
};

/** Reports whether wrapped lines at size fit the height of the box without a broken word. */
function fits(wrapped: Wrapped, size: number, options: TextLayoutOptions): boolean {
  return (
    !wrapped.broken &&
    wrapped.lines.length * options.lineHeight * size <= options.height + FIT_TOLERANCE
  );
}

/** Breaks text into lines no wider than width at a font size of 1. */
function wrap(text: string, width: number, measure: TextMeasure): Wrapped {
  const lines: string[] = [];
  let broken = false;
  for (const paragraph of text.split('\n')) {
    const result = wrapParagraph(paragraph, width, measure);
    lines.push(...result.lines);
    broken = broken || result.broken;
  }
  return {
    lines,
    broken,
  };
}

/** Breaks one line of the text at its spaces, and a word wider than width between its characters. */
function wrapParagraph(paragraph: string, width: number, measure: TextMeasure): Wrapped {
  const lines: string[] = [];
  let broken = false;
  let current: string | null = null;

  for (const word of paragraph.split(' ')) {
    if (current === null) {
      current = word;
    } else if (measure(`${current} ${word}`) <= width) {
      current = `${current} ${word}`;
      continue;
    } else {
      lines.push(current);
      current = word;
    }

    // A word that does not fit a line of its own breaks, and its last part starts the next line
    if (measure(current) > width) {
      const parts = breakWord(current, width, measure);
      lines.push(...parts.slice(0, -1));
      current = parts.at(-1) ?? '';
      broken = true;
    }
  }

  lines.push(current ?? '');
  return {
    lines,
    broken,
  };
}

/** Splits a word into parts no wider than width, each with at least one character. */
function breakWord(word: string, width: number, measure: TextMeasure): string[] {
  const characters = Array.from(word);
  const parts: string[] = [];
  let start = 0;
  while (start < characters.length) {
    let end = start + 1;
    while (end < characters.length && measure(characters.slice(start, end + 1).join('')) <= width) {
      end++;
    }
    parts.push(characters.slice(start, end).join(''));
    start = end;
  }
  return parts;
}
