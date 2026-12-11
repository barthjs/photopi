<script setup lang="ts">
import { computed, nextTick, ref, useTemplateRef } from 'vue';
import { useI18n } from 'vue-i18n';
import type { ContextMenuItem } from '@nuxt/ui';

import EditorCanvasFrame from '@/components/editor/EditorCanvasFrame.vue';
import EditorSelectionFrame from '@/components/editor/EditorSelectionFrame.vue';
import LayoutElementView from '@/components/layout-editor/LayoutElementView.vue';
import { EDITOR_SURFACE_ATTRIBUTE, useEditorCanvas } from '@/composables/editor/useEditorCanvas';
import type { EditorGrid, EditorViewOptions } from '@/composables/editor/useEditorWorkspace';
import { useAlignMenuItems } from '@/composables/editor/useAlignMenuItems';
import { useBoxDrag } from '@/composables/editor/useBoxDrag';
import { useRectangleDraw } from '@/composables/editor/useRectangleDraw';
import {
  LAYOUT_LIMITS,
  useLayoutForm,
  type ElementPlacement,
} from '@/composables/layout/useLayoutForm';
import type { Bounds } from '@/lib/editor/geometry';
import { gridTargets, mergeTargets } from '@/lib/editor/snap';
import { boxElements, elementBounds, elementFrame, type EditorFrame } from '@/lib/editor/boxes';
import { MM_PER_PT } from '@/lib/editor/texts';
import { isLayoutKind, layoutChildren } from '@/lib/layout/layoutElements';

// The paper of the active page as the editing canvas with the elements of the master above those of the page,
// with zoom and pan, the tools that create elements, editing a text in place, and the context menu of the selection.
const props = defineProps<{
  view: EditorViewOptions;
  grid: EditorGrid;
  // The tool the left button uses, select, hand, zoom, or a tool that draws a new element
  tool: string;
  // Shows the page as printed, without the view options, and blocks editing
  viewMode: boolean;
}>();

const emit = defineEmits<{
  // A tool that creates elements drew bounds or was clicked
  draw: [placement: ElementPlacement];
}>();

// The zoom range relative to the paper fitted into the viewport
const MIN_ZOOM = 0.25;
const MAX_ZOOM = 6;

// The free space around the fitted paper, which keeps it clear of the rulers
const CANVAS_PADDING = 32;

// The screen pixels per millimeter at 100 percent, the 96 pixels per inch of a screen
const PIXELS_PER_MM = 96 / 25.4;

const { t } = useI18n();
const form = useLayoutForm();
const { state, editor, pageElements, masterElements } = form;
const { selection, sampleImage } = editor;

// The paper is fitted into the viewport in millimeters. The size of the viewport comes from the flex layout of the page,
// not from the position in the window, so scrolling does not resize the paper.
const canvas = useEditorCanvas({
  guides: editor.guides,
  contentWidth: () => state.paper.widthMM,
  contentHeight: () => state.paper.heightMM,
  padding: CANVAS_PADDING,
  actualScale: PIXELS_PER_MM,
  minZoom: MIN_ZOOM,
  maxZoom: MAX_ZOOM,
  selection,
  // Locked and hidden elements keep their place, so the marquee leaves them out
  items: () =>
    form.levelElements.value.flatMap((element): [string, Bounds][] =>
      form.isLocked(element.id) || form.isHidden(element.id)
        ? []
        : [[element.id, elementBounds(element, layoutChildren, form.content.value)]],
    ),
  gesture: () => editor.dragging.value || draw.drawing.value !== null,
  viewMode: () => props.viewMode,
  panWithPrimary: () => props.tool === 'hand',
  zoomWithPrimary: () => props.tool === 'zoom',
});
const { viewport } = canvas;
const { zoom, pan, fitScale } = viewport;

const elementDrag = useBoxDrag(
  {
    snapping: () => props.view.snapping.value,
    toContent: viewport.clientToContent,
    scale: viewport.scale,
    // The guides only snap while the rulers show them, the grid while it shows
    guides: () =>
      mergeTargets(
        props.view.rulers.value
          ? editor.guides.targets()
          : {
              x: [],
              y: [],
            },
        gridShown.value
          ? gridTargets(form.content.value, minorStep.value)
          : {
              x: [],
              y: [],
            },
      ),
  },
  form.boxModel,
);

// The elements the canvas draws, the master above the page
const shownElements = computed(() => [...pageElements.value, ...masterElements.value]);

// The frames of the selected elements, a turned box as it lies, and the handles around the selection that can move
const selectionFrames = computed(() =>
  form.selectedElements.value.map((element) =>
    elementFrame(element, layoutChildren, form.content.value),
  ),
);
const handlesFrame = computed<EditorFrame | null>(() => {
  const bounds = form.movableBounds.value;
  if (!bounds) return null;
  return {
    bounds,
    rotationDeg: form.movableRotation.value ?? 0,
  };
});

// A tool that creates an element of a kind draws it on the canvas, a click places one in its default size
const creating = computed(
  () => isLayoutKind(props.tool) && !props.viewMode && form.canAdd(props.tool),
);
const draw = useRectangleDraw({
  toContent: viewport.clientToContent,
  onDraw: (bounds, start) =>
    emit('draw', {
      bounds,
      start,
    }),
});

// The distance of the minor lines of the grid, which elements snap to
const minorStep = computed(
  () => props.grid.step.value / Math.max(1, props.grid.subdivisions.value),
);

const gridShown = computed(() => props.view.grid.value && !props.viewMode);
const previewShown = computed(() => props.view.preview.value || props.viewMode);

// The paper is laid out at its fitted pixel size and only the zoom scales it,
// so text and borders inside keep their size on the screen at zoom 1.
const canvasDisplay = computed(() => ({
  width: state.paper.widthMM * fitScale.value,
  height: state.paper.heightMM * fitScale.value,
}));

// The grid lines keep one screen pixel at every zoom
const paperStyle = computed(() => ({
  width: `${canvasDisplay.value.width}px`,
  height: `${canvasDisplay.value.height}px`,
  transform: `translate(${pan.x}px, ${pan.y}px) scale(${zoom.value})`,
  transformOrigin: '0 0',
  '--grid-step': `${props.grid.step.value * fitScale.value}px`,
  '--grid-minor-step': `${minorStep.value * fitScale.value}px`,
  '--grid-line': `${1 / zoom.value}px`,
}));

// The safe margin as a frame inside the paper, in fractions of the paper
const safeMarginStyle = computed(() => {
  const margin = state.paper.safeMarginMM;
  return {
    left: `${(margin / state.paper.widthMM) * 100}%`,
    right: `${(margin / state.paper.widthMM) * 100}%`,
    top: `${(margin / state.paper.heightMM) * 100}%`,
    bottom: `${(margin / state.paper.heightMM) * 100}%`,
  };
});

// The bounds a tool draws, in fractions of the paper
const drawingStyle = computed(() => {
  const bounds = draw.drawing.value;
  if (!bounds) return null;
  return {
    left: `${(bounds.minX / state.paper.widthMM) * 100}%`,
    top: `${(bounds.minY / state.paper.heightMM) * 100}%`,
    width: `${((bounds.maxX - bounds.minX) / state.paper.widthMM) * 100}%`,
    height: `${((bounds.maxY - bounds.minY) / state.paper.heightMM) * 100}%`,
  };
});

const { alignMenuItems } = useAlignMenuItems();

// The actions on the selected elements, which a right click on the canvas offers
const contextItems = computed<ContextMenuItem[][]>(() => {
  const selected = form.selectedElements.value;
  const none = selected.length === 0;
  const single = selected.length === 1 ? selected[0] : undefined;
  return [
    [
      {
        label: t('pages.editor.context.copy'),
        icon: 'i-lucide-copy',
        disabled: none,
        onSelect: () => form.copyElements(),
      },
      {
        label: t('pages.editor.context.paste'),
        icon: 'i-lucide-clipboard-paste',
        onSelect: () => form.pasteElements(),
      },
      {
        label: t('pages.editor.context.duplicate'),
        icon: 'i-lucide-copy-plus',
        disabled: none,
        onSelect: () => form.duplicateElements(),
      },
    ],
    [
      {
        label: t('pages.editor.toggleLock'),
        icon: 'i-lucide-lock',
        disabled: none,
        onSelect: () => form.toggleLock(),
      },
      {
        label: t('pages.editor.context.hide'),
        icon: 'i-lucide-eye-off',
        disabled: none,
        onSelect: () => selected.forEach((element) => editor.visibility.toggle(element.id)),
      },
      {
        label: t('pages.editor.context.order'),
        icon: 'i-lucide-layers',
        disabled: none,
        children: (['front', 'forward', 'backward', 'back'] as const).map((step) => ({
          label: t(`pages.editor.stack.${step}`),
          onSelect: () => form.restack(step),
        })),
      },
      {
        label: t('pages.editor.allPages'),
        icon: 'i-lucide-files',
        type: 'checkbox',
        checked: single !== undefined && form.locate(single.id)?.scope === 'master',
        disabled: single === undefined || !form.canMoveToMaster(single.id),
        onSelect: () => single && form.toggleMaster(single.id),
      },
      {
        label: t('pages.editor.group'),
        icon: 'i-lucide-group',
        disabled: selected.length < 2,
        onSelect: () => form.groupSelection(),
      },
      {
        label: t('pages.editor.ungroup'),
        icon: 'i-lucide-ungroup',
        disabled: !selected.some((element) => element.group),
        onSelect: () => form.ungroupSelection(),
      },
      {
        label: t('editor.align.title'),
        icon: 'i-lucide-align-center-vertical',
        disabled: form.movableElements.value.length === 0,
        children: alignMenuItems(
          form.movableElements.value.length,
          form.alignSelection,
          form.distributeSelection,
        ),
      },
    ],
    [
      {
        label: t('common.remove'),
        icon: 'i-lucide-trash-2',
        color: 'error',
        disabled: none,
        onSelect: () => void form.removeSelected(),
      },
    ],
  ];
});

/** Selects the element a right click hit, unless it is selected already, so the menu acts on it. */
function onElementContext(id: string): void {
  const found = form.locate(id);
  if (!found) return;
  const path = [...found.location.ancestors, found.location.element];
  if (path.some((element) => selection.has(element.id))) return;
  form.pressElement(id, false);
}

// The text whose template is edited in a field on the canvas, opened by a double click
const editingId = ref<string | null>(null);
const editingText = computed(() => {
  if (editingId.value === null) return undefined;
  const element = form.locate(editingId.value)?.location.element;
  return element?.text ? element : undefined;
});
const textField = useTemplateRef<HTMLTextAreaElement>('textField');

// The field of the edited text draws in the font, size, color, and alignment of the text,
// so typing shows about where and how the text appears.
const editingStyle = computed(() => {
  const element = editingText.value;
  if (!element?.text) return {};
  const pxPerMm = canvasDisplay.value.width / Math.max(state.paper.widthMM, 1);
  return {
    left: `${element.x * 100}%`,
    top: `${element.y * 100}%`,
    width: `${element.w * 100}%`,
    height: `${element.h * 100}%`,
    transform: element.rotationDeg ? `rotate(${element.rotationDeg}deg)` : undefined,
    fontFamily: `'${form.files.familyOf(element.text.font)}', sans-serif`,
    fontSize: `${element.text.fontSizePt * MM_PER_PT * pxPerMm}px`,
    lineHeight: element.text.lineHeight,
    color: element.text.color,
    textAlign: element.text.alignX,
  };
});

/**
 * Enters the group a double click hit, or edits the text it reached in place,
 * so a text in a group takes a second double click once the group is entered.
 */
async function onElementDoubleClick(id: string): Promise<void> {
  const entered = form.enteredGroup.value;
  form.enterGroupAt(id);
  if (form.enteredGroup.value !== entered) return;
  const target = form.locate(selection.active.value ?? '')?.location.element;
  if (!target?.text || target.id !== id || form.isLocked(id)) return;
  editingId.value = id;
  await nextTick();
  textField.value?.focus();
}

/** Ends editing a text in place and records the change. */
function finishTextEdit(): void {
  if (editingId.value === null) return;
  editingId.value = null;
  editor.history.commit();
}

/** Fills the canvas with the selected elements. */
function zoomToSelection(): void {
  canvas.zoomToBounds(form.selectionBounds.value);
}

// The lines of the slots in the loupe, which magnifies the corner while resizing
const loupeSlots = computed(() =>
  pageElements.value
    .flatMap((element) => boxElements(element, layoutChildren))
    .filter((element) => element.slot),
);

defineExpose({
  actualZoom: canvas.actualZoom,
  dragging: canvas.dragging,
  zoomBy: viewport.zoomBy,
  resetZoom: viewport.resetZoom,
  zoomToActual: canvas.zoomToActual,
  zoomToSelection,
});
</script>

<template>
  <!--
    From lg up, the canvas takes the space the flex layout gives it.
    On narrow screens it has a fixed height, so the cards below stay reachable.
  -->
  <UContextMenu :items="contextItems" :disabled="viewMode || creating">
    <EditorCanvasFrame
      :canvas="canvas"
      :content="form.content.value"
      :feedback="elementDrag.feedback.value"
      unit="mm"
      :show-rulers="view.rulers.value"
      :show-guides="view.guides.value"
      :show-loupe="view.loupe.value && elementDrag.mode.value === 'resize'"
      :view-mode="viewMode"
      class="h-canvas min-h-72 lg:h-auto lg:min-h-0 lg:flex-1"
      :class="{ 'cursor-crosshair': creating }"
    >
      <div
        v-bind="{ [EDITOR_SURFACE_ATTRIBUTE]: '' }"
        class="bg-canvas-paper border-default dark:shadow-scrim/60 absolute top-0 left-0 rounded-sm border shadow-md"
        :class="{ 'layout-grid': gridShown }"
        :style="paperStyle"
      >
        <template v-if="previewShown">
          <LayoutElementView
            v-for="element in shownElements"
            :key="`preview-${element.id}`"
            :element="element"
            :paper-width="canvasDisplay.width"
            :paper-height="canvasDisplay.height"
            preview
            :outline-only="false"
          />
        </template>

        <template v-if="!viewMode">
          <LayoutElementView
            v-for="element in shownElements"
            :key="element.id"
            :element="element"
            :paper-width="canvasDisplay.width"
            :paper-height="canvasDisplay.height"
            :preview="false"
            :outline-only="view.preview.value"
            @down="elementDrag.startMove"
            @dblclick="onElementDoubleClick"
            @context="onElementContext"
          />

          <div
            v-if="state.paper.safeMarginMM > 0"
            class="border-warning pointer-events-none absolute border border-dashed"
            :style="safeMarginStyle"
          ></div>

          <EditorSelectionFrame
            :frames="selectionFrames"
            :handles="handlesFrame"
            :rotatable="form.movableRotation.value !== null"
            :content="form.content.value"
            @corner-down="elementDrag.startResize"
            @rotate-down="elementDrag.startRotate"
          />

          <div
            v-if="drawingStyle"
            class="border-primary bg-primary/10 pointer-events-none absolute z-30 border"
            :style="drawingStyle"
          ></div>

          <textarea
            v-if="editingText?.text"
            ref="textField"
            v-model="editingText.text.template"
            :maxlength="LAYOUT_LIMITS.template"
            :aria-label="t('editor.text.template')"
            class="bg-canvas-paper outline-primary absolute z-20 resize-none overflow-hidden p-0 outline-2"
            :style="editingStyle"
            @keydown.escape.stop="finishTextEdit"
            @blur="finishTextEdit"
            @pointerdown.stop
          ></textarea>
        </template>
      </div>

      <!-- A tool that creates elements takes every press on the canvas, so it draws instead of selecting. -->
      <div
        v-if="creating"
        class="absolute inset-0 z-30 cursor-crosshair touch-none"
        @pointerdown.left.stop="draw.startDraw"
      ></div>

      <template #loupe="{ strokeWidth }">
        <div class="bg-canvas-paper absolute inset-0"></div>
        <svg class="absolute inset-0 size-full overflow-visible">
          <template v-for="slot in loupeSlots" :key="slot.id">
            <image
              v-if="sampleImage.url.value"
              :href="sampleImage.url.value"
              :x="slot.x * state.paper.widthMM"
              :y="slot.y * state.paper.heightMM"
              :width="slot.w * state.paper.widthMM"
              :height="slot.h * state.paper.heightMM"
              preserveAspectRatio="xMidYMid slice"
              :opacity="sampleImage.opacity.value"
            />
            <rect
              :x="slot.x * state.paper.widthMM"
              :y="slot.y * state.paper.heightMM"
              :width="slot.w * state.paper.widthMM"
              :height="slot.h * state.paper.heightMM"
              class="loupe-outline"
              :stroke-width="strokeWidth"
            />
          </template>
        </svg>
      </template>
    </EditorCanvasFrame>
  </UContextMenu>
</template>

<style scoped>
/* The main lines of the grid and fainter minor lines between them, each one screen pixel wide. */
.layout-grid {
  background-size:
    var(--grid-step) var(--grid-step),
    var(--grid-step) var(--grid-step),
    var(--grid-minor-step) var(--grid-minor-step),
    var(--grid-minor-step) var(--grid-minor-step);
  background-image:
    linear-gradient(
      to right,
      var(--color-canvas-grid) var(--grid-line),
      transparent var(--grid-line)
    ),
    linear-gradient(
      to bottom,
      var(--color-canvas-grid) var(--grid-line),
      transparent var(--grid-line)
    ),
    linear-gradient(
      to right,
      color-mix(in oklab, var(--color-canvas-grid) 40%, transparent) var(--grid-line),
      transparent var(--grid-line)
    ),
    linear-gradient(
      to bottom,
      color-mix(in oklab, var(--color-canvas-grid) 40%, transparent) var(--grid-line),
      transparent var(--grid-line)
    );
}

.loupe-outline {
  fill: none;
  stroke: var(--ui-primary);
}
</style>
