/**
 * Describes the kinds of elements a project brings along. All kinds share only their place on the canvas,
 * and the definition of a kind says how the editor may change it, which the editor asks instead of the kind itself.
 */

/** The geometry of an element: a box that may turn, or a quad of four free corners. */
export type ElementShape = 'box' | 'quad';

/**
 * A change the editor offers for an element. Moving is always allowed,
 * distort drags each corner on its own and needs a quad.
 */
export type ElementTransform = 'resize' | 'rotate' | 'distort';

/** Where the editor counts the elements of a kind or numbers them. */
export type ElementRange = 'page' | 'document';

/** The number of elements of a kind the editor keeps, either bound left out for no limit. */
export type ElementCount = {
  min?: number;
  max?: number;
  per: ElementRange;
};

/** The definition of a kind of element. */
export type ElementKind = {
  shape: ElementShape;
  transforms: readonly ElementTransform[];
  // Whether an element of the kind may be part of a group
  groupable: boolean;
  count?: ElementCount;
  // The Lucide icon of the kind in the layer list, the panels, and the tool column
  icon: string;
};

/** Reports whether the editor offers a change for an element of kind. */
export function allowsTransform(kind: ElementKind, transform: ElementTransform): boolean {
  return kind.transforms.includes(transform);
}

/** Reports whether added further elements of kind, one by default, fit next to count existing ones. */
export function canAddElement(kind: ElementKind, count: number, added = 1): boolean {
  return kind.count?.max === undefined || count + added <= kind.count.max;
}

/** Reports whether one of count existing elements of kind can go. */
export function canRemoveElement(kind: ElementKind, count: number): boolean {
  return kind.count?.min === undefined || count > kind.count.min;
}
