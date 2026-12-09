<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useLocalStorage } from '@vueuse/core';

import { usePointerDrag } from '@/composables/editor/usePointerDrag';
import { useBreakpoint } from '@/composables/ui/useBreakpoint';

// The studio beside the canvas of an editor, a flat column of panel groups like the studio of Affinity.
// From lg up, the handle on its left edge changes its width, which the browser keeps under storageKey,
// and a double click on the handle restores the default width. The column scrolls as a whole,
// and a panel group that fills the rest of it scrolls in itself. Below lg, it opens as a sheet.
const props = defineProps<{
  storageKey: string;
}>();

const open = defineModel<boolean>('open', {
  required: true,
});

defineSlots<{
  default: () => unknown;
}>();

const wide = useBreakpoint('lg');
// Below lg the sheet starts closed and opens whenever the button of the toolbar switches the sidebar,
// so a narrow screen does not open with the settings over the canvas.
const overlayOpen = ref(false);
watch(open, () => {
  if (!wide.value) overlayOpen.value = true;
});
// The width range of the sidebar in pixels of the screen, and the width it starts with
const MIN_WIDTH = 280;
const MAX_WIDTH = 640;
const DEFAULT_WIDTH = 352;

const { t } = useI18n();
const width = useLocalStorage(`${props.storageKey}.sidebarWidth`, DEFAULT_WIDTH);

let startWidth = DEFAULT_WIDTH;
const drag = usePointerDrag({
  onStart: () => {
    startWidth = width.value;
  },
  // The handle sits on the left edge, so moving the pointer to the left widens the sidebar
  onMove: (deltaX) => {
    width.value = clampWidth(startWidth - deltaX);
  },
});

const style = computed(() => ({
  '--sidebar-width': `${clampWidth(width.value)}px`,
}));

/** Starts changing the width with the primary pointer button. */
function onHandleDown(event: PointerEvent): void {
  if (event.button !== 0) return;
  event.preventDefault();
  drag.start(event);
}

/** Restores the default width. */
function resetWidth(): void {
  width.value = DEFAULT_WIDTH;
}

/** Keeps a width within the range of the sidebar. */
function clampWidth(value: number): number {
  return Math.min(MAX_WIDTH, Math.max(MIN_WIDTH, value));
}
</script>

<template>
  <div
    v-if="wide"
    v-show="open"
    class="bg-elevated border-default relative flex min-h-0 w-(--sidebar-width) shrink-0 flex-col rounded-md border"
    :style="style"
  >
    <div
      role="separator"
      aria-orientation="vertical"
      :aria-label="t('editor.resizeSidebar')"
      :aria-valuenow="width"
      :aria-valuemin="MIN_WIDTH"
      :aria-valuemax="MAX_WIDTH"
      class="hover:bg-primary/20 active:bg-primary/30 absolute inset-y-0 -left-3 z-10 w-3 cursor-col-resize touch-none rounded-full transition-colors"
      @pointerdown="onHandleDown"
      @dblclick="resetWidth"
    ></div>
    <div class="flex min-h-0 flex-1 flex-col overflow-y-auto">
      <slot />
    </div>
  </div>

  <UDrawer
    v-else
    v-model:open="overlayOpen"
    :title="t('editor.settings')"
    direction="bottom"
    :modal="false"
    :overlay="false"
    handle-only
    close
    :ui="{ content: 'max-h-[50svh]', container: 'p-0 gap-0', header: 'px-4 pb-2' }"
  >
    <template #body>
      <div class="flex flex-col">
        <slot />
      </div>
    </template>
  </UDrawer>
</template>
