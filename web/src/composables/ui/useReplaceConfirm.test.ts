import { beforeEach, describe, expect, it, vi } from 'vitest';
import { faker } from '@faker-js/faker';

import { ApiError, RequestCancelledError } from '@/api/client/errors';
import type { ConfirmOptions } from '@/composables/ui/useConfirm';
import { useReplaceConfirm } from '@/composables/ui/useReplaceConfirm';

const { confirm } = vi.hoisted(() => ({
  confirm: vi.fn<(options: ConfirmOptions) => Promise<boolean>>(),
}));

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      params ? `${key}:${JSON.stringify(params)}` : key,
  }),
}));

vi.mock('@/composables/ui/useConfirm', () => ({
  useConfirm: () => ({
    confirm,
  }),
}));

/** Returns the error the server answers an upload with while a file of the name exists. */
function existsError(name: string): ApiError {
  return new ApiError({
    message: faker.lorem.sentence(),
    status: 409,
    code: 'exists',
    details: {
      name,
    },
  });
}

describe('useReplaceConfirm', () => {
  beforeEach(() => {
    confirm.mockReset();
  });

  describe('withReplaceConfirm', () => {
    it('returns the result of an upload without a file of the same name', async () => {
      const result = faker.lorem.word();
      const upload = vi.fn<(replace: boolean) => Promise<string>>().mockResolvedValue(result);

      const uploaded = await useReplaceConfirm().withReplaceConfirm(upload);

      expect(uploaded).toBe(result);
      expect(upload).toHaveBeenCalledExactlyOnceWith(false);
      expect(confirm).not.toHaveBeenCalled();
    });

    it('asks with the name of the file and uploads again with replace', async () => {
      const name = faker.system.fileName();
      const result = faker.lorem.word();
      const upload = vi
        .fn<(replace: boolean) => Promise<string>>()
        .mockRejectedValueOnce(existsError(name))
        .mockResolvedValueOnce(result);
      confirm.mockResolvedValue(true);

      const uploaded = await useReplaceConfirm().withReplaceConfirm(upload);

      expect(uploaded).toBe(result);
      expect(upload).toHaveBeenLastCalledWith(true);
      expect(confirm).toHaveBeenCalledWith({
        title: 'common.replaceTitle',
        description: `common.replaceDescription:${JSON.stringify({
          name,
        })}`,
        confirmLabel: 'common.replace',
        color: 'error',
        icon: 'i-lucide-file-up',
      });
    });

    it('cancels the upload without the confirmation', async () => {
      const upload = vi
        .fn<(replace: boolean) => Promise<string>>()
        .mockRejectedValue(existsError(faker.system.fileName()));
      confirm.mockResolvedValue(false);

      const uploading = useReplaceConfirm().withReplaceConfirm(upload);

      await expect(uploading).rejects.toBeInstanceOf(RequestCancelledError);
      expect(upload).toHaveBeenCalledOnce();
    });

    it('passes on any other error', async () => {
      const error = new ApiError({
        message: faker.lorem.sentence(),
        status: 422,
        code: 'validation_failed',
      });
      const upload = vi.fn<(replace: boolean) => Promise<string>>().mockRejectedValue(error);

      const uploading = useReplaceConfirm().withReplaceConfirm(upload);

      await expect(uploading).rejects.toBe(error);
      expect(confirm).not.toHaveBeenCalled();
    });
  });
});
