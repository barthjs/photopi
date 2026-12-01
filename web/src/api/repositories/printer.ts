import { apiFetch } from '@/api/client/client';
import { buildListQuery, withQuery } from '@/api/client/list';
import type { ConfigTestResponse } from '@/api/types/config';
import type {
  PaperSizeResponse,
  PrintCancelRequest,
  PrinterResponse,
  PrintResumeRequest,
  PrintStatusResponse,
  PrintTestRequest,
} from '@/api/types/printer';

export const printerRepository = {
  /** Returns the printers the print system knows. */
  async list(): Promise<PrinterResponse[]> {
    return apiFetch('/print/printers', {
      method: 'GET',
    });
  },

  /** Returns the page sizes the driver of a printer offers. */
  async listPaperSizes(printerName: string): Promise<PaperSizeResponse[]> {
    return apiFetch(
      withQuery(
        '/print/paper-sizes',
        buildListQuery({
          filters: {
            printer: printerName,
          },
        }),
      ),
      {
        method: 'GET',
      },
    );
  },

  /** Returns the state of the configured printer and the prints left on its media roll. */
  async getStatus(): Promise<PrintStatusResponse> {
    return apiFetch('/print/status', {
      method: 'GET',
    });
  },

  /** Checks whether the given printer accepts jobs. */
  async test(payload: PrintTestRequest): Promise<ConfigTestResponse> {
    return apiFetch('/print/test', {
      method: 'POST',
      body: payload,
    });
  },

  /** Enables a stopped printer queue again and releases its held jobs. */
  async resume(payload: PrintResumeRequest): Promise<void> {
    return apiFetch('/print/resume', {
      method: 'POST',
      body: payload,
    });
  },

  /** Cancels every job of a printer queue. */
  async cancel(payload: PrintCancelRequest): Promise<void> {
    return apiFetch('/print/cancel', {
      method: 'POST',
      body: payload,
    });
  },

  /** Records that a new media roll is in the printer, which starts the count of its prints. */
  async resetMedia(): Promise<void> {
    return apiFetch('/print/media/reset', {
      method: 'POST',
    });
  },
};
