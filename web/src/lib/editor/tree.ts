import { newElementId, type EditorElement } from '@/lib/editor/elements';

/**
 * Works on the elements of an editor as a tree in stacking order, the last element of a list on top,
 * where a group holds further elements. The functions only know the IDs and the children of the elements,
 * which the editor reads through childrenOf, so they serve every kind of element.
 */

/** Returns the children of a group, or undefined for an element that is no group. */
export type ChildrenOf<T> = (element: T) => T[] | undefined;

/** Where an element sits in the tree. */
export type ElementLocation<T> = {
  element: T;
  // The list the element is part of, the top level or the children of its group
  siblings: T[];
  index: number;
  // The groups from the top level down to the one that holds the element
  ancestors: T[];
};

/** A move of elements within their list. */
export type StackStep = 'forward' | 'backward' | 'front' | 'back';

/** Returns where the element with the given ID sits, or null if no element has it. */
export function locateElement<T extends EditorElement>(
  elements: T[],
  id: string,
  childrenOf: ChildrenOf<T>,
  ancestors: T[] = [],
): ElementLocation<T> | null {
  for (const [index, element] of elements.entries()) {
    if (element.id === id) {
      return {
        element,
        siblings: elements,
        index,
        ancestors,
      };
    }
    const children = childrenOf(element);
    if (!children) continue;
    const found = locateElement(children, id, childrenOf, [...ancestors, element]);
    if (found) return found;
  }
  return null;
}

/** Calls visit for every element and the elements of its groups, a group before its children, in stacking order. */
export function walkElements<T extends EditorElement>(
  elements: T[],
  childrenOf: ChildrenOf<T>,
  visit: (element: T, ancestors: T[]) => void,
  ancestors: T[] = [],
): void {
  for (const element of elements) {
    visit(element, ancestors);
    const children = childrenOf(element);
    if (children) walkElements(children, childrenOf, visit, [...ancestors, element]);
  }
}

/** Returns the element and every element in its groups, the element first. */
export function elementWithDescendants<T extends EditorElement>(
  element: T,
  childrenOf: ChildrenOf<T>,
): T[] {
  const result = [element];
  walkElements(childrenOf(element) ?? [], childrenOf, (descendant) => result.push(descendant));
  return result;
}

/**
 * Returns a deep copy of an element with new IDs for it and the elements of its groups,
 * unlocked, so a copy can move away from its original. A reactive element has to be passed raw.
 */
export function copyElement<T extends EditorElement & { locked: boolean }>(
  element: T,
  childrenOf: ChildrenOf<T>,
): T {
  const copy = structuredClone(element);
  walkElements([copy], childrenOf, (descendant) => {
    descendant.id = newElementId();
  });
  copy.locked = false;
  return copy;
}

/** Removes the elements with the given IDs and every group that no element remains in, in place. */
export function removeElements<T extends EditorElement>(
  elements: T[],
  ids: ReadonlySet<string>,
  childrenOf: ChildrenOf<T>,
): void {
  for (let index = elements.length - 1; index >= 0; index--) {
    const element = elements[index]!;
    if (ids.has(element.id)) {
      elements.splice(index, 1);
      continue;
    }
    const children = childrenOf(element);
    if (!children) continue;
    removeElements(children, ids, childrenOf);
    if (children.length === 0) elements.splice(index, 1);
  }
}

/**
 * Moves the elements with the given IDs within siblings one place up or down the stack, or to its top or bottom,
 * in place, keeping their order among each other. An element already at the end stops there.
 */
export function restackElements(
  siblings: EditorElement[],
  ids: ReadonlySet<string>,
  step: StackStep,
): void {
  const moved = siblings.filter((element) => ids.has(element.id));
  if (moved.length === 0) return;

  if (step === 'front' || step === 'back') {
    const rest = siblings.filter((element) => !ids.has(element.id));
    siblings.splice(
      0,
      siblings.length,
      ...(step === 'front' ? [...rest, ...moved] : [...moved, ...rest]),
    );
    return;
  }

  // Each element swaps with its neighbor in the direction of the step, the one nearest the end first,
  // so a moved element never jumps over another moved one.
  const forward = step === 'forward';
  const indices = siblings.flatMap((element, index) => (ids.has(element.id) ? [index] : []));
  if (forward) indices.reverse();
  for (const index of indices) {
    const target = forward ? index + 1 : index - 1;
    const neighbor = siblings[target];
    if (neighbor === undefined || ids.has(neighbor.id)) continue;
    siblings[target] = siblings[index]!;
    siblings[index] = neighbor;
  }
}

/**
 * Puts the elements with the given IDs into a group that createGroup builds from them, in place,
 * at the place of the topmost of them. The elements have to share one list, otherwise nothing changes
 * and null is returned.
 */
export function groupElements<T extends EditorElement>(
  elements: T[],
  ids: ReadonlySet<string>,
  childrenOf: ChildrenOf<T>,
  createGroup: (children: T[]) => T,
): T | null {
  const locations = [...ids].map((id) => locateElement(elements, id, childrenOf));
  const first = locations[0];
  if (!first || locations.some((location) => location?.siblings !== first.siblings)) return null;

  const siblings = first.siblings;
  const children = siblings.filter((element) => ids.has(element.id));
  const topIndex = Math.max(...locations.map((location) => location!.index));
  const group = createGroup(children);
  siblings.splice(topIndex + 1, 0, group);
  for (let index = siblings.length - 1; index >= 0; index--) {
    if (ids.has(siblings[index]!.id)) siblings.splice(index, 1);
  }
  return group;
}

/** Replaces the group with the given ID by its children at its place, in place, and returns them. */
export function ungroupElement<T extends EditorElement>(
  elements: T[],
  id: string,
  childrenOf: ChildrenOf<T>,
): T[] {
  const location = locateElement(elements, id, childrenOf);
  const children = location ? childrenOf(location.element) : undefined;
  if (!location || !children) return [];

  location.siblings.splice(location.index, 1, ...children);
  return children;
}
