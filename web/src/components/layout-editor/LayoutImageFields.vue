<script setup lang="ts">
import { computed } from 'vue';

import { assetRepository } from '@/api/repositories/asset';
import EditorImageFields from '@/components/editor/EditorImageFields.vue';
import { useLayoutForm } from '@/composables/layout/useLayoutForm';

// The fields of the selected images in the context bar, with the images of the server
const layout = useLayoutForm();
const { files, selectedImages } = layout;

const assetOptions = computed(() =>
  files.assets.value.map((asset) => ({
    name: asset.name,
    url: assetRepository.fileUrl(asset.name),
  })),
);
</script>

<template>
  <EditorImageFields
    v-if="selectedImages"
    :image="selectedImages"
    :assets="assetOptions"
    :uploading-asset="files.uploadingAsset.value"
    @update="(change) => Object.assign(selectedImages!, change)"
    @open-assets="files.load"
    @upload-asset="files.uploadAsset"
    @remove-asset="files.removeAsset"
  />
</template>
