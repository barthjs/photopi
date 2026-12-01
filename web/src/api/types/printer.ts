/** The state of a queue, unavailable while the print system does not know it. */
export type PrinterStatus = 'idle' | 'printing' | 'stopped' | 'holding' | 'unavailable';

export type PrinterMarker = {
  name: string;
  /** Share left in percent, null if the printer does not report it. */
  level: number | null;
};

export type PrintCancelRequest = {
  printerName: string;
};

export type PrintResumeRequest = {
  printerName: string;
};

export type PrintTestRequest = {
  printerName: string;
};

export type PrinterResponse = {
  name: string;
  status: PrinterStatus;
};

export type PaperSizeResponse = {
  /** PageSize the driver expects. */
  name: string;
  /** 0 if the name does not reveal the size. */
  widthMM: number;
  heightMM: number;
  /** Marks the size the queue prints on without a paper size. */
  default: boolean;
};

export type PrintStatusResponse = {
  printerName: string;
  status: PrinterStatus;
  /** False while the queue rejects new jobs. */
  accepting: boolean;
  /** IPP printer-state-reasons, such as media-empty-error. */
  reasons: string[];
  markers: PrinterMarker[];
  /** Prints per media roll, 0 while the count is off. */
  mediaCapacity: number;
  mediaPrinted: number;
  mediaLeft: number;
  /** Marks a roll with few prints left. */
  mediaLow: boolean;
};
