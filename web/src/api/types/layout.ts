/** What a layout element draws. */
export type LayoutElementKind = 'slot' | 'text' | 'image' | 'group';

export type LayoutTextAlignX = 'left' | 'center' | 'right';

export type LayoutTextAlignY = 'top' | 'middle' | 'bottom';

export type LayoutImageFit = 'contain' | 'cover';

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

export type LayoutBackgroundRequest = {
  enabled: boolean;
  color: string;
  opacity: number;
};

export type LayoutTextRequest = {
  template: string;
  font: string;
  fontSizePt: number;
  // Shrinks the font down to 6 pt until the text fits its box
  fitToBox: boolean;
  color: string;
  alignX: LayoutTextAlignX;
  alignY: LayoutTextAlignY;
  // The distance of two baselines as a multiple of the font size
  lineHeight: number;
  background: LayoutBackgroundRequest;
};

export type LayoutImageRequest = {
  asset: string;
  fit: LayoutImageFit;
  opacity: number;
};

export type LayoutGroupRequest = {
  children: LayoutElementRequest[];
};

/**
 * One element of a page or the master. Its box is a fraction of the page and turns clockwise around its center.
 * Exactly the data of its kind is set, and a group has no box of its own, since it spans its children.
 */
export type LayoutElementRequest = {
  id: string;
  kind: LayoutElementKind;
  name: string;
  x: number;
  y: number;
  w: number;
  h: number;
  rotationDeg: number;
  // Keeps the element in place in the editor, printing ignores it
  locked: boolean;
  slot?: LayoutSlotRequest;
  text?: LayoutTextRequest;
  image?: LayoutImageRequest;
  group?: LayoutGroupRequest;
};

/** Holds the elements of one printed page in stacking order, the last one on top. */
export type LayoutPageRequest = {
  elements: LayoutElementRequest[];
};

/** Holds the elements drawn on every page, above the elements of the page. */
export type LayoutMasterRequest = {
  elements: LayoutElementRequest[];
};

export type LayoutSaveRequest = {
  name: string;
  description: string | null;
  paper: LayoutPaperRequest;
  pages: LayoutPageRequest[];
  master: LayoutMasterRequest;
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

export type LayoutMasterResponse = LayoutMasterRequest;

/** One layout with its pages and elements, as the editor loads and saves it. */
export type LayoutDetailResponse = {
  name: string;
  description: string | null;
  paper: LayoutPaperResponse;
  pages: LayoutPageResponse[];
  master: LayoutMasterResponse;
};
