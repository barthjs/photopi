import { ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useToast } from '@nuxt/ui/composables';

import { ApiError } from '@/api/client/errors';
import { assetRepository } from '@/api/repositories/asset';
import { fontRepository } from '@/api/repositories/font';
import type { AssetResponse } from '@/api/types/asset';
import type { FontResponse } from '@/api/types/font';
import { useApiError } from '@/composables/form/useApiError';
import { useDeleteConfirm } from '@/composables/ui/useDeleteConfirm';
import { useReplaceConfirm } from '@/composables/ui/useReplaceConfirm';
import { useMutation } from '@/composables/form/useMutation';
import { useFontFaces } from '@/composables/editor/useFontFaces';

export type EditorFiles = ReturnType<typeof useEditorFiles>;

/**
 * Holds the fonts and images the documents of an editor can use, uploads and deletes them,
 * and loads the fonts into the page, so the texts on the canvas break and look like they are rendered.
 */
export function useEditorFiles() {
  const { t } = useI18n();
  const toast = useToast();
  const { messageFor } = useApiError();
  const { confirmDelete } = useDeleteConfirm();
  const { withReplaceConfirm } = useReplaceConfirm();

  const fonts = ref<FontResponse[]>([]);
  const assets = ref<AssetResponse[]>([]);
  const { familyOf, ensureFont, measureOf } = useFontFaces((name) => fontRepository.fileUrl(name));

  /** Reads the fonts and the images. */
  async function load(): Promise<void> {
    try {
      [fonts.value, assets.value] = await Promise.all([
        fontRepository.list(),
        assetRepository.list(),
      ]);
    } catch (err) {
      toast.add({
        title: messageFor(err),
        icon: 'i-lucide-circle-alert',
        color: 'error',
      });
    }
  }

  /** Returns a font of the list by its name. */
  function fontOf(name: string): FontResponse | undefined {
    return fonts.value.find((font) => font.name === name);
  }

  const { mutate: uploadFont, pending: uploadingFont } = useMutation(
    async (file: File) =>
      withReplaceConfirm(async (replace) => fontRepository.create(file, replace)),
    {
      success: (font) =>
        t('editor.files.fontUploaded', {
          name: font.family,
        }),
      onSuccess: async () => load(),
    },
  );

  const { mutate: uploadAsset, pending: uploadingAsset } = useMutation(
    async (file: File) =>
      withReplaceConfirm(async (replace) => assetRepository.create(file, replace)),
    {
      success: (asset) =>
        t('editor.files.assetUploaded', {
          name: asset.name,
        }),
      onSuccess: async () => load(),
    },
  );

  const { mutate: removeFont } = useMutation(async (name: string) => fontRepository.delete(name), {
    confirm: async () =>
      confirmDelete({
        title: t('editor.files.deleteFontTitle'),
        description: t('editor.files.deleteFontText'),
      }),
    onError: (err) => inUse(err, 'editor.files.fontInUse'),
    onSuccess: async () => load(),
  });

  const { mutate: removeAsset } = useMutation(
    async (name: string) => assetRepository.delete(name),
    {
      confirm: async () =>
        confirmDelete({
          title: t('editor.files.deleteAssetTitle'),
          description: t('editor.files.deleteAssetText'),
        }),
      onError: (err) => inUse(err, 'editor.files.assetInUse'),
      onSuccess: async () => load(),
    },
  );

  /** Shows what keeps a file from being deleted, and reports whether the error was one of those. */
  function inUse(err: unknown, key: string): boolean {
    if (!(err instanceof ApiError) || err.status !== 409) return false;
    const usedBy = Array.isArray(err.details.usedBy) ? err.details.usedBy.map(String) : [];
    toast.add({
      title: t(key, {
        names: usedBy.join(', '),
      }),
      icon: 'i-lucide-circle-alert',
      color: 'error',
    });
    return true;
  }

  return {
    fonts,
    assets,
    load,
    familyOf,
    ensureFont,
    measureOf,
    fontOf,
    uploadFont,
    uploadingFont,
    uploadAsset,
    uploadingAsset,
    removeFont,
    removeAsset,
  };
}
