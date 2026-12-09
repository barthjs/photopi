<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

import type { Bounds } from '@/lib/editor/geometry';

// The position and the size of the selection in content units, compact as in the transform panel of Affinity,
// with the rotation of a single item that turns and the ratio lock. Each field has its short name in front of it
// and steps its value with its buttons. A changed value moves or scales the selection as a whole,
// so its items keep their places relative to each other, and a new size keeps the top left corner in place.
const props = withDefaults(
  defineProps<{
    bounds: Bounds;
    // The unit of the content, such as "px" or "mm"
    unit: string;
    // The rotation in degrees, or null for a selection that does not turn
    rotation?: number | null;
    // Whether the width keeps its ratio to the height, or undefined without a ratio lock
    ratioLocked?: boolean;
  }>(),
  {
    rotation: null,
    // Without this default, Vue would cast a missing boolean to false and show the lock
    ratioLocked: undefined,
  },
);

const emit = defineEmits<{
  change: [bounds: Bounds];
  rotate: [degrees: number];
  toggleRatio: [ratio: number];
}>();

const { t } = useI18n();

const x = computed(() => Math.round(props.bounds.minX));
const y = computed(() => Math.round(props.bounds.minY));
const width = computed(() => Math.round(props.bounds.maxX - props.bounds.minX));
const height = computed(() => Math.round(props.bounds.maxY - props.bounds.minY));
const ratio = computed(
  () =>
    (props.bounds.maxX - props.bounds.minX) / Math.max(props.bounds.maxY - props.bounds.minY, 1e-9),
);

const INPUT_UI = {
  base: 'tabular-nums',
};

/** Moves the selection to a new left edge. */
function setX(value: number | null | undefined): void {
  if (typeof value !== 'number') return;
  emit('change', shifted(value - props.bounds.minX, 0));
}

/** Moves the selection to a new top edge. */
function setY(value: number | null | undefined): void {
  if (typeof value !== 'number') return;
  emit('change', shifted(0, value - props.bounds.minY));
}

/** Scales the selection to a new width from its left edge, and its height with it while the ratio is locked. */
function setWidth(value: number | null | undefined): void {
  if (typeof value !== 'number' || value <= 0) return;
  emit('change', {
    ...props.bounds,
    maxX: props.bounds.minX + value,
    maxY: props.ratioLocked ? props.bounds.minY + value / ratio.value : props.bounds.maxY,
  });
}

/** Scales the selection to a new height from its top edge, and its width with it while the ratio is locked. */
function setHeight(value: number | null | undefined): void {
  if (typeof value !== 'number' || value <= 0) return;
  emit('change', {
    ...props.bounds,
    maxX: props.ratioLocked ? props.bounds.minX + value * ratio.value : props.bounds.maxX,
    maxY: props.bounds.minY + value,
  });
}

/** Turns the selection to a new angle. */
function setRotation(value: number | null | undefined): void {
  if (typeof value === 'number') emit('rotate', value);
}

/** Returns the bounds of the selection moved by an offset. */
function shifted(dx: number, dy: number): Bounds {
  return {
    minX: props.bounds.minX + dx,
    maxX: props.bounds.maxX + dx,
    minY: props.bounds.minY + dy,
    maxY: props.bounds.maxY + dy,
  };
}
</script>

<template>
  <!-- The ratio lock stands between the width and the height it links -->
  <div class="grid grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] items-center gap-x-1 gap-y-1.5">
    <div class="flex min-w-0 items-center gap-1.5">
      <span class="text-muted w-3 shrink-0 text-xs font-medium" aria-hidden="true">{{
        t('editor.transform.xShort')
      }}</span>
      <UInputNumber
        :model-value="x"
        size="sm"
        class="min-w-0 flex-1"
        :aria-label="t('editor.transform.x', { unit })"
        :ui="INPUT_UI"
        @update:model-value="setX"
      />
    </div>
    <span></span>
    <div class="flex min-w-0 items-center gap-1.5">
      <span class="text-muted w-3 shrink-0 text-xs font-medium" aria-hidden="true">{{
        t('editor.transform.yShort')
      }}</span>
      <UInputNumber
        :model-value="y"
        size="sm"
        class="min-w-0 flex-1"
        :aria-label="t('editor.transform.y', { unit })"
        :ui="INPUT_UI"
        @update:model-value="setY"
      />
    </div>

    <div class="flex min-w-0 items-center gap-1.5">
      <span class="text-muted w-3 shrink-0 text-xs font-medium" aria-hidden="true">{{
        t('editor.transform.widthShort')
      }}</span>
      <UInputNumber
        :model-value="width"
        :min="1"
        size="sm"
        class="min-w-0 flex-1"
        :aria-label="t('editor.transform.width', { unit })"
        :ui="INPUT_UI"
        @update:model-value="setWidth"
      />
    </div>
    <UTooltip
      v-if="ratioLocked !== undefined"
      :text="ratioLocked ? t('editor.transform.unlockRatio') : t('editor.transform.lockRatio')"
    >
      <UToggle
        :model-value="ratioLocked"
        :icon="ratioLocked ? 'i-lucide-link' : 'i-lucide-link-2-off'"
        size="xs"
        color="neutral"
        variant="ghost"
        active-color="primary"
        active-variant="soft"
        :aria-label="
          ratioLocked ? t('editor.transform.unlockRatio') : t('editor.transform.lockRatio')
        "
        @update:model-value="emit('toggleRatio', ratio)"
      />
    </UTooltip>
    <span v-else></span>
    <div class="flex min-w-0 items-center gap-1.5">
      <span class="text-muted w-3 shrink-0 text-xs font-medium" aria-hidden="true">{{
        t('editor.transform.heightShort')
      }}</span>
      <UInputNumber
        :model-value="height"
        :min="1"
        size="sm"
        class="min-w-0 flex-1"
        :aria-label="t('editor.transform.height', { unit })"
        :ui="INPUT_UI"
        @update:model-value="setHeight"
      />
    </div>

    <div v-if="rotation !== null" class="col-span-3 flex min-w-0 items-center gap-1.5">
      <UIcon name="i-lucide-rotate-cw" class="text-muted size-3 shrink-0" aria-hidden="true" />
      <UInputNumber
        :model-value="rotation"
        :min="-180"
        :max="180"
        size="sm"
        class="min-w-0 flex-1"
        :aria-label="t('editor.transform.rotationDeg')"
        :ui="INPUT_UI"
        @update:model-value="setRotation"
      />
    </div>
  </div>
</template>
