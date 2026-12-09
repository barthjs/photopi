import { ref } from 'vue';

import { usePointerDrag } from '@/composables/editor/usePointerDrag';
import { pointsBounds, type Bounds, type Point } from '@/lib/editor/geometry';

export type RectangleDrawOptions = {
  // Converts a position in the browser window into content units
  toContent: (clientX: number, clientY: number) => Point;
  // Receives the drawn rectangle in content units, or null for a click without a drag
  onDraw: (bounds: Bounds | null, start: Point) => void;
};

// How far in screen pixels the pointer has to move before a press draws instead of clicks
const DRAW_THRESHOLD_PX = 4;

/**
 * Draws a rectangle on the canvas with the pointer, as the tools that create items do,
 * and shows it while the pointer moves. A press that hardly moves counts as a click.
 */
export function useRectangleDraw(options: RectangleDrawOptions) {
  // The rectangle while it is drawn, in content units
  const drawing = ref<Bounds | null>(null);
  let start: Point = {
    x: 0,
    y: 0,
  };

  const drag = usePointerDrag(
    {
      onMove: (_dx, _dy, event) => {
        drawing.value = pointsBounds([start, options.toContent(event.clientX, event.clientY)]);
      },
      onEnd: (_event, moved) => {
        const bounds = moved ? drawing.value : null;
        drawing.value = null;
        options.onDraw(bounds, start);
      },
    },
    {
      threshold: DRAW_THRESHOLD_PX,
    },
  );

  /** Starts drawing at the pressed point. */
  function startDraw(event: PointerEvent): void {
    event.preventDefault();
    start = options.toContent(event.clientX, event.clientY);
    drag.start(event);
  }

  return {
    drawing,
    startDraw,
  };
}
