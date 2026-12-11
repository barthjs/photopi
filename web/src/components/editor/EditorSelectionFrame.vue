<script setup lang="ts">
import type { BoxCorner } from '@/composables/editor/useBoxDrag';
import type { EditorFrame } from '@/lib/editor/boxes';
import type { Size } from '@/lib/editor/geometry';

// The frames of the selected elements above the content, and around the selection that can move
// a frame with a handle at each corner, which scales it as a whole. A selection that turns has a handle above it
// that turns it. Several selected elements also mark these bounds with a dashed outline.
// Presses on a frame pass through to the elements, only the handles take them. The handles serve the pointer,
// the keyboard reaches the same changes through the transform fields.
// It lies in the box of the content, so every position is a share of the content size.
const props = defineProps<{
  // The space of each selected element in units of the content
  frames: EditorFrame[];
  // The frame of the selection that can move, or null for one that cannot
  handles: EditorFrame | null;
  // Whether the selection that can move turns with a handle
  rotatable: boolean;
  content: Size;
}>();

const emit = defineEmits<{
  cornerDown: [event: PointerEvent, corner: BoxCorner];
  rotateDown: [event: PointerEvent];
}>();

const corners: BoxCorner[] = ['nw', 'ne', 'sw', 'se'];

const cornerPositionClass: Record<BoxCorner, string> = {
  nw: 'left-0 top-0 -translate-x-1/2 -translate-y-1/2 cursor-nwse-resize',
  ne: 'right-0 top-0 translate-x-1/2 -translate-y-1/2 cursor-nesw-resize',
  sw: 'left-0 bottom-0 -translate-x-1/2 translate-y-1/2 cursor-nesw-resize',
  se: 'right-0 bottom-0 translate-x-1/2 translate-y-1/2 cursor-nwse-resize',
};

/** Returns where a frame in units of the content lies, in shares of the content. */
function frameStyle(frame: EditorFrame): Record<string, string | undefined> {
  const { bounds } = frame;
  return {
    left: `${(bounds.minX / props.content.width) * 100}%`,
    top: `${(bounds.minY / props.content.height) * 100}%`,
    width: `${((bounds.maxX - bounds.minX) / props.content.width) * 100}%`,
    height: `${((bounds.maxY - bounds.minY) / props.content.height) * 100}%`,
    transform: frame.rotationDeg ? `rotate(${frame.rotationDeg}deg)` : undefined,
  };
}
</script>

<template>
  <div
    v-for="(frame, index) in frames"
    :key="index"
    class="ring-primary pointer-events-none absolute z-10 rounded-xs ring-2"
    :style="frameStyle(frame)"
  ></div>
  <div
    v-if="handles"
    class="pointer-events-none absolute z-10"
    :class="{ 'outline-primary outline-1 outline-dashed': frames.length > 1 }"
    :style="frameStyle(handles)"
  >
    <div
      v-for="corner in corners"
      :key="corner"
      class="bg-primary ring-canvas-handle-ring pointer-events-auto absolute size-3 touch-none rounded-full ring-2"
      :class="cornerPositionClass[corner]"
      @pointerdown.left.stop="emit('cornerDown', $event, corner)"
    ></div>
    <template v-if="rotatable">
      <div class="bg-primary absolute bottom-full left-1/2 h-4 w-0.5 -translate-x-1/2"></div>
      <div
        class="bg-default ring-primary pointer-events-auto absolute bottom-full left-1/2 mb-4 size-3 -translate-x-1/2 cursor-grab touch-none rounded-full ring-2"
        @pointerdown.left.stop="emit('rotateDown', $event)"
      ></div>
    </template>
  </div>
</template>
