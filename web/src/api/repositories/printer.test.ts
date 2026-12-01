import { describe, expect, it } from 'vitest';

import { printerRepository } from '@/api/repositories/printer';
import type {
  PaperSizeResponse,
  PrintCancelRequest,
  PrintResumeRequest,
  PrintStatusResponse,
  PrintTestRequest,
} from '@/api/types/printer';
import { jsonResponse, useFetchMock } from '@/test/fetchMock';

describe('printerRepository', () => {
  const { fetchMock, lastRequest } = useFetchMock();

  describe('list', () => {
    it('returns the printers', async () => {
      fetchMock.mockResolvedValue(
        jsonResponse(200, [
          {
            name: 'printer-1',
            status: 'idle',
          },
        ]),
      );

      const result = await printerRepository.list();

      expect(result).toEqual([
        {
          name: 'printer-1',
          status: 'idle',
        },
      ]);
      expect(lastRequest().url).toBe('/api/print/printers');
      expect(lastRequest().init?.method).toBe('GET');
    });
  });

  describe('listPaperSizes', () => {
    it('returns the page sizes of the printer', async () => {
      const sizes: PaperSizeResponse[] = [
        {
          name: 'w288h432',
          widthMM: 101.6,
          heightMM: 152.4,
          default: true,
        },
      ];
      fetchMock.mockResolvedValue(jsonResponse(200, sizes));

      const result = await printerRepository.listPaperSizes('printer-1');

      expect(result).toEqual(sizes);
      expect(lastRequest().url).toBe('/api/print/paper-sizes?filter%5Bprinter%5D=printer-1');
      expect(lastRequest().init?.method).toBe('GET');
    });
  });

  describe('getStatus', () => {
    it('returns the state of the printer and its media roll', async () => {
      const status: PrintStatusResponse = {
        printerName: 'printer-1',
        status: 'stopped',
        accepting: true,
        reasons: ['media-empty-error'],
        markers: [
          {
            name: 'Ribbon',
            level: null,
          },
        ],
        mediaCapacity: 150,
        mediaPrinted: 150,
        mediaLeft: 0,
        mediaLow: true,
      };
      fetchMock.mockResolvedValue(jsonResponse(200, status));

      const result = await printerRepository.getStatus();

      expect(result).toEqual(status);
      expect(lastRequest().url).toBe('/api/print/status');
      expect(lastRequest().init?.method).toBe('GET');
    });
  });

  describe('test', () => {
    it('posts the printer name and returns the result of the test', async () => {
      const payload: PrintTestRequest = {
        printerName: 'printer-1',
      };
      fetchMock.mockResolvedValue(
        jsonResponse(200, {
          ok: true,
        }),
      );

      const result = await printerRepository.test(payload);

      expect(result).toEqual({
        ok: true,
      });
      expect(lastRequest().url).toBe('/api/print/test');
      expect(lastRequest().init?.method).toBe('POST');
      expect(lastRequest().init?.body).toBe(JSON.stringify(payload));
    });
  });

  describe('resume', () => {
    it('posts the printer name to resume it', async () => {
      const payload: PrintResumeRequest = {
        printerName: 'printer-1',
      };
      fetchMock.mockResolvedValue(jsonResponse(204, undefined));

      await printerRepository.resume(payload);

      expect(lastRequest().url).toBe('/api/print/resume');
      expect(lastRequest().init?.method).toBe('POST');
      expect(lastRequest().init?.body).toBe(JSON.stringify(payload));
    });
  });

  describe('cancel', () => {
    it('posts the printer name to cancel its jobs', async () => {
      const payload: PrintCancelRequest = {
        printerName: 'printer-1',
      };
      fetchMock.mockResolvedValue(jsonResponse(204, undefined));

      await printerRepository.cancel(payload);

      expect(lastRequest().url).toBe('/api/print/cancel');
      expect(lastRequest().init?.method).toBe('POST');
      expect(lastRequest().init?.body).toBe(JSON.stringify(payload));
    });
  });

  describe('resetMedia', () => {
    it('posts the change of the media roll', async () => {
      fetchMock.mockResolvedValue(jsonResponse(204, undefined));

      await printerRepository.resetMedia();

      expect(lastRequest().url).toBe('/api/print/media/reset');
      expect(lastRequest().init?.method).toBe('POST');
    });
  });
});
