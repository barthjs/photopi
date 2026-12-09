import { describe, expect, it, vi } from 'vitest';

import { useAlignMenuItems } from '@/composables/editor/useAlignMenuItems';

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key,
  }),
}));

describe('useAlignMenuItems', () => {
  describe('alignMenuItems', () => {
    it('aligns at the chosen edge and distributes along the chosen axis', () => {
      const onAlign = vi.fn<(edge: string) => void>();
      const onDistribute = vi.fn<(axis: string) => void>();
      const { alignMenuItems } = useAlignMenuItems();

      const items = alignMenuItems(3, onAlign, onDistribute).flat();
      items[0]?.onSelect?.(new Event('select'));
      items.at(-1)?.onSelect?.(new Event('select'));

      expect(items).toHaveLength(8);
      expect(onAlign).toHaveBeenCalledWith('left');
      expect(onDistribute).toHaveBeenCalledWith('y');
    });

    it('disables what the number of items cannot do', () => {
      const { alignMenuItems } = useAlignMenuItems();

      const none = alignMenuItems(0, vi.fn<() => void>(), vi.fn<() => void>()).flat();
      const two = alignMenuItems(2, vi.fn<() => void>(), vi.fn<() => void>()).flat();

      expect(none.every((item) => item.disabled)).toBe(true);
      expect(two.slice(0, 6).some((item) => item.disabled)).toBe(false);
      expect(two.slice(6).every((item) => item.disabled)).toBe(true);
    });
  });
});
