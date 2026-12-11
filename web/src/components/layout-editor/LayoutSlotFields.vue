<script setup lang="ts">
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import type { DropdownMenuItem } from '@nuxt/ui';

import { MIN_SIZE_FRACTION, useLayoutForm } from '@/composables/layout/useLayoutForm';
import { clamp } from '@/lib/editor/geometry';
import { layoutSlots } from '@/lib/layout/layoutElements';
import { parseRatio } from '@/lib/layout/layoutGeometry';

// Common width to height ratios of cameras and photos, to set the shape of the selected slots directly
const SLOT_RATIOS = [
  {
    label: '1:1',
    ratio: 1,
  },
  {
    label: '4:3',
    ratio: 4 / 3,
  },
  {
    label: '3:4',
    ratio: 3 / 4,
  },
  {
    label: '3:2',
    ratio: 3 / 2,
  },
  {
    label: '2:3',
    ratio: 2 / 3,
  },
  {
    label: '16:9',
    ratio: 16 / 9,
  },
  {
    label: '9:16',
    ratio: 9 / 16,
  },
];

// The fields of the selected slots in the context bar: the photo of a single slot, the shape of all of them,
// and reversing the photo numbers of the layout.
const { t } = useI18n();
const layout = useLayoutForm();
const { state, selectedElements } = layout;

const single = computed(() => {
  const [element] = selectedElements.value;
  return selectedElements.value.length === 1 ? element : undefined;
});

// Every number from 1 to the count of slots, so a new number swaps with the slot that has it
const photoOptions = computed(() =>
  layoutSlots(state).map((_, index) => ({
    label: String(index + 1),
    value: index + 1,
  })),
);

// The selected slots that can change their shape, since a locked slot keeps its box
const shapeable = computed(() =>
  selectedElements.value.filter((element) => element.slot && !layout.isLocked(element.id)),
);

// The ratio of the selected slots, or a dash while they differ
const ratioLabel = computed(() => {
  const ratios = new Set(
    shapeable.value.map((slot) =>
      slot.h > 0
        ? ((slot.w * state.paper.widthMM) / (slot.h * state.paper.heightMM)).toFixed(2)
        : '—',
    ),
  );
  return ratios.size === 1 ? [...ratios][0]! : '—';
});

const customRatio = ref('');

const ratioItems = computed<DropdownMenuItem[][]>(() => [
  SLOT_RATIOS.map((preset) => ({
    label: preset.label,
    onSelect: () => applyRatio(preset.ratio),
  })),
]);

/** Gives the selected slots a width to height ratio, each keeping its width and deriving its height. */
function applyRatio(ratio: number): void {
  for (const slot of shapeable.value) {
    slot.h = clamp(
      (slot.w * state.paper.widthMM) / ratio / state.paper.heightMM,
      MIN_SIZE_FRACTION,
      1 - slot.y,
    );
  }
}

/** Applies the typed ratio, if it can be read. */
function applyCustomRatio(): void {
  const ratio = parseRatio(customRatio.value);
  if (ratio !== null) applyRatio(ratio);
}
</script>

<template>
  <div v-if="single?.slot" class="flex items-center gap-1">
    <UTooltip :text="t('pages.editor.slot.photoIndex')">
      <UIcon name="i-lucide-hash" class="text-muted size-4 shrink-0" />
    </UTooltip>
    <USelect
      :model-value="single.slot.photoIndex"
      :items="photoOptions"
      size="sm"
      :aria-label="t('pages.editor.slot.photoIndex')"
      class="w-20"
      @update:model-value="(value) => layout.changePhotoIndex(single!.id, Number(value))"
    />
  </div>

  <div v-if="shapeable.length > 0" class="flex items-center gap-1">
    <UDropdownMenu :items="ratioItems" :content="{ align: 'start' }">
      <!-- A fixed width with even digits keeps the fields beside it in place while a drag changes the ratio. -->
      <UTooltip :text="t('pages.editor.slotRatio')">
        <UButton
          icon="i-lucide-ratio"
          :label="ratioLabel"
          trailing-icon="i-lucide-chevron-down"
          size="sm"
          color="neutral"
          variant="outline"
          :aria-label="`${t('pages.editor.slotRatio')} ${ratioLabel}`"
          class="w-24 justify-between"
          :ui="{ label: 'tabular-nums' }"
        />
      </UTooltip>
    </UDropdownMenu>
    <UInput
      v-model="customRatio"
      :placeholder="t('pages.editor.slotRatioCustomPlaceholder')"
      :aria-label="t('pages.editor.slotRatioCustom')"
      size="sm"
      class="w-32"
      @keydown.enter.prevent="applyCustomRatio"
      @blur="applyCustomRatio"
    />
  </div>

  <UTooltip :text="t('pages.editor.reverseNumbersHint')">
    <UButton
      icon="i-lucide-arrow-down-up"
      size="sm"
      color="neutral"
      variant="ghost"
      :aria-label="t('editor.reverseNumbers')"
      @click="layout.reverseNumbers"
    />
  </UTooltip>
</template>
