import { ref, toRaw, toValue, type MaybeRefOrGetter, type Ref } from 'vue';

import { isAdditiveSelect } from '@/composables/editor/useEditorSelection';
import { usePointerDrag } from '@/composables/editor/usePointerDrag';
import {
  boxElements,
  boxesBounds,
  elementBounds,
  fitElement,
  roundBox,
  type BoxElement,
  type EditorBox,
} from '@/lib/editor/boxes';
import { elementWithDescendants, type ChildrenOf } from '@/lib/editor/tree';
import {
  clampOffset,
  constrainToAxis,
  sizeBounds,
  translateBounds,
  unionBounds,
  type Bounds,
  type Point,
  type Size,
} from '@/lib/editor/geometry';
import {
  axisFeedback,
  boundsTargets,
  mergeTargets,
  noSnap,
  snapMove,
  snapReach,
  snapValue,
  type AxisTargets,
  type MoveTargets,
  type SnapFeedback,
} from '@/lib/editor/snap';
import { fitAxis, resizeAxis } from '@/lib/editor/resize';
import { measureGaps } from '@/lib/editor/spacing';

/** The corner of the selection a resize handle sits on. */
export type BoxCorner = 'nw' | 'ne' | 'sw' | 'se';

/** What a drag of boxes needs to know of the elements of an editor and to change them. */
export type BoxDragModel<T extends BoxElement> = {
  childrenOf: ChildrenOf<T>;
  // The size of the content in its units
  content: () => Size;
  // The smallest width or height of a box, as a fraction of the content
  minSizeFraction: number;
  // The elements the dragged ones snap to and measure their distances to, without the hidden ones
  snapElements: () => T[];
  // The selected elements that can move, which a gesture moves or resizes together
  movable: () => T[];
  // Selects what a press on an element reaches, alone or in addition, and returns its ID, or null for nothing
  press: (id: string, additive: boolean) => string | null;
  isSelected: (id: string) => boolean;
  // Puts copies in place of the selected elements and selects them, for a move with Alt
  duplicate: () => void;
  // The width to height ratio every resize keeps, or null without a locked ratio
  lockedRatio: () => number | null;
  // Set during a gesture, so the shortcuts and the automatic history entry wait
  dragging: Ref<boolean>;
  // Records the change of a gesture as one history entry
  commit: () => void;
};

export type BoxDragOptions = {
  snapping: MaybeRefOrGetter<boolean>;
  // Converts a position in the browser window into units of the content
  toContent: (clientX: number, clientY: number) => Point;
  // The screen pixels per unit of the content, so the snap reach stays the same on screen
  scale: MaybeRefOrGetter<number>;
  // The guides and the lines of the grid the boxes snap to, in units of the content
  guides: () => AxisTargets;
};

// The boxes of the dragged elements at the start of the gesture by their IDs, which every move starts from
type InitialBoxes = Map<string, EditorBox>;

type DragState<T> =
  | {
      mode: 'move';
      elements: T[];
      initialBoxes: InitialBoxes;
      start: Point;
      targets: MoveTargets;
    }
  | {
      mode: 'resize';
      elements: T[];
      corner: BoxCorner;
      initialBoxes: InitialBoxes;
      // The space the elements took together at the start of the gesture in units of the content
      initial: Bounds;
      start: Point;
      targets: MoveTargets;
    };

export type BoxDragMode = DragState<unknown>['mode'];

// How far the pointer has to move in screen pixels before a press drags, so a click only selects
const DRAG_THRESHOLD_PX = 3;

/**
 * Moves the boxes of elements and resizes them from the corners of their bounds with the pointer
 * in units of the content, one history entry per gesture, with snapping that Ctrl or Cmd suspends,
 * Shift keeping an axis or the ratio, and Alt duplicating or resizing from the center.
 * Several elements and a group move and scale together, and the boxes end on whole units of the content.
 */
export function useBoxDrag<T extends BoxElement>(options: BoxDragOptions, model: BoxDragModel<T>) {
  const mode = ref<BoxDragMode | null>(null);
  // What the dragged elements or edges aligned with and their distances, shown on the canvas
  const feedback = ref<SnapFeedback>(noSnap());
  let dragState: DragState<T> | null = null;

  const pointerDrag = usePointerDrag(
    {
      onMove: (_dx, _dy, event) => moveTo(event),
      onEnd: (_event, moved) => finish(moved),
    },
    {
      threshold: DRAG_THRESHOLD_PX,
    },
  );

  /** Collects the lines of the content, of the guides, and of every snap element except the dragged ones. */
  function targetsExcluding(ids: ReadonlySet<string>): MoveTargets {
    const others = model
      .snapElements()
      .filter((element) => !ids.has(element.id))
      .map(boundsOf);
    return {
      axes: mergeTargets(boundsTargets(others, model.content()), options.guides()),
      others,
    };
  }

  /** Returns the snap reach in units of the content, or none while snapping is off or Ctrl or Cmd is held. */
  function snapDistance(event: PointerEvent): number {
    if (!toValue(options.snapping) || event.ctrlKey || event.metaKey) return 0;
    return snapReach(toValue(options.scale));
  }

  /** Applies the distance the pointer traveled since the start of the gesture. */
  function moveTo(event: PointerEvent): void {
    if (!dragState) return;

    const position = options.toContent(event.clientX, event.clientY);
    const offset = {
      x: position.x - dragState.start.x,
      y: position.y - dragState.start.y,
    };
    if (dragState.mode === 'move') {
      moveElements(dragState, event.shiftKey ? constrainToAxis(offset) : offset, event);
      return;
    }
    resizeElements(dragState, offset, event);
  }

  /** Moves the dragged elements from their start by the pointer distance as a group that stops at the border. */
  function moveElements(
    drag: Extract<DragState<T>, { mode: 'move' }>,
    pointerOffset: Point,
    event: PointerEvent,
  ): void {
    restore(drag.initialBoxes);
    const content = model.content();
    const initialBounds = unionBounds(drag.elements.map(boundsOf));
    const initialBoxes = boxesBounds(drag.elements, model.childrenOf, content);
    if (!initialBounds || !initialBoxes) return;

    const snapped = snapMove(
      initialBounds,
      pointerOffset,
      drag.targets,
      snapDistance(event),
      event.shiftKey,
    );
    const offset = clampOffset(initialBoxes, sizeBounds(content), snapped.offset);
    for (const element of drag.elements) {
      for (const box of boxElements(element, model.childrenOf)) {
        box.x += offset.x / content.width;
        box.y += offset.y / content.height;
      }
    }
    feedback.value = {
      ...snapped.feedback,
      gaps: measureGaps(translateBounds(initialBounds, offset), drag.targets.others, content),
    };
  }

  /** Returns the space an element takes in units of the content. */
  function boundsOf(element: T): Bounds {
    return elementBounds(element, model.childrenOf, model.content());
  }

  /**
   * Moves the edges at the dragged corner by the pointer distance, keeping or with Alt mirroring the opposite edges.
   * Several elements and a group scale their boxes together into the new bounds.
   */
  function resizeElements(
    drag: Extract<DragState<T>, { mode: 'resize' }>,
    offset: Point,
    event: PointerEvent,
  ): void {
    // The moving edges align with the lines in reach. With Shift or a locked ratio, the other side follows
    // the side the pointer changed more, and staying on the content wins over the exact ratio.
    const content = model.content();
    const { width, height } = content;
    const initial = drag.initial;
    const west = drag.corner === 'nw' || drag.corner === 'sw';
    const north = drag.corner === 'nw' || drag.corner === 'ne';
    const reach = snapDistance(event);

    const pointerX = (west ? initial.minX : initial.maxX) + offset.x;
    const pointerY = (north ? initial.minY : initial.maxY) + offset.y;
    const snapX = snapValue([pointerX], drag.targets.axes.x, reach);
    const snapY = snapValue([pointerY], drag.targets.axes.y, reach);

    let [minX, maxX] = resizeAxis(
      [initial.minX, initial.maxX],
      pointerX + snapX.delta,
      west,
      event.altKey,
      model.minSizeFraction * width,
      width,
    );
    let [minY, maxY] = resizeAxis(
      [initial.minY, initial.maxY],
      pointerY + snapY.delta,
      north,
      event.altKey,
      model.minSizeFraction * height,
      height,
    );

    const ratio = keptRatio(initial, event.shiftKey);
    if (ratio !== null) {
      const widthChange =
        Math.abs(maxX - minX - (initial.maxX - initial.minX)) / (initial.maxX - initial.minX);
      const heightChange =
        Math.abs(maxY - minY - (initial.maxY - initial.minY)) / (initial.maxY - initial.minY);
      if (widthChange >= heightChange) {
        [minY, maxY] = fitAxis(
          [initial.minY, initial.maxY],
          (maxX - minX) / ratio,
          north,
          event.altKey,
          height,
        );
      } else {
        [minX, maxX] = fitAxis(
          [initial.minX, initial.maxX],
          (maxY - minY) * ratio,
          west,
          event.altKey,
          width,
        );
      }
    }

    const target = {
      minX,
      maxX,
      minY,
      maxY,
    };
    const [single] = drag.elements;
    if (drag.elements.length === 1 && single && model.childrenOf(single) === undefined) {
      single.x = minX / width;
      single.y = minY / height;
      single.w = (maxX - minX) / width;
      single.h = (maxY - minY) / height;
    } else {
      restore(drag.initialBoxes);
      for (const element of drag.elements) {
        fitElement(element, model.childrenOf, initial, target, content, model.minSizeFraction);
      }
    }
    feedback.value = axisFeedback(snapX.line, ratio === null ? snapY.line : null);
  }

  /** Returns the width to height ratio a resize keeps, the locked one or with Shift the starting one. */
  function keptRatio(bounds: Bounds, shift: boolean): number | null {
    const locked = model.lockedRatio();
    if (locked !== null) return locked;
    if (!shift) return null;
    const height = bounds.maxY - bounds.minY;
    return height > 0 ? (bounds.maxX - bounds.minX) / height : null;
  }

  /** Puts the dragged boxes back where the gesture started. */
  function restore(initialBoxes: InitialBoxes): void {
    for (const box of draggedBoxes()) {
      const initial = initialBoxes.get(box.id);
      if (initial) Object.assign(box, initial);
    }
  }

  /** Ends a gesture, puts the dragged boxes on whole units after a drag, and records the change. */
  function finish(moved: boolean): void {
    // A click leaves the boxes as they are
    if (moved && dragState) {
      for (const box of draggedBoxes()) {
        roundBox(box, model.content(), model.minSizeFraction);
      }
    }
    mode.value = null;
    feedback.value = noSnap();
    dragState = null;
    model.dragging.value = false;
    model.commit();
  }

  /**
   * Selects what a press on an element reaches, or toggles it with a modifier, and starts moving the movable selection,
   * or with Alt copies of it, while pressing a selected element keeps the selection.
   */
  function startMove(event: PointerEvent, id: string): void {
    event.preventDefault();

    const target = model.press(id, isAdditiveSelect(event));
    if (target === null || !model.isSelected(target)) return;
    if (event.altKey) model.duplicate();

    const elements = model.movable();
    if (elements.length === 0) return;

    dragState = {
      mode: 'move',
      elements,
      initialBoxes: snapshotBoxes(elements),
      start: options.toContent(event.clientX, event.clientY),
      // The moved elements cannot snap onto themselves
      targets: targetsExcluding(withDescendantIds(elements)),
    };
    start('move', event);
  }

  /** Starts resizing the movable selection from a corner of its bounds. */
  function startResize(event: PointerEvent, corner: BoxCorner): void {
    event.preventDefault();
    const elements = model.movable();
    const initial = boxesBounds(elements, model.childrenOf, model.content());
    if (!initial) return;

    dragState = {
      mode: 'resize',
      elements,
      corner,
      initialBoxes: snapshotBoxes(elements),
      initial,
      start: options.toContent(event.clientX, event.clientY),
      targets: targetsExcluding(withDescendantIds(elements)),
    };
    start('resize', event);
  }

  /** Returns the IDs of elements and of every element in their groups. */
  function withDescendantIds(elements: T[]): Set<string> {
    return new Set(
      elements.flatMap((element) =>
        elementWithDescendants(element, model.childrenOf).map((item) => item.id),
      ),
    );
  }

  /** Returns copies of the boxes of elements and of the elements in their groups, by their IDs. */
  function snapshotBoxes(elements: T[]): InitialBoxes {
    const boxes: InitialBoxes = new Map();
    for (const box of elements.flatMap((element) => boxElements(element, model.childrenOf))) {
      const { x, y, w, h } = toRaw(box);
      boxes.set(box.id, {
        x,
        y,
        w,
        h,
      });
    }
    return boxes;
  }

  /** Returns the boxes the running gesture changes, also those in groups. */
  function draggedBoxes(): T[] {
    return (dragState?.elements ?? []).flatMap((element) => boxElements(element, model.childrenOf));
  }

  /** Begins a gesture, during which the shortcuts and the automatic history checkpoint wait. */
  function start(next: BoxDragMode, event: PointerEvent): void {
    mode.value = next;
    model.dragging.value = true;
    pointerDrag.start(event);
  }

  return {
    mode,
    feedback,
    startMove,
    startResize,
  };
}
