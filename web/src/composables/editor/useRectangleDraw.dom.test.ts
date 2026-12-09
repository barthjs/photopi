import { afterEach, describe, expect, it, vi } from 'vitest';

import { useRectangleDraw } from '@/composables/editor/useRectangleDraw';
import type { Bounds, Point } from '@/lib/editor/geometry';
import { pointer } from '@/test/pointer';
import { withSetup } from '@/test/withSetup';

describe('useRectangleDraw', () => {
  let unmount = () => {};

  afterEach(() => {
    window.dispatchEvent(pointer('pointerup'));
    unmount();
  });

  /** Creates the drawing with client pixels as content units. */
  function mount() {
    const onDraw = vi.fn<(bounds: Bounds | null, start: Point) => void>();
    const mounted = withSetup(() =>
      useRectangleDraw({
        toContent: (clientX, clientY) => ({
          x: clientX,
          y: clientY,
        }),
        onDraw,
      }),
    );
    unmount = mounted.unmount;
    return {
      draw: mounted.result,
      onDraw,
    };
  }

  describe('startDraw', () => {
    it('draws the rectangle between the press and the pointer', () => {
      const { draw, onDraw } = mount();

      draw.startDraw(
        pointer('pointerdown', {
          clientX: 30,
          clientY: 40,
        }),
      );
      window.dispatchEvent(
        pointer('pointermove', {
          clientX: 10,
          clientY: 60,
        }),
      );
      const during = draw.drawing.value;
      window.dispatchEvent(pointer('pointerup'));

      const drawn = {
        minX: 10,
        maxX: 30,
        minY: 40,
        maxY: 60,
      };
      expect(during).toEqual(drawn);
      expect(onDraw).toHaveBeenCalledWith(drawn, {
        x: 30,
        y: 40,
      });
      expect(draw.drawing.value).toBeNull();
    });

    it('reports a press that hardly moves as a click', () => {
      const { draw, onDraw } = mount();

      draw.startDraw(
        pointer('pointerdown', {
          clientX: 30,
          clientY: 40,
        }),
      );
      window.dispatchEvent(
        pointer('pointermove', {
          clientX: 32,
          clientY: 41,
        }),
      );
      window.dispatchEvent(pointer('pointerup'));

      expect(onDraw).toHaveBeenCalledWith(null, {
        x: 30,
        y: 40,
      });
    });
  });
});
