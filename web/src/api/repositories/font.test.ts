import { describe, expect, it } from 'vitest';
import { faker } from '@faker-js/faker';

import { fontRepository } from '@/api/repositories/font';
import { jsonResponse, useFetchMock } from '@/test/fetchMock';

describe('fontRepository', () => {
  const { fetchMock, lastRequest } = useFetchMock();

  describe('list', () => {
    it('returns the fonts', async () => {
      const response = [
        {
          name: 'go:regular',
          family: 'Go',
          style: 'Regular',
          system: true,
          default: true,
          ascent: 0.9,
          descent: 0.2,
        },
      ];
      fetchMock.mockResolvedValue(jsonResponse(200, response));

      const result = await fontRepository.list();

      expect(result).toEqual(response);
      expect(lastRequest().url).toBe('/api/fonts');
      expect(lastRequest().init?.method).toBe('GET');
    });
  });

  describe('create', () => {
    it('uploads the font as a file', async () => {
      const response = {
        name: 'go:regular',
        family: 'Go',
        style: 'Regular',
        system: true,
        default: true,
        ascent: 0.9,
        descent: 0.2,
      };
      fetchMock.mockResolvedValue(jsonResponse(201, response));
      const file = new File(['data'], 'font.ttf', {
        type: 'font/ttf',
      });

      const result = await fontRepository.create(file);

      expect(result).toEqual(response);
      expect(lastRequest().url).toBe('/api/fonts');
      expect(lastRequest().init?.method).toBe('POST');
      const body = lastRequest().init?.body;
      expect(body).toBeInstanceOf(FormData);
      expect((body as FormData).get('file')).toBeInstanceOf(File);
    });

    it('replaces a font of the same name with replace', async () => {
      fetchMock.mockResolvedValue(jsonResponse(201, {}));
      const file = new File([faker.lorem.word()], faker.system.fileName());

      await fontRepository.create(file, true);

      expect(lastRequest().url).toBe('/api/fonts?replace=true');
    });
  });

  describe('delete', () => {
    it('removes the font under its encoded name', async () => {
      fetchMock.mockResolvedValue(jsonResponse(204, undefined));

      await fontRepository.delete('a font.ttf');

      expect(lastRequest().url).toBe('/api/fonts/a%20font.ttf');
      expect(lastRequest().init?.method).toBe('DELETE');
    });
  });

  describe('fileUrl', () => {
    it('returns the address of the file under the encoded name', () => {
      const result = fontRepository.fileUrl('a font.ttf');

      expect(result).toBe('/api/fonts/a%20font.ttf');
    });
  });
});
