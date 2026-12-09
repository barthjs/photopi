<script setup lang="ts">
import { computed } from 'vue';

import type { LayoutElementRequest } from '@/api/types/layout';
import { useLayoutForm } from '@/composables/layout/useLayoutForm';

// One element on the paper, positioned in fractions of the paper, and the children of a group in their stacking order. Presses go to the canvas with the ID of the element that was hit,
// which decides what they select.
const props = defineProps<{
  element: LayoutElementRequest;
  // The size of the paper on screen before zooming, in pixels
  paperWidth: number;
  paperHeight: number;
  // Shows the element as printed, without the outline and number of a slot, and ignores the pointer
  preview: boolean;
  // Draws only the outline of a slot, so the preview underneath stays visible
  outlineOnly: boolean;
}>();

const emit = defineEmits<{
  down: [event: PointerEvent, id: string];
  dblclick: [id: string];
  context: [id: string];
}>();

const { editor, isHidden, isLocked } = useLayoutForm();
const { selection, sampleImage } = editor;

const boxStyle = computed(() => ({
  left: `${props.element.x * 100}%`,
  top: `${props.element.y * 100}%`,
  width: `${props.element.w * 100}%`,
  height: `${props.element.h * 100}%`,
}));

const locked = computed(() => isLocked(props.element.id));
</script>

<template>
  <template v-if="!isHidden(element.id)">
    <template v-if="element.group">
      <LayoutElementView
        v-for="child in element.group.children"
        :key="child.id"
        :element="child"
        :paper-width="paperWidth"
        :paper-height="paperHeight"
        :preview="preview"
        :outline-only="outlineOnly"
        @down="(event, id) => emit('down', event, id)"
        @dblclick="(id) => emit('dblclick', id)"
        @context="(id) => emit('context', id)"
      />
    </template>

    <!-- touch-none keeps a finger on an element from scrolling the page instead of dragging. -->
    <div
      v-else
      class="absolute touch-none select-none"
      :class="[
        preview
          ? 'pointer-events-none'
          : locked
            ? 'cursor-not-allowed'
            : 'cursor-grab active:cursor-grabbing',
      ]"
      :style="boxStyle"
      @pointerdown.left="emit('down', $event, element.id)"
      @dblclick="emit('dblclick', element.id)"
      @contextmenu="emit('context', element.id)"
    >
      <template v-if="element.slot">
        <div
          v-if="preview"
          class="bg-canvas-photo text-canvas-photo-icon flex size-full items-center justify-center overflow-hidden"
        >
          <img
            v-if="sampleImage.url.value"
            :src="sampleImage.url.value"
            alt=""
            class="size-full object-cover"
          />
          <UIcon v-else name="i-lucide-image" class="size-6" />
        </div>
        <div
          v-else
          class="flex size-full items-center justify-center overflow-hidden rounded-sm border-2 transition-colors"
          :class="[
            outlineOnly ? 'bg-transparent' : 'bg-canvas-paper/70 dark:bg-canvas-paper/10',
            locked ? 'border-dashed' : '',
            selection.has(element.id) ? 'border-primary' : 'border-default hover:border-primary/50',
          ]"
        >
          <img
            v-if="sampleImage.url.value && !outlineOnly"
            :src="sampleImage.url.value"
            alt=""
            class="pointer-events-none absolute inset-0 size-full object-cover"
            :style="{ opacity: sampleImage.opacity.value }"
          />
          <div v-if="!outlineOnly" class="text-muted relative flex flex-col items-center gap-1">
            <UIcon :name="locked ? 'i-lucide-lock' : 'i-lucide-image'" class="size-6" />
            <span class="text-xs font-medium">{{ element.slot.photoIndex }}</span>
          </div>
        </div>
      </template>
    </div>
  </template>
</template>
