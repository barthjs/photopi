/** What a layout element draws. */
export type LayoutElementKind = 'slot' | 'group';

export type LayoutPaperRequest = {
  widthMM: number;
  heightMM: number;
  // A guide in the editor for the edge a printer may cut or leave white, printing ignores it
  safeMarginMM: number;
};

export type LayoutSlotRequest = {
  // Numbers the photos of a run from 1 over all pages, without gaps
  photoIndex: number;
};

export type LayoutGroupRequest = {
  children: LayoutElementRequest[];
};

/**
 * One element of a page, whose box is a fraction of the page. Exactly the data of its kind is set,
 * and a group has no box of its own, since it spans its children.
 */
export type LayoutElementRequest = {
  id: string;
  kind: LayoutElementKind;
  name: string;
  x: number;
  y: number;
  w: number;
  h: number;
  // Keeps the element in place in the editor, printing ignores it
  locked: boolean;
  slot?: LayoutSlotRequest;
  group?: LayoutGroupRequest;
};

/** Holds the elements of one printed page in stacking order, the last one on top. */
export type LayoutPageRequest = {
  elements: LayoutElementRequest[];
};

export type LayoutSaveRequest = {
  name: string;
  description: string | null;
  paper: LayoutPaperRequest;
  pages: LayoutPageRequest[];
};

export type LayoutResponse = {
  name: string;
  description: string | null;
  paperWidthMM: number;
  paperHeightMM: number;
  // The number of slots on all pages together
  slots: number;
  pages: number;
  // The layout the print settings use, which can be neither deleted nor renamed
  inUse: boolean;
};

export type LayoutPaperResponse = LayoutPaperRequest;

export type LayoutElementResponse = LayoutElementRequest;

export type LayoutPageResponse = LayoutPageRequest;

/** One layout with its pages and elements, as the editor loads and saves it. */
export type LayoutDetailResponse = {
  name: string;
  description: string | null;
  paper: LayoutPaperResponse;
  pages: LayoutPageResponse[];
};
