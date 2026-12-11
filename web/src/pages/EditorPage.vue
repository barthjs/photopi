<script setup lang="ts">
import { computed, onMounted, ref, useTemplateRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import type { DropdownMenuItem } from '@nuxt/ui';
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router';

import type { AssetResponse } from '@/api/types/asset';
import EditorStudio from '@/components/editor/EditorStudio.vue';
import EditorToolColumn, { type EditorToolItem } from '@/components/editor/EditorToolColumn.vue';
import EditorToolbar from '@/components/editor/EditorToolbar.vue';
import LayoutCanvas from '@/components/layout-editor/LayoutCanvas.vue';
import LayoutContextBar from '@/components/layout-editor/LayoutContextBar.vue';
import LayoutDocumentModal from '@/components/layout-editor/LayoutDocumentModal.vue';
import LayoutNewModal from '@/components/layout-editor/LayoutNewModal.vue';
import LayoutHelpModal from '@/components/layout-editor/LayoutHelpModal.vue';
import LayoutPageTabs from '@/components/layout-editor/LayoutPageTabs.vue';
import LayoutLayersPanel from '@/components/layout-editor/LayoutLayersPanel.vue';
import LayoutTransformPanel from '@/components/layout-editor/LayoutTransformPanel.vue';
import DocsLink from '@/components/system/DocsLink.vue';
import type { Form, FormErrorEvent, FormSchema } from '@nuxt/ui';
import { useEditorShortcuts } from '@/composables/editor/useEditorShortcuts';
import { useEditorWorkspace } from '@/composables/editor/useEditorWorkspace';
import type { FormErrorTarget } from '@/composables/form/useFormValidation';
import { provideLayoutForm, type ElementPlacement } from '@/composables/layout/useLayoutForm';
import { useSaveShortcut, type SubmitTarget } from '@/composables/form/useSaveShortcut';
import { usePasteUpload } from '@/composables/ui/usePasteUpload';
import { useShortcutLabels } from '@/composables/ui/useShortcutLabels';
import { useUnloadGuard } from '@/composables/ui/useUnloadGuard';
import { EDITOR_SHORTCUTS, shortcutKeys } from '@/lib/editor/shortcuts';
import { FORM_VALIDATE_ON } from '@/lib/form/validation';
import { LAYOUT_EDITOR_SHORTCUTS } from '@/lib/layout/layoutEditorShortcuts';
import { isLayoutKind, layoutSlots } from '@/lib/layout/layoutElements';
import { layoutMenuItems } from '@/lib/layout/layoutItems';
import { replaceRouteQuery } from '@/lib/ui/routeQuery';
import { shortcutDefinition } from '@/lib/ui/shortcuts';

// How far the arrow keys move the selected elements
const NUDGE_STEP_MM = 1;
const NUDGE_STEP_LARGE_MM = 10;

// The zoom factor of one click on the zoom buttons
const ZOOM_STEP = 1.25;

// The distance of the lines of the grid until the user sets another one
const GRID_STEP_MM = 10;

const { t } = useI18n();
const { keyLabels } = useShortcutLabels();
const route = useRoute();
const router = useRouter();

const form = useTemplateRef<FormErrorTarget & SubmitTarget & Pick<Form<FormSchema>, 'getErrors'>>(
  'form',
);
const canvas = useTemplateRef<InstanceType<typeof LayoutCanvas>>('canvas');
const layout = provideLayoutForm(form);
const { state, editor } = layout;
const { selection, history, sampleImage } = editor;

// The view mode shows the page as printed, with the sample photo or placeholders in the slots.
// A drag or a marquee keeps the keys from changing the slots under the pointer.
const workspace = useEditorWorkspace({
  storageKey: 'layoutEditor',
  onEnterViewMode: () => layout.clearSelection(),
  onEscape: () => layout.clearSelection(),
  onTab: (step) => selection.selectNext(step),
  busy: () => canvas.value?.dragging ?? false,
  gridStep: GRID_STEP_MM,
});
const { sidebarOpen, viewMode, helpOpen, fullscreen, whenEditing, tool } = workspace;

// The hidden file input that picks the sample photo of the layout
const imageInput = useTemplateRef<HTMLInputElement>('imageInput');

// Another layout starts fitted, since the zoom and the pan of the last one rarely suit it
watch(
  () => layout.openCount.value,
  () => canvas.value?.resetZoom(),
);

// The URL keeps the name of the stored layout, so a reload shows it again
watch(
  () => layout.savedName.value,
  (name) => {
    void replaceRouteQuery(route, router, (query) => {
      const next = {
        ...query,
      };
      if (name) next.name = name;
      else delete next.name;
      return next;
    });
  },
);

/** Switches to another layout. */
function onSelectLayout(name: unknown): void {
  if (typeof name !== 'string' || !name) return;
  void layout.selectLayout(name);
}

onMounted(async () => {
  void layout.files.load();
  void layout.loadEventName();
  await layout.loadLayouts();
  const queryName = route.query.name;
  if (typeof queryName === 'string' && layout.layouts.value.some((l) => l.name === queryName)) {
    await layout.selectLayout(queryName);
  } else {
    await layout.showFirstLayout();
  }
});

const { kbds: saveKbds } = useSaveShortcut(
  form,
  () => !layout.hasEmptyPage.value && !layout.saving.value,
);

// Saving a draft creates the layout, so the button names that
const saveLabel = computed(() => (layout.isDraft.value ? t('common.create') : t('common.save')));

/** Shows the chosen file as the sample photo and keeps it for the layout. */
function onImageChange(event: Event): void {
  const input = event.target;
  if (!(input instanceof HTMLInputElement)) return;
  const file = input.files?.[0] ?? null;
  // Reset the input so choosing the same file again triggers another change
  input.value = '';
  if (file) void layout.setSampleImage(file);
}

// The digit keys select the slot of the active page that shows the photo with the number
const slotShortcuts = Object.fromEntries(
  ['1', '2', '3', '4', '5', '6', '7', '8', '9'].map((digit) => [
    digit,
    whenEditing(() => {
      const slot = layoutSlots({
        pages: [
          {
            elements: layout.pageElements.value,
          },
        ],
      }).find((element) => element.slot?.photoIndex === Number(digit));
      if (slot) layout.selectLayer(slot.id, false);
    }),
  ]),
);

useEditorShortcuts({
  workspace,
  history,
  canvas: () => canvas.value,
  selectAll: () => selection.selectAll(),
  pickImage: () => imageInput.value?.click(),
  nudge: layout.nudgeElements,
  nudgeStep: NUDGE_STEP_MM,
  nudgeStepLarge: NUDGE_STEP_LARGE_MM,
  extra: {
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.copy)]: whenEditing(() => layout.copyElements()),
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.paste)]: whenEditing(() => layout.pasteElements()),
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.duplicate)]: whenEditing(() =>
      layout.duplicateElements(),
    ),
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.slotTool)]: whenEditing(() => {
      if (layout.canAdd('slot')) tool.value = 'slot';
    }),
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.textTool)]: whenEditing(() => {
      if (layout.canAdd('text')) tool.value = 'text';
    }),
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.imageTool)]: whenEditing(() => {
      if (layout.canAdd('image')) assetInput.value?.click();
    }),
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.copyProperties)]: whenEditing(() =>
      layout.copyProperties(),
    ),
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.pasteProperties)]: whenEditing(() =>
      layout.pasteProperties(),
    ),
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.documentSetup)]: () => {
      layout.documentSetupOpen.value = true;
    },
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.remove)]: whenEditing(
      () => void layout.removeSelected(),
    ),
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.removeAlternative)]: whenEditing(
      () => void layout.removeSelected(),
    ),
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.lock)]: whenEditing(() => layout.toggleLock()),
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.group)]: whenEditing(() => layout.groupSelection()),
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.ungroup)]: whenEditing(() =>
      layout.ungroupSelection(),
    ),
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.bringForward)]: whenEditing(() =>
      layout.restack('forward'),
    ),
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.sendBackward)]: whenEditing(() =>
      layout.restack('backward'),
    ),
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.bringToFront)]: whenEditing(() =>
      layout.restack('front'),
    ),
    [shortcutDefinition(LAYOUT_EDITOR_SHORTCUTS.sendToBack)]: whenEditing(() =>
      layout.restack('back'),
    ),
    ...slotShortcuts,
  },
});

// The image the image tool places, uploaded when the tool is chosen
const pendingAsset = ref<AssetResponse | null>(null);
// The hidden file input that uploads an image for the image tool
const assetInput = useTemplateRef<HTMLInputElement>('assetInput');

/** Chooses the image tool with an image to place. */
function chooseImageTool(asset: AssetResponse): void {
  pendingAsset.value = asset;
  tool.value = 'image';
}

// The tools of the canvas, selecting, moving the canvas, zooming, and drawing a new slot, text, or image
const tools = computed<EditorToolItem[]>(() => [
  {
    value: 'select',
    icon: 'i-lucide-mouse-pointer-2',
    label: t('editor.tools.select'),
    kbds: keyLabels(shortcutKeys(EDITOR_SHORTCUTS.selectTool)),
  },
  {
    value: 'hand',
    icon: 'i-lucide-hand',
    label: t('editor.tools.hand'),
    tooltip: t('editor.tools.handTooltip'),
    kbds: keyLabels(shortcutKeys(EDITOR_SHORTCUTS.handTool)),
  },
  {
    value: 'zoom',
    icon: 'i-lucide-zoom-in',
    label: t('editor.tools.zoom'),
    kbds: keyLabels(shortcutKeys(EDITOR_SHORTCUTS.zoomTool)),
  },
  {
    value: 'slot',
    icon: 'i-lucide-square-plus',
    label: t('pages.editor.addSlot'),
    kbds: keyLabels(shortcutKeys(LAYOUT_EDITOR_SHORTCUTS.slotTool)),
    disabled: !layout.canAdd('slot'),
  },
  {
    value: 'text',
    icon: 'i-lucide-type',
    label: t('pages.editor.addText'),
    kbds: keyLabels(shortcutKeys(LAYOUT_EDITOR_SHORTCUTS.textTool)),
    disabled: !layout.canAdd('text'),
  },
  {
    value: 'image',
    icon: 'i-lucide-image-plus',
    label: t('pages.editor.addImage'),
    kbds: keyLabels(shortcutKeys(LAYOUT_EDITOR_SHORTCUTS.imageTool)),
    disabled: !layout.canAdd('image'),
    action: () => assetInput.value?.click(),
  },
]);

// A page that takes no further element of the kind of the chosen tool gives way to selecting
watch(
  () => isLayoutKind(tool.value) && !layout.canAdd(tool.value),
  (full) => {
    if (full) tool.value = 'select';
  },
);

/** Creates the element of the chosen tool where it was drawn or clicked, then goes back to selecting. */
function onDraw(placement: ElementPlacement): void {
  if (tool.value === 'slot') layout.addSlot(placement);
  if (tool.value === 'text') layout.addText(placement);
  if (tool.value === 'image' && pendingAsset.value) layout.addImage(pendingAsset.value, placement);
  tool.value = 'select';
}

/** Uploads the chosen image and chooses the image tool with it. */
async function onAssetChange(event: Event): Promise<void> {
  const input = event.target;
  if (!(input instanceof HTMLInputElement)) return;
  const file = input.files?.[0] ?? null;
  // Resetting the input lets choosing the same file again trigger another change
  input.value = '';
  if (file) await placeAsset(file);
}

/** Uploads an image and chooses the image tool with it. */
async function placeAsset(file: File): Promise<void> {
  const asset = await layout.files.uploadAsset(file);
  if (asset) chooseImageTool(asset);
}

// The form around the hidden file inputs is the page
const page = computed(() => assetInput.value?.parentElement);

// A pasted image uploads like one chosen for the image tool
usePasteUpload(
  page,
  (file) => void placeAsset(file),
  'image/png,image/jpeg',
  () => !viewMode.value && layout.canAdd('image') && !layout.files.uploadingAsset.value,
);

// The actions on the whole layout in the file menu of the toolbar
const importInput = useTemplateRef<HTMLInputElement>('importInput');
const fileItems = computed<DropdownMenuItem[][]>(() => [
  [
    {
      label: t('pages.editor.new'),
      icon: 'i-lucide-plus',
      onSelect: () => layout.newLayout(),
    },
    {
      label: t('pages.editor.import'),
      icon: 'i-lucide-file-up',
      onSelect: () => importInput.value?.click(),
    },
    {
      label: t('pages.editor.download'),
      icon: 'i-lucide-file-down',
      onSelect: () => layout.downloadLayout(),
    },
  ],
  [
    {
      label: t('common.delete'),
      icon: 'i-lucide-trash-2',
      color: 'error',
      disabled: !layout.savedName.value,
      onSelect: () => void layout.deleteLayout(),
    },
  ],
]);

/** Opens the chosen layout file as a new layout. */
function onImportChange(event: Event): void {
  const input = event.target;
  if (!(input instanceof HTMLInputElement)) return;
  const file = input.files?.[0] ?? null;
  // Reset the input so choosing the same file again triggers another change
  input.value = '';
  if (file) void layout.importLayout(file);
}

// The fields of the document setup, whose errors open it, since they are out of sight in a closed dialog
const DOCUMENT_FIELDS = ['name', 'description', 'paper.'];

/** Opens the document setup when one of its fields has an error. */
function showDocumentErrors(names: (string | undefined)[]): void {
  if (names.some((name) => DOCUMENT_FIELDS.some((field) => name?.startsWith(field)))) {
    layout.documentSetupOpen.value = true;
  }
}

/** Saves the layout and shows the document setup if the server rejected one of its fields. */
async function onSubmit(): Promise<void> {
  await layout.saveLayout();
  showDocumentErrors(form.value?.getErrors().map((error) => error.name) ?? []);
}

/** Shows the document setup if the check before saving found an error in one of its fields. */
function onError(event: FormErrorEvent): void {
  showDocumentErrors(event.errors.map((error) => error.name));
}

useUnloadGuard(() => layout.isDirty.value);

onBeforeRouteLeave(async () => layout.confirmDiscard());
</script>

<template>
  <!--
    From lg up, the admin layout gives the page the height of its panel, so the canvas size follows
    the layout and not the scroll position. Below lg, the canvas and the tools stack and the page scrolls.
    In fullscreen, the workspace covers the page, so the admin header and the navigation are out of the way.
  -->
  <UForm
    ref="form"
    :validate-on="FORM_VALIDATE_ON"
    :state="state"
    :validate="layout.validate"
    class="bg-default flex flex-col gap-2 lg:min-h-0 lg:flex-1"
    :class="{
      'fixed inset-0 z-50 overflow-y-auto p-3 lg:overflow-hidden': fullscreen.isFullscreen.value,
    }"
    @submit="onSubmit"
    @error="onError"
  >
    <input ref="imageInput" type="file" accept="image/*" class="hidden" @change="onImageChange" />
    <input
      ref="assetInput"
      type="file"
      accept="image/png,image/jpeg"
      class="hidden"
      @change="onAssetChange"
    />
    <input
      ref="importInput"
      type="file"
      accept=".json,application/json"
      class="hidden"
      @change="onImportChange"
    />

    <EditorToolbar
      :workspace="workspace"
      :history="history"
      :zoom="canvas?.actualZoom ?? 1"
      :has-selection="selection.selected.value.size > 0"
      :align-count="layout.movableElements.value.length"
      :image="sampleImage"
      :image-label="t('pages.editor.sampleImage')"
      :guides="editor.guides"
      unit="mm"
      @zoom-in="canvas?.zoomBy(ZOOM_STEP)"
      @zoom-out="canvas?.zoomBy(1 / ZOOM_STEP)"
      @reset-zoom="canvas?.resetZoom()"
      @zoom-to-selection="canvas?.zoomToSelection()"
      @zoom-to="(factor) => canvas?.zoomToActual(factor)"
      @align="layout.alignSelection"
      @distribute="layout.distributeSelection"
      @pick-image="imageInput?.click()"
      @clear-image="void layout.setSampleImage(null)"
    >
      <template #document>
        <UDropdownMenu :items="fileItems" :content="{ align: 'start' }">
          <UButton
            :label="t('pages.editor.file')"
            icon="i-lucide-file"
            trailing-icon="i-lucide-chevron-down"
            size="sm"
            color="neutral"
            variant="ghost"
            :ui="{ label: 'hidden md:inline' }"
            :aria-label="t('pages.editor.file')"
          />
        </UDropdownMenu>
        <UTooltip
          :text="t('pages.editor.documentSetup')"
          :kbds="keyLabels(shortcutKeys(LAYOUT_EDITOR_SHORTCUTS.documentSetup))"
        >
          <UButton
            :label="t('pages.editor.document')"
            icon="i-lucide-file-cog"
            size="sm"
            color="neutral"
            variant="ghost"
            :ui="{ label: 'hidden md:inline' }"
            :aria-label="t('pages.editor.documentSetup')"
            @click="layout.documentSetupOpen.value = true"
          />
        </UTooltip>
        <USelectMenu
          :model-value="layout.savedName.value ?? undefined"
          value-key="name"
          label-key="name"
          :items="layoutMenuItems(layout.layouts.value)"
          :loading="layout.loadingList.value"
          :placeholder="t('pages.editor.selectPlaceholder')"
          :aria-label="t('pages.editor.selectLabel')"
          size="sm"
          class="min-w-0 flex-1 lg:w-56 lg:flex-none"
          @update:model-value="onSelectLayout"
        >
          <!-- A draft is not in the list yet, so the menu names it and marks it instead of showing the placeholder. -->
          <template v-if="layout.isDraft.value" #default>
            <span class="flex min-w-0 items-center gap-2">
              <span class="truncate">{{ state.name || t('pages.editor.newLayout') }}</span>
              <UBadge :label="t('pages.editor.draft')" color="info" size="sm" />
            </span>
          </template>
        </USelectMenu>
        <DocsLink page="editor" />
      </template>

      <template #actions>
        <UButton
          v-if="layout.isDirty.value"
          :label="t('common.reset')"
          :aria-label="t('common.reset')"
          icon="i-lucide-rotate-ccw"
          size="sm"
          color="neutral"
          variant="outline"
          :ui="{ label: 'hidden sm:inline' }"
          @click="layout.resetChanges"
        />
        <UTooltip :text="saveLabel" :kbds="saveKbds">
          <UButton
            type="submit"
            :label="saveLabel"
            :aria-label="saveLabel"
            icon="i-lucide-save"
            size="sm"
            :ui="{ label: 'hidden sm:inline' }"
            :loading="layout.saving.value"
            :disabled="layout.hasEmptyPage.value"
          />
        </UTooltip>
      </template>
    </EditorToolbar>

    <LayoutContextBar />

    <div class="flex flex-col gap-2 lg:min-h-0 lg:flex-1 lg:flex-row">
      <EditorToolColumn
        v-model="tool"
        :tools="tools"
        :disabled="viewMode"
        class="order-1 lg:order-none"
      >
        <div class="bg-accented mx-1 h-5 w-px self-center lg:hidden"></div>
        <UButton
          icon="i-lucide-sliders-horizontal"
          size="sm"
          color="neutral"
          variant="ghost"
          :aria-label="t('editor.settings')"
          class="lg:hidden"
          @click="workspace.toggle(workspace.sidebarOpen)"
        />
      </EditorToolColumn>

      <!--
        Below lg, the column dissolves into the rows of the page, so the tools come right after the canvas,
        where a finger or the wheel over the canvas does not have to scroll past them.
        The page tabs stay above the canvas on every width.
      -->
      <div class="contents lg:flex lg:min-h-0 lg:min-w-0 lg:flex-1 lg:flex-col lg:gap-2">
        <LayoutPageTabs />
        <LayoutCanvas
          ref="canvas"
          :view="workspace.view"
          :grid="workspace.grid"
          :tool="tool"
          :view-mode="viewMode"
          @draw="onDraw"
        />
      </div>

      <EditorStudio v-model:open="sidebarOpen" storage-key="layoutEditor" class="order-3">
        <LayoutTransformPanel />
        <LayoutLayersPanel />
      </EditorStudio>
    </div>

    <LayoutDocumentModal />
    <LayoutNewModal />
    <LayoutHelpModal v-model:open="helpOpen" />
  </UForm>
</template>
