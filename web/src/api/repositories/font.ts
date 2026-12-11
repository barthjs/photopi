import { apiFetch, UPLOAD_TIMEOUT_MS } from '@/api/client/client';
import type { FontResponse } from '@/api/types/font';

export const fontRepository = {
  /** Returns the fonts of the application and of the operating system of the server, followed by the uploaded ones. */
  async list(): Promise<FontResponse[]> {
    return apiFetch('/fonts', {
      method: 'GET',
    });
  },

  /** Uploads a TTF or OTF file as a font. With replace, it replaces a font of the same name. */
  async create(file: File, replace = false): Promise<FontResponse> {
    const form = new FormData();
    form.append('file', file);
    return apiFetch(replace ? '/fonts?replace=true' : '/fonts', {
      method: 'POST',
      body: form,
      timeout: UPLOAD_TIMEOUT_MS,
    });
  },

  /** Removes the uploaded font with the given name. */
  async delete(name: string): Promise<void> {
    return apiFetch(`/fonts/${encodeURIComponent(name)}`, {
      method: 'DELETE',
    });
  },

  /** Returns the address of the file of a font, which the editor loads to show texts as they are rendered. */
  fileUrl(name: string): string {
    return `/api/fonts/${encodeURIComponent(name)}`;
  },
};
