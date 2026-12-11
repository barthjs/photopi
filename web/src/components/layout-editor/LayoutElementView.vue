<script setup lang="ts">
import { computed, ref, watch, watchEffect } from 'vue';

import { assetRepository } from '@/api/repositories/asset';
import type { LayoutElementRequest } from '@/api/types/layout';
import EditorTextView from '@/components/editor/EditorTextView.vue';
import { useLayoutForm } from '@/composables/layout/useLayoutForm';
import { fillPlaceholders } from '@/lib/editor/texts';

// One element on the paper, positioned in fractions of the paper and turned around its center,
// and the children of a group in their stacking order. Presses go to the canvas with the ID of the element
// that was hit, which decides what they select.
const props = defineProps<{
  element: LayoutElementRequest;
  // The size of the paper on screen before zooming, in pixels
  paperWidth: number;
  paperHeight: number;
  // Shows the element as printed, without the outline and number of a slot, and ignores the pointer
  preview: boolean;
  // Draws only the outline of a slot and leaves out texts and images, so the preview underneath stays visible
  outlineOnly: boolean;
}>();

const emit = defineEmits<{
  down: [event: PointerEvent, id: string];
  dblclick: [id: string];
  context: [id: string];
}>();

const { state, editor, files, placeholders, isHidden, isLocked } = useLayoutForm();
const { selection, sampleImage } = editor;

const boxStyle = computed(() => ({
  left: `${props.element.x * 100}%`,
  top: `${props.element.y * 100}%`,
  width: `${props.element.w * 100}%`,
  height: `${props.element.h * 100}%`,
  transform: props.element.rotationDeg ? `rotate(${props.element.rotationDeg}deg)` : undefined,
}));

const pxPerMm = computed(() => props.paperWidth / Math.max(state.paper.widthMM, 1));
const font = computed(() =>
  props.element.text ? files.fontOf(props.element.text.font) : undefined,
);

watchEffect(() => {
  if (props.element.text) void files.ensureFont(props.element.text.font);
});

const locked = computed(() => isLocked(props.element.id));

// Whether the file of an image could not load, which then shows a placeholder
const imageFailed = ref(false);
watch(
  () => props.element.image?.asset,
  () => {
    imageFailed.value = false;
  },
);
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

      <!-- Texts and images may be empty or transparent, so a faint outline shows where their box lies. -->
      <div
        v-if="!element.slot && !preview && !outlineOnly"
        class="pointer-events-none absolute inset-0 border border-dashed"
        :class="selection.has(element.id) ? 'border-primary' : 'border-default'"
      ></div>

      <EditorTextView
        v-if="element.text && !outlineOnly"
        :text="element.text"
        :content="fillPlaceholders(element.text.template, placeholders)"
        :width="element.w * paperWidth"
        :height="element.h * paperHeight"
        :px-per-mm="pxPerMm"
        :family="files.familyOf(element.text.font)"
        :measure="files.measureOf(element.text.font)"
        :ascent="font?.ascent"
        :descent="font?.descent"
      />

      <template v-if="element.image && !outlineOnly">
        <div
          v-if="imageFailed"
          class="bg-canvas-photo text-canvas-photo-icon flex size-full items-center justify-center"
        >
          <UIcon name="i-lucide-image-off" class="size-6" />
        </div>
        <img
          v-else
          :src="assetRepository.fileUrl(element.image.asset)"
          alt=""
          class="pointer-events-none size-full"
          :class="element.image.fit === 'cover' ? 'object-cover' : 'object-contain'"
          :style="{ opacity: element.image.opacity }"
          @error="imageFailed = true"
        />
      </template>
    </div>
  </template>
</template>
