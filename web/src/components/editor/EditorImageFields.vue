<script setup lang="ts">
import { computed, nextTick, ref, useTemplateRef } from 'vue';
import { useI18n } from 'vue-i18n';

import EditorBarField from '@/components/editor/EditorBarField.vue';
import EditorToggleGroup, {
  type EditorToggleItem,
} from '@/components/editor/EditorToggleGroup.vue';
import type { Shared } from '@/lib/editor/shared';
import type { EditorImage, EditorImageFit } from '@/lib/editor/texts';

// The fields of the selected images in the context bar, compact in one row,
// where a field with different values stays empty, reporting each change for the parent to write to all of them:
// the image of the image list with uploading and deleting, how it fills its box, and its opacity.
const props = defineProps<{
  image: Shared<EditorImage>;
  // The uploaded images by their names, with the address of each file for its preview in the list
  assets: { name: string; url: string }[];
  uploadingAsset: boolean;
}>();

const emit = defineEmits<{
  update: [change: Partial<EditorImage>];
  // The image list opens, so it can load the images uploaded meanwhile
  openAssets: [];
  uploadAsset: [file: File];
  removeAsset: [name: string];
}>();

const { t } = useI18n();
const assetInput = useTemplateRef<HTMLInputElement>('assetInput');
// Whether the image list is open, which closes before uploading or deleting an image
const assetsOpen = ref(false);

const FITS: { value: EditorImageFit; icon: string }[] = [
  {
    value: 'contain',
    icon: 'i-lucide-shrink',
  },
  {
    value: 'cover',
    icon: 'i-lucide-expand',
  },
];

const fitItems = computed<EditorToggleItem<EditorImageFit>[]>(() =>
  FITS.map((fit) => ({
    ...fit,
    label: t(`editor.image.fits.${fit.value}`),
  })),
);

const assetItems = computed(() =>
  props.assets.map((asset) => ({
    label: asset.name,
    value: asset.name,
    url: asset.url,
  })),
);

// Whether all selected images name the same image, which the list lacks
const missingAsset = computed(
  () =>
    props.image.asset !== undefined &&
    !props.assets.some((asset) => asset.name === props.image.asset),
);

/**
 * Closes the image list and then runs an action of its footer. A dialog that opens while the list holds the focus
 * would fight it over the focus, so the list closes first.
 */
async function afterAssetsClose(action: () => void): Promise<void> {
  assetsOpen.value = false;
  await nextTick();
  action();
}

/** Reports a typed opacity, ignoring an emptied input. */
function setOpacity(value: number | null | undefined): void {
  if (typeof value !== 'number') return;
  emit('update', {
    opacity: value,
  });
}

/** Uploads the chosen image file and resets the input, so choosing the same file again uploads it again. */
function onAssetChange(event: Event): void {
  const input = event.target;
  if (!(input instanceof HTMLInputElement)) return;
  const file = input.files?.[0];
  input.value = '';
  if (file) emit('uploadAsset', file);
}
</script>

<template>
  <input
    ref="assetInput"
    type="file"
    accept="image/png,image/jpeg"
    class="hidden"
    @change="onAssetChange"
  />

  <USelectMenu
    v-model:open="assetsOpen"
    :model-value="missingAsset ? undefined : image.asset"
    :placeholder="missingAsset ? t('editor.image.missingAsset') : t('editor.mixed')"
    :color="missingAsset ? 'warning' : undefined"
    :highlight="missingAsset"
    :items="assetItems"
    value-key="value"
    size="sm"
    :aria-label="t('editor.image.asset')"
    class="w-48"
    :content="{ align: 'start' }"
    :ui="{ content: 'min-w-64' }"
    @update:model-value="(asset: string) => emit('update', { asset })"
    @update:open="(open: boolean) => open && emit('openAssets')"
  >
    <template #empty>{{ t('editor.files.noAssets') }}</template>
    <template #item-leading="{ item }">
      <img
        :src="item.url"
        alt=""
        class="border-default size-6 shrink-0 rounded-sm border object-contain"
        loading="lazy"
      />
    </template>
    <template #content-bottom>
      <div class="border-default flex flex-col border-t p-1">
        <UButton
          :label="t('editor.files.uploadAsset')"
          icon="i-lucide-upload"
          size="sm"
          color="neutral"
          variant="ghost"
          class="w-full"
          :loading="uploadingAsset"
          @click="afterAssetsClose(() => assetInput?.click())"
        />
        <UButton
          v-if="image.asset !== undefined && !missingAsset"
          :label="t('editor.files.deleteAsset')"
          icon="i-lucide-trash-2"
          size="sm"
          color="error"
          variant="ghost"
          class="w-full"
          @click="
            afterAssetsClose(() => image.asset !== undefined && emit('removeAsset', image.asset))
          "
        />
      </div>
    </template>
  </USelectMenu>

  <EditorToggleGroup
    :items="fitItems"
    :value="image.fit"
    :label="t('editor.image.fit')"
    @select="(fit) => emit('update', { fit })"
  />

  <EditorBarField icon="i-lucide-blend" :label="t('editor.image.opacity')">
    <UInputNumber
      :increment="false"
      :decrement="false"
      :model-value="image.opacity ?? null"
      :min="0"
      :max="1"
      :step="0.05"
      :format-options="{ style: 'percent' }"
      size="sm"
      :aria-label="t('editor.image.opacity')"
      class="w-16"
      @update:model-value="setOpacity"
    />
  </EditorBarField>
</template>
