<script setup lang="ts">
import { useI18n } from 'vue-i18n';

import EditorStudioPanel from '@/components/editor/EditorStudioPanel.vue';
import EditorTransformFields from '@/components/editor/EditorTransformFields.vue';
import { useLayoutForm } from '@/composables/layout/useLayoutForm';

// The place of the movable selection on the paper in millimeters, like the transform panel of Affinity.
// Several elements or a group move and scale together through the bounds of all of them,
// and a single text or image also turns.
// Locked elements keep their place, so the panel names that instead of fields.
const { t } = useI18n();
const layout = useLayoutForm();
const { editor, movableBounds, movableRotation } = layout;
const { locked: ratioLocked, toggle: toggleRatioLock } = editor.ratioLock;
</script>

<template>
  <EditorStudioPanel
    :tabs="[{ value: 'transform', label: t('editor.transform.title') }]"
    storage-key="layoutEditor.studio.transform"
  >
    <template #transform>
      <EditorTransformFields
        v-if="movableBounds"
        :bounds="movableBounds"
        unit="mm"
        :rotation="movableRotation"
        :ratio-locked="ratioLocked"
        @change="layout.transformSelection"
        @rotate="layout.rotateSelection"
        @toggle-ratio="toggleRatioLock"
      />
      <p v-else class="text-muted text-sm">{{ t('editor.transform.empty') }}</p>
    </template>
  </EditorStudioPanel>
</template>
