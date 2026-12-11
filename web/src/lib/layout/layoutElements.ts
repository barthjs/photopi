import type {
  LayoutDetailResponse,
  LayoutElementKind,
  LayoutElementRequest,
  LayoutPaperRequest,
  LayoutTextRequest,
} from '@/api/types/layout';
import { newElementId } from '@/lib/editor/elements';
import { allowsTransform, type ElementKind } from '@/lib/editor/kinds';
import { gridCells } from '@/lib/editor/placement';
import { changeNumber, nextNumber, renumber, type Sequence } from '@/lib/editor/sequence';
import type { TextPlaceholder } from '@/lib/editor/texts';
import { walkElements } from '@/lib/editor/tree';

/** The placeholders the server fills in a text when printing, in the order the editor offers them. */
export const LAYOUT_PLACEHOLDERS = ['eventName', 'date', 'time', 'page', 'pages'] as const;

/**
 * The kinds of elements of a layout. A slot does not turn, since it would have to turn its photo,
 * and a group neither, since it spans its children. A page needs a slot.
 * At most 50 slots per page keep the photo numbers of the ten pages of a layout within the 500 the server takes.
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
  text: {
    shape: 'box',
    transforms: ['resize', 'rotate'],
    groupable: true,
    icon: 'i-lucide-type',
  },
  image: {
    shape: 'box',
    transforms: ['resize', 'rotate'],
    groupable: true,
    icon: 'i-lucide-file-image',
  },
  group: {
    shape: 'box',
    transforms: ['resize'],
    groupable: true,
    icon: 'i-lucide-group',
  },
};

/** Reports whether a value names a kind of element. */
export function isLayoutKind(value: string): value is LayoutElementKind {
  return Object.hasOwn(LAYOUT_KINDS, value);
}

/** The photo numbers of the slots, which run from 1 over all pages of a layout. */
export const PHOTO_SEQUENCE: Sequence<LayoutElementRequest> = {
  get: (element) => element.slot?.photoIndex ?? 0,
  set: (element, number) => {
    if (element.slot) element.slot.photoIndex = number;
  },
};

/**
 * The event name, the time, the page, and the number of pages the placeholders of a text show in the editor.
 * Without an event name, its placeholder shows its label.
 */
export type PlaceholderSamples = {
  eventName: string;
  now: Date;
  page: number;
  pages: number;
};

/**
 * Returns the placeholders of the texts of a layout with their labels and the values the editor shows for them,
 * the date and the time in the format of the print. translate looks up the texts of the interface.
 */
export function layoutPlaceholders(
  samples: PlaceholderSamples,
  translate: (key: string) => string,
): TextPlaceholder[] {
  const { now } = samples;
  const values: Record<(typeof LAYOUT_PLACEHOLDERS)[number], string> = {
    eventName: samples.eventName || translate('pages.editor.placeholders.eventName'),
    date: `${pad(now.getDate())}.${pad(now.getMonth() + 1)}.${now.getFullYear()}`,
    time: `${pad(now.getHours())}:${pad(now.getMinutes())}`,
    page: String(samples.page),
    pages: String(samples.pages),
  };
  return LAYOUT_PLACEHOLDERS.map((name) => ({
    token: `{{${name}}}`,
    label: translate(`pages.editor.placeholders.${name}`),
    sample: values[name],
  }));
}

/** Returns a number with two digits, as the date and the time of the print show it. */
function pad(value: number): string {
  return String(value).padStart(2, '0');
}

// The characters of a template a text without a name is labeled with
const TEXT_LABEL_LENGTH = 30;

/**
 * Returns how an element is named in the layer list and the panels: its own name, or else by the number of its photo,
 * the start of its text with fill filling its placeholders, its image, or its kind.
 * translate looks up the texts of the interface.
 */
export function elementLabel(
  element: LayoutElementRequest,
  translate: (key: string, params?: Record<string, unknown>) => string,
  fill: (template: string) => string = (template) => template,
): string {
  if (element.name) return element.name;
  if (element.slot) {
    return translate('pages.editor.slotLabel', {
      n: element.slot.photoIndex,
    });
  }
  if (element.text) {
    const start = fill(element.text.template)
      .replace(/\s+/g, ' ')
      .trim()
      .slice(0, TEXT_LABEL_LENGTH);
    return start || translate('pages.editor.kind.text');
  }
  if (element.image) return element.image.asset;
  return translate('pages.editor.kind.group');
}

/** Returns the children of a group, the way the tree functions of the editor read them. */
export function layoutChildren(element: LayoutElementRequest): LayoutElementRequest[] | undefined {
  return element.group?.children;
}

/** Reports whether an element turns with the handle of the selection frame and the rotation field. */
export function isRotatable(element: LayoutElementRequest): boolean {
  return allowsTransform(LAYOUT_KINDS[element.kind], 'rotate');
}

/** Reports whether an element is a slot or a group that holds one, which the master cannot hold. */
export function holdsSlot(element: LayoutElementRequest): boolean {
  let found = false;
  walkElements([element], layoutChildren, (descendant) => {
    if (descendant.slot) found = true;
  });
  return found;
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

/** Returns a new text with the event name near the bottom of the page in a font of the font list. */
export function newTextElement(font: string): LayoutElementRequest {
  return {
    ...newBox('text', 0.1, 0.85, 0.8, 0.1),
    text: newTextData(font),
  };
}

/** Returns the data of a new text in a font of the font list, which fits its box and has no background. */
export function newTextData(font: string): LayoutTextRequest {
  return {
    template: '{{eventName}}',
    font,
    fontSizePt: 14,
    fitToBox: true,
    color: '#000000',
    alignX: 'center',
    alignY: 'middle',
    lineHeight: 1.2,
    background: {
      enabled: false,
      color: '#ffffff',
      opacity: 0.75,
    },
  };
}

/**
 * Returns a new image of an asset centered on the page, a third of the page wide and as high as the shape
 * of the asset needs. aspect is the width of the asset divided by its height, paperAspect that of the paper.
 */
export function newImageElement(
  asset: string,
  aspect: number,
  paperAspect: number,
): LayoutElementRequest {
  const w = 1 / 3;
  const h = Math.min(1, (w * paperAspect) / aspect);
  return {
    ...newBox('image', (1 - w) / 2, (1 - h) / 2, w, h),
    image: {
      asset,
      fit: 'contain',
      opacity: 1,
    },
  };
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
    rotationDeg: 0,
    locked: false,
  };
}
