import type {
  LayoutDetailResponse,
  LayoutElementKind,
  LayoutElementRequest,
  LayoutPaperRequest,
} from '@/api/types/layout';
import { newElementId } from '@/lib/editor/elements';
import { walkElements } from '@/lib/editor/tree';
import type { ElementKind } from '@/lib/editor/kinds';
import { gridCells } from '@/lib/editor/placement';
import { changeNumber, nextNumber, renumber, type Sequence } from '@/lib/editor/sequence';

/**
 * The kinds of elements of a layout. A slot does not turn, since it would have to turn its photo,
 * and a group neither, since it spans its children. A page needs a slot.
 * The server takes at most 50 elements per page and per group. Every element holds a slot,
 * so at most 50 slots per page keep each of these lists within it.
 */
export const LAYOUT_KINDS: Record<LayoutElementKind, ElementKind> = {
  slot: {
    shape: 'box',
    transforms: ['resize'],
    groupable: true,
    count: {
      min: 1,
      max: 50,
      per: 'page',
    },
    icon: 'i-lucide-image',
  },
  group: {
    shape: 'box',
    transforms: ['resize'],
    groupable: true,
    icon: 'i-lucide-group',
  },
};

/** The photo numbers of the slots, which run from 1 over all pages of a layout. */
export const PHOTO_SEQUENCE: Sequence<LayoutElementRequest> = {
  get: (element) => element.slot?.photoIndex ?? 0,
  set: (element, number) => {
    if (element.slot) element.slot.photoIndex = number;
  },
};

/**
 * Returns how an element is named in the layer list and the panels: its own name, or else by the number of its photo
 * or its kind. translate looks up the texts of the interface.
 */
export function elementLabel(
  element: LayoutElementRequest,
  translate: (key: string, params?: Record<string, unknown>) => string,
): string {
  if (element.name) return element.name;
  if (element.slot) {
    return translate('pages.editor.slotLabel', {
      n: element.slot.photoIndex,
    });
  }
  return translate('pages.editor.kind.group');
}

/** Returns the children of a group, the way the tree functions of the editor read them. */
export function layoutChildren(element: LayoutElementRequest): LayoutElementRequest[] | undefined {
  return element.group?.children;
}

/** Returns every slot of every page of a layout, including the ones in groups, page by page in stacking order. */
export function layoutSlots(layout: Pick<LayoutDetailResponse, 'pages'>): LayoutElementRequest[] {
  const slots: LayoutElementRequest[] = [];
  for (const page of layout.pages) {
    walkElements(page.elements, layoutChildren, (element) => {
      if (element.slot) slots.push(element);
    });
  }
  return slots;
}

/** Returns the number the next slot shows, one above the highest number of the layout. */
export function nextPhotoIndex(layout: Pick<LayoutDetailResponse, 'pages'>): number {
  return nextNumber(layoutSlots(layout), PHOTO_SEQUENCE);
}

/**
 * Numbers the slots of a layout from 1 without gaps, in place, keeping their order by number,
 * which the server requires after a slot was removed or a page left.
 */
export function renumberSlots(layout: Pick<LayoutDetailResponse, 'pages'>): void {
  renumber(layoutSlots(layout), PHOTO_SEQUENCE);
}

/**
 * Gives a slot another number and the slot that had the number the old one,
 * so the numbers stay without gaps. Numbers outside the range of the layout are left alone.
 */
export function setPhotoIndex(
  layout: Pick<LayoutDetailResponse, 'pages'>,
  slot: LayoutElementRequest,
  photoIndex: number,
): void {
  if (!slot.slot) return;
  changeNumber(layoutSlots(layout), PHOTO_SEQUENCE, slot, photoIndex);
}

/** Returns a new slot for the photo with the given number. */
export function newSlotElement(photoIndex: number): LayoutElementRequest {
  return {
    ...newBox('slot', 0.1, 0.1, 0.3, 0.3),
    slot: {
      photoIndex,
    },
  };
}

/** The free edge around and between the slots of a new layout, used where the safe margin is smaller. */
const NEW_SLOTS_MARGIN_MM = 5;
const NEW_SLOTS_GAP_MM = 5;

/**
 * Returns count slots for the photos from firstPhotoIndex on, in rows and columns of one size
 * that fill the paper within its safe margin, so a new layout starts with an even grid.
 */
export function gridSlots(
  count: number,
  paper: LayoutPaperRequest,
  firstPhotoIndex = 1,
): LayoutElementRequest[] {
  const margin = Math.max(NEW_SLOTS_MARGIN_MM, paper.safeMarginMM);
  const area = {
    minX: margin,
    minY: margin,
    maxX: paper.widthMM - margin,
    maxY: paper.heightMM - margin,
  };
  return gridCells(count, area, NEW_SLOTS_GAP_MM).map((cell, index) => ({
    ...newSlotElement(firstPhotoIndex + index),
    x: cell.minX / paper.widthMM,
    y: cell.minY / paper.heightMM,
    w: (cell.maxX - cell.minX) / paper.widthMM,
    h: (cell.maxY - cell.minY) / paper.heightMM,
  }));
}

/** Returns a new group of children, which has no box of its own. */
export function newGroupElement(children: LayoutElementRequest[]): LayoutElementRequest {
  return {
    ...newBox('group', 0, 0, 0, 0),
    group: {
      children,
    },
  };
}

/** Returns an element of kind with a new ID and a box, without the data of its kind. */
function newBox(
  kind: LayoutElementKind,
  x: number,
  y: number,
  w: number,
  h: number,
): LayoutElementRequest {
  return {
    id: newElementId(),
    kind,
    name: '',
    x,
    y,
    w,
    h,
    locked: false,
  };
}
