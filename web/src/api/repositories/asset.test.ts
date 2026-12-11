import { describe, expect, it } from 'vitest';
import { faker } from '@faker-js/faker';

import { assetRepository } from '@/api/repositories/asset';
import { jsonResponse, useFetchMock } from '@/test/fetchMock';

describe('assetRepository', () => {
  const { fetchMock, lastRequest } = useFetchMock();

  describe('list', () => {
    it('returns the assets', async () => {
      const response = [
        {
          name: 'logo.png',
          width: 120,
          height: 80,
        },
      ];
      fetchMock.mockResolvedValue(jsonResponse(200, response));

      const result = await assetRepository.list();

      expect(result).toEqual(response);
      expect(lastRequest().url).toBe('/api/assets');
      expect(lastRequest().init?.method).toBe('GET');
    });
  });

  describe('create', () => {
    it('uploads the asset as a file', async () => {
      const response = {
        name: 'logo.png',
        width: 120,
        height: 80,
      };
      fetchMock.mockResolvedValue(jsonResponse(201, response));
      const file = new File(['data'], 'logo.png', {
        type: 'image/png',
      });

      const result = await assetRepository.create(file);

      expect(result).toEqual(response);
      expect(lastRequest().url).toBe('/api/assets');
      expect(lastRequest().init?.method).toBe('POST');
      const body = lastRequest().init?.body;
      expect(body).toBeInstanceOf(FormData);
      expect((body as FormData).get('file')).toBeInstanceOf(File);
    });

    it('replaces an image of the same name with replace', async () => {
      fetchMock.mockResolvedValue(jsonResponse(201, {}));
      const file = new File([faker.lorem.word()], faker.system.fileName());

      await assetRepository.create(file, true);

      expect(lastRequest().url).toBe('/api/assets?replace=true');
    });
  });

  describe('delete', () => {
    it('removes the asset under its encoded name', async () => {
      fetchMock.mockResolvedValue(jsonResponse(204, undefined));

      await assetRepository.delete('a logo.png');

      expect(lastRequest().url).toBe('/api/assets/a%20logo.png');
      expect(lastRequest().init?.method).toBe('DELETE');
    });
  });

  describe('fileUrl', () => {
    it('returns the address of the file under the encoded name', () => {
      const result = assetRepository.fileUrl('a logo.png');

      expect(result).toBe('/api/assets/a%20logo.png');
    });
  });
});
