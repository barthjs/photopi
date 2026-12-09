<script setup lang="ts">
import type { BoxCorner } from '@/composables/editor/useBoxDrag';
import type { Bounds, Size } from '@/lib/editor/geometry';

// The frames of the selected elements above the content, and around the selection that can move
// a frame with a handle at each corner, which scales it as a whole. Several selected elements also mark
// these bounds with a dashed outline. Presses on a frame pass through to the elements, only the handles take them.
// It lies in the box of the content, so every position is a share of the content size.
const props = defineProps<{
  // The space of each selected element in units of the content
  frames: Bounds[];
  // The bounds of the selection that can move, or null for one that cannot
  handles: Bounds | null;
  content: Size;
}>();

const emit = defineEmits<{
  cornerDown: [event: PointerEvent, corner: BoxCorner];
}>();

const corners: BoxCorner[] = ['nw', 'ne', 'sw', 'se'];

const cornerPositionClass: Record<BoxCorner, string> = {
  nw: 'left-0 top-0 -translate-x-1/2 -translate-y-1/2 cursor-nwse-resize',
  ne: 'right-0 top-0 translate-x-1/2 -translate-y-1/2 cursor-nesw-resize',
  sw: 'left-0 bottom-0 -translate-x-1/2 translate-y-1/2 cursor-nesw-resize',
  se: 'right-0 bottom-0 translate-x-1/2 translate-y-1/2 cursor-nwse-resize',
};

/** Returns where bounds in units of the content lie, in shares of the content. */
function boundsStyle(bounds: Bounds): Record<string, string> {
  return {
    left: `${(bounds.minX / props.content.width) * 100}%`,
    top: `${(bounds.minY / props.content.height) * 100}%`,
    width: `${((bounds.maxX - bounds.minX) / props.content.width) * 100}%`,
    height: `${((bounds.maxY - bounds.minY) / props.content.height) * 100}%`,
  };
}
</script>

<template>
  <div
    v-for="(frame, index) in frames"
    :key="index"
    class="ring-primary pointer-events-none absolute z-10 rounded-xs ring-2"
    :style="boundsStyle(frame)"
  ></div>
  <div
    v-if="handles"
    class="pointer-events-none absolute z-10"
    :class="{ 'outline-primary outline-1 outline-dashed': frames.length > 1 }"
    :style="boundsStyle(handles)"
  >
    <div
      v-for="corner in corners"
      :key="corner"
      class="bg-primary ring-canvas-handle-ring pointer-events-auto absolute size-3 touch-none rounded-full ring-2"
      :class="cornerPositionClass[corner]"
      @pointerdown.left.stop="emit('cornerDown', $event, corner)"
    ></div>
  </div>
</template>
