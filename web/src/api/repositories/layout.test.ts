import { describe, expect, it } from 'vitest';
import { faker } from '@faker-js/faker';

import { layoutRepository } from '@/api/repositories/layout';
import type { LayoutSaveRequest } from '@/api/types/layout';
import { jsonResponse, useFetchMock } from '@/test/fetchMock';

/** Returns a layout name with a space and a slash and the form it takes in a path. */
function encodedName(): { name: string; path: string } {
  const [first, second, third] = [faker.lorem.word(), faker.lorem.word(), faker.lorem.word()];
  return {
    name: `${first} ${second}/${third}`,
    path: `${first}%20${second}%2F${third}`,
  };
}

describe('layoutRepository', () => {
  const { fetchMock, lastRequest } = useFetchMock();

  describe('list', () => {
    it('returns the layouts', async () => {
      const name = faker.lorem.word();
      fetchMock.mockResolvedValue(
        jsonResponse(200, [
          {
            name,
          },
        ]),
      );

      const result = await layoutRepository.list();

      expect(result).toEqual([
        {
          name,
        },
      ]);
      expect(lastRequest().url).toBe('/api/print/layouts');
      expect(lastRequest().init?.method).toBe('GET');
    });
  });

  describe('get', () => {
    it('returns the layout under its encoded name', async () => {
      const { name, path } = encodedName();
      fetchMock.mockResolvedValue(
        jsonResponse(200, {
          name,
        }),
      );

      const result = await layoutRepository.get(name);

      expect(result).toEqual({
        name,
      });
      expect(lastRequest().url).toBe(`/api/print/layouts/${path}`);
      expect(lastRequest().init?.method).toBe('GET');
    });
  });

  describe('save', () => {
    it('stores the layout under its encoded name', async () => {
      const { name, path } = encodedName();
      const payload = {
        name,
      } as unknown as LayoutSaveRequest;
      fetchMock.mockResolvedValue(jsonResponse(200, payload));

      const result = await layoutRepository.save(name, payload);

      expect(result).toEqual(payload);
      expect(lastRequest().url).toBe(`/api/print/layouts/${path}`);
      expect(lastRequest().init?.method).toBe('PUT');
      expect(lastRequest().init?.body).toBe(JSON.stringify(payload));
    });
  });

  describe('delete', () => {
    it('removes the layout under its encoded name', async () => {
      const { name, path } = encodedName();
      fetchMock.mockResolvedValue(jsonResponse(204, undefined));

      await layoutRepository.delete(name);

      expect(lastRequest().url).toBe(`/api/print/layouts/${path}`);
      expect(lastRequest().init?.method).toBe('DELETE');
    });
  });
});
