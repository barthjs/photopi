import { apiFetch, UPLOAD_TIMEOUT_MS } from '@/api/client/client';
import type { AssetResponse } from '@/api/types/asset';

export const assetRepository = {
  /** Returns the uploaded images with their size. */
  async list(): Promise<AssetResponse[]> {
    return apiFetch('/assets', {
      method: 'GET',
    });
  },

  /** Uploads a PNG or JPEG as an image the layouts can show. With replace, it replaces an image of the same name. */
  async create(file: File, replace = false): Promise<AssetResponse> {
    const form = new FormData();
    form.append('file', file);
    return apiFetch(replace ? '/assets?replace=true' : '/assets', {
      method: 'POST',
      body: form,
      timeout: UPLOAD_TIMEOUT_MS,
    });
  },

  /** Removes the image with the given name. */
  async delete(name: string): Promise<void> {
    return apiFetch(`/assets/${encodeURIComponent(name)}`, {
      method: 'DELETE',
    });
  },

  /** Returns the address of the file of an image. */
  fileUrl(name: string): string {
    return `/api/assets/${encodeURIComponent(name)}`;
  },
};
