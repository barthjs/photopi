<script setup lang="ts">
import { useI18n } from 'vue-i18n';

import type { EditorGrid } from '@/composables/editor/useEditorWorkspace';

// A button that opens the distance and the subdivision of the grid. Items snap to the main and the minor lines
// while the grid shows and the magnets are on.
defineProps<{
  grid: EditorGrid;
  // The unit of the content, such as "px" or "mm"
  unit: string;
  disabled: boolean;
}>();

const { t } = useI18n();

// The range of the distance in content units and of the subdivision
const STEP_MIN = 1;
const STEP_MAX = 1000;
const SUBDIVISIONS_MAX = 10;
</script>

<template>
  <UPopover>
    <UTooltip :text="t('editor.grid.title')">
      <UButton
        icon="i-lucide-grid-2x2"
        size="sm"
        color="neutral"
        variant="ghost"
        :aria-label="t('editor.grid.title')"
        :disabled="disabled"
      />
    </UTooltip>

    <template #content>
      <div class="flex w-56 flex-col gap-3 p-3">
        <UFormField :label="t('editor.grid.step', { unit })">
          <UInputNumber
            :model-value="grid.step.value"
            :min="STEP_MIN"
            :max="STEP_MAX"
            class="w-full"
            @update:model-value="grid.setStep"
          />
        </UFormField>
        <UFormField :label="t('editor.grid.subdivisions')">
          <UInputNumber
            :model-value="grid.subdivisions.value"
            :min="1"
            :max="SUBDIVISIONS_MAX"
            class="w-full"
            @update:model-value="grid.setSubdivisions"
          />
        </UFormField>
      </div>
    </template>
  </UPopover>
</template>
