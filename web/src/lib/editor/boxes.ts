import type { EditorElement } from '@/lib/editor/elements';
import { elementWithDescendants, type ChildrenOf } from '@/lib/editor/tree';
import {
  clamp,
  mapPointBetween,
  rotatedBounds,
  unionBounds,
  type Bounds,
  type Size,
} from '@/lib/editor/geometry';

/**
 * The box of an element as fractions of the content: its left and top edge, its width and its height,
 * and for an element that turns the clockwise rotation in degrees around its center.
 */
export type EditorBox = {
  x: number;
  y: number;
  w: number;
  h: number;
  rotationDeg?: number;
};

/** An element with a box. A group spans the boxes of its children instead of its own. */
export type BoxElement = EditorElement & EditorBox;

/** Returns where a box lies on the content before its rotation, in units of the content. */
export function boxBounds(box: EditorBox, content: Size): Bounds {
  return {
    minX: box.x * content.width,
    maxX: (box.x + box.w) * content.width,
    minY: box.y * content.height,
    maxY: (box.y + box.h) * content.height,
  };
}

/**
 * Returns the space an element takes on the content in its units, its turned box
 * or the bounds of the children of a group, which snapping, the marquee, and aligning work with.
 */
export function elementBounds<T extends BoxElement>(
  element: T,
  childrenOf: ChildrenOf<T>,
  content: Size,
): Bounds {
  const children = childrenOf(element);
  if (children) {
    return (
      unionBounds(children.map((child) => elementBounds(child, childrenOf, content))) ??
      boxBounds(element, content)
    );
  }
  return rotatedBounds(boxBounds(element, content), element.rotationDeg ?? 0);
}

/** A frame on the content: bounds in units of the content, turned clockwise around their center. */
export type EditorFrame = {
  bounds: Bounds;
  rotationDeg: number;
};

/** Returns the frame that marks an element: its box as it lies turned, or the bounds of the children of a group. */
export function elementFrame<T extends BoxElement>(
  element: T,
  childrenOf: ChildrenOf<T>,
  content: Size,
): EditorFrame {
  if (childrenOf(element) === undefined && isTurned(element)) {
    return {
      bounds: boxBounds(element, content),
      rotationDeg: element.rotationDeg ?? 0,
    };
  }
  return {
    bounds: elementBounds(element, childrenOf, content),
    rotationDeg: 0,
  };
}

/** Reports whether a box is turned, which makes it resize along its own axes. */
export function isTurned(box: EditorBox): boolean {
  return (box.rotationDeg ?? 0) % 360 !== 0;
}

/** Returns the elements with a box of their own, the element itself or the elements in its groups. */
export function boxElements<T extends BoxElement>(element: T, childrenOf: ChildrenOf<T>): T[] {
  return elementWithDescendants(element, childrenOf).filter(
    (descendant) => childrenOf(descendant) === undefined,
  );
}

/**
 * Returns the bounds of the boxes of elements before their rotation in units of the content,
 * which have to stay on the content, or null without a box. A turned box may reach beyond the content.
 */
export function boxesBounds<T extends BoxElement>(
  elements: T[],
  childrenOf: ChildrenOf<T>,
  content: Size,
): Bounds | null {
  return unionBounds(
    elements
      .flatMap((element) => boxElements(element, childrenOf))
      .map((element) => boxBounds(element, content)),
  );
}

/** Moves an element, or the elements of a group, by a distance in units of the content. */
export function moveElement<T extends BoxElement>(
  element: T,
  childrenOf: ChildrenOf<T>,
  dx: number,
  dy: number,
  content: Size,
): void {
  for (const box of boxElements(element, childrenOf)) {
    box.x += dx / content.width;
    box.y += dy / content.height;
  }
}

/**
 * Moves and scales the boxes of an element, or of the elements of a group, so what lay in from lies in to,
 * both in units of the content. Each box keeps its rotation and stays on the content with at least minSizeFraction.
 */
export function fitElement<T extends BoxElement>(
  element: T,
  childrenOf: ChildrenOf<T>,
  from: Bounds,
  to: Bounds,
  content: Size,
  minSizeFraction: number,
): void {
  for (const box of boxElements(element, childrenOf)) {
    const bounds = boxBounds(box, content);
    const start = mapPointBetween(
      {
        x: bounds.minX,
        y: bounds.minY,
      },
      from,
      to,
    );
    const end = mapPointBetween(
      {
        x: bounds.maxX,
        y: bounds.maxY,
      },
      from,
      to,
    );
    box.w = clamp((end.x - start.x) / content.width, minSizeFraction, 1);
    box.h = clamp((end.y - start.y) / content.height, minSizeFraction, 1);
    box.x = clamp(start.x / content.width, 0, 1 - box.w);
    box.y = clamp(start.y / content.height, 0, 1 - box.h);
  }
}

/**
 * Rounds the position and size of a box to whole units of the content, keeping it on the content
 * with at least minSizeFraction. A drag moves in fractions for smooth motion, so the box is rounded once it ends.
 */
export function roundBox(box: EditorBox, content: Size, minSizeFraction: number): void {
  const { width, height } = content;
  box.w = clamp(Math.round(box.w * width) / width, minSizeFraction, 1 - box.x);
  box.h = clamp(Math.round(box.h * height) / height, minSizeFraction, 1 - box.y);
  box.x = clamp(Math.round(box.x * width) / width, 0, 1 - box.w);
  box.y = clamp(Math.round(box.y * height) / height, 0, 1 - box.h);
}
