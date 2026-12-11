import { faker } from '@faker-js/faker';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { useFontFaces } from '@/composables/editor/useFontFaces';

const mocks = vi.hoisted(() => ({
  loadFontFace: vi.fn<(family: string, url: string) => Promise<void>>(async () => {}),
  characterMeasure: vi.fn<() => (text: string) => number>(() => (text: string) => text.length),
}));

vi.mock('@/lib/browser/fonts', () => ({
  loadFontFace: mocks.loadFontFace,
  characterMeasure: mocks.characterMeasure,
}));

describe('useFontFaces', () => {
  const name = `${faker.lorem.word()}.ttf`;

  beforeEach(() => {
    vi.clearAllMocks();
  });

  /** Creates the font faces with the files under /fonts/. */
  function create() {
    return useFontFaces((font) => `/fonts/${font}`);
  }

  describe('familyOf', () => {
    it('gives every font a family name of its own that stays the same', () => {
      const faces = create();

      const first = faces.familyOf('a.ttf');

      expect(faces.familyOf('b.ttf')).not.toBe(first);
      expect(faces.familyOf('a.ttf')).toBe(first);
    });
  });

  describe('ensureFont', () => {
    it('loads a font once, after which its measure is ready', async () => {
      const faces = create();
      expect(faces.measureOf(name)).toBeNull();

      await faces.ensureFont(name);
      await faces.ensureFont(name);

      expect(mocks.loadFontFace).toHaveBeenCalledExactlyOnceWith(
        faces.familyOf(name),
        `/fonts/${name}`,
      );
      expect(faces.measureOf(name)?.('abc')).toBe(3);
    });

    it('keeps no measure for a font that cannot load', async () => {
      const faces = create();
      mocks.loadFontFace.mockRejectedValueOnce(new Error('broken'));

      await faces.ensureFont(name);

      expect(faces.measureOf(name)).toBeNull();
    });
  });
});
