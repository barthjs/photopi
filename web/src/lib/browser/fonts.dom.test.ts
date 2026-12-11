import { afterEach, describe, expect, it, vi } from 'vitest';

import { characterMeasure, loadFontFace, tabularMeasure } from '@/lib/browser/fonts';

describe('loadFontFace', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('loads the file under the family and adds it to the page', async () => {
    const load = vi.fn<() => Promise<void>>(async () => {});
    const created: unknown[][] = [];
    vi.stubGlobal(
      'FontFace',
      class {
        load = load;
        constructor(...args: unknown[]) {
          created.push(args);
        }
      },
    );
    const add = vi.fn<(face: unknown) => void>();
    // The test browser has no font set, so the test gives the document one
    Object.defineProperty(document, 'fonts', {
      value: {
        add,
      },
      configurable: true,
    });

    await loadFontFace('brand', '/fonts/brand.ttf');

    expect(created).toEqual([['brand', 'url("/fonts/brand.ttf")']]);
    expect(load).toHaveBeenCalledOnce();
    expect(add).toHaveBeenCalledOnce();
  });
});

describe('characterMeasure', () => {
  afterEach(() => vi.restoreAllMocks());

  it('sums the advances of single characters at a font size of 1', () => {
    const measureText = vi.fn<(text: string) => { width: number }>((text: string) => ({
      width: text === 'W' ? 90 : 50,
    }));
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue({
      font: '',
      measureText,
    } as unknown as CanvasRenderingContext2D);

    const measure = characterMeasure('brand');

    expect(measure?.('WaW')).toBeCloseTo(2.3);
    expect(measureText).toHaveBeenCalledTimes(2);
  });

  it('returns null without a canvas', () => {
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null);

    expect(characterMeasure('brand')).toBeNull();
  });
});

describe('tabularMeasure', () => {
  afterEach(() => vi.restoreAllMocks());

  it('measures figures at equal width in the page and every other character with the given measure', () => {
    const styles: string[] = [];
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
      this: HTMLElement,
    ) {
      styles.push(this.style.fontVariantNumeric);
      return new DOMRect(0, 0, 60, 100);
    });
    const measure = vi.fn<(text: string) => number>((text: string) => text.length * 0.5);

    const tabular = tabularMeasure('brand', measure);

    expect(tabular('a100:')).toBeCloseTo(2.8);
    expect(measure).toHaveBeenCalledExactlyOnceWith('a:');
    expect(styles).toEqual(['tabular-nums', 'tabular-nums']);
  });
});
