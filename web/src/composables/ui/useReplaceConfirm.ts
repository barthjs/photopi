import { useI18n } from 'vue-i18n';

import { ApiError, RequestCancelledError } from '@/api/client/errors';
import { useConfirm } from '@/composables/ui/useConfirm';

/** The code of the error the server answers an upload with while a file of the same name exists. */
const EXISTS_CODE = 'exists';

/**
 * Runs uploads that the server refuses while a file of the same name exists.
 * It then asks whether the upload replaces that file and runs it again with replace,
 * or ends it with a RequestCancelledError, which useMutation passes over.
 */
export function useReplaceConfirm() {
  const { t } = useI18n();
  const { confirm } = useConfirm();

  /** Runs the upload and asks before it replaces a file of the same name. */
  async function withReplaceConfirm<T>(upload: (replace: boolean) => Promise<T>): Promise<T> {
    try {
      return await upload(false);
    } catch (err) {
      if (!(err instanceof ApiError) || err.code !== EXISTS_CODE) throw err;
      const replace = await confirm({
        title: t('common.replaceTitle'),
        description: t('common.replaceDescription', {
          name: typeof err.details.name === 'string' ? err.details.name : '',
        }),
        confirmLabel: t('common.replace'),
        color: 'error',
        icon: 'i-lucide-file-up',
      });
      if (!replace) throw new RequestCancelledError();
      return upload(true);
    }
  }

  return {
    withReplaceConfirm,
  };
}
