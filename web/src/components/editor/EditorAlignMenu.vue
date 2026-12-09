<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

import { useAlignMenuItems } from '@/composables/editor/useAlignMenuItems';
import type { AlignEdge, DistributeAxis } from '@/lib/editor/align';

// A menu that lines up the selected items at an edge or a center line, or spaces them evenly.
// Several items align with each other, a single item with the content.
const props = defineProps<{
  // The number of selected items that can move
  count: number;
}>();

const emit = defineEmits<{
  align: [edge: AlignEdge];
  distribute: [axis: DistributeAxis];
}>();

const { t } = useI18n();
const { alignMenuItems } = useAlignMenuItems();

const items = computed(() =>
  alignMenuItems(
    props.count,
    (edge) => emit('align', edge),
    (axis) => emit('distribute', axis),
  ),
);
</script>

<template>
  <UDropdownMenu :items="items">
    <UTooltip :text="t('editor.align.title')">
      <UButton
        icon="i-lucide-align-center-vertical"
        size="sm"
        color="neutral"
        variant="ghost"
        :aria-label="t('editor.align.title')"
        :disabled="count === 0"
      />
    </UTooltip>
  </UDropdownMenu>
</template>
