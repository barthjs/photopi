import { onUnmounted } from 'vue';
import { useEventListener } from '@vueuse/core';

export type PointerDragHandlers = {
  onStart?: (event: PointerEvent) => void;
  onMove: (deltaX: number, deltaY: number, event: PointerEvent) => void;
  // Receives whether the pointer moved far enough to count as a drag, which a click does not
  onEnd?: (event: PointerEvent, moved: boolean) => void;
};

export type PointerDragOptions = {
  // How far the pointer has to move in client pixels before onMove reports, so the jitter of a click moves nothing
  threshold?: number;
};

/**
 * Reports the movement of the captured pointer in client pixels relative to where start was called,
 * once it moved beyond the threshold.
 */
export function usePointerDrag(handlers: PointerDragHandlers, options: PointerDragOptions = {}) {
  let active = false;
  let moved = false;
  let startClientX = 0;
  let startClientY = 0;
  let pointerId: number | null = null;
  let captureTarget: Element | null = null;
  // Removes the window listeners of the running gesture. They are only registered while dragging.
  let removeListeners: (() => void) | null = null;

  /** Reports the distance from the start of the gesture. */
  function onPointerMove(event: PointerEvent): void {
    if (!active) return;
    const deltaX = event.clientX - startClientX;
    const deltaY = event.clientY - startClientY;
    if (!moved && Math.hypot(deltaX, deltaY) < (options.threshold ?? 0)) return;
    moved = true;
    handlers.onMove(deltaX, deltaY, event);
  }

  /** Removes the window listeners of the running gesture. */
  function stopListening(): void {
    removeListeners?.();
    removeListeners = null;
  }

  /** Ends the gesture and releases the pointer. */
  function stop(event: PointerEvent): void {
    if (!active) return;
    active = false;
    if (captureTarget && pointerId !== null && captureTarget.hasPointerCapture(pointerId)) {
      captureTarget.releasePointerCapture(pointerId);
    }
    stopListening();
    handlers.onEnd?.(event, moved);
  }

  /** Begins a gesture at the position of the event. */
  function start(event: PointerEvent): void {
    active = true;
    moved = false;
    startClientX = event.clientX;
    startClientY = event.clientY;
    pointerId = event.pointerId;
    captureTarget = event.currentTarget instanceof Element ? event.currentTarget : null;
    captureTarget?.setPointerCapture(pointerId);

    stopListening();
    const removeMove = useEventListener(window, 'pointermove', onPointerMove);
    const removeEnd = useEventListener(window, ['pointerup', 'pointercancel'], stop);
    removeListeners = () => {
      removeMove();
      removeEnd();
    };

    handlers.onStart?.(event);
  }

  onUnmounted(stopListening);

  return {
    start,
  };
}
