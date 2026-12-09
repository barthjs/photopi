<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import type { DropdownMenuItem } from '@nuxt/ui';

import EditorAlignMenu from '@/components/editor/EditorAlignMenu.vue';
import EditorGridControl from '@/components/editor/EditorGridControl.vue';
import EditorImageControl from '@/components/editor/EditorImageControl.vue';
import type { BackgroundImage } from '@/composables/editor/useBackgroundImage';
import type { EditorGuides } from '@/composables/editor/useEditorGuides';
import type { EditorViewOptions, EditorWorkspace } from '@/composables/editor/useEditorWorkspace';
import type { History } from '@/composables/editor/useHistory';
import { useShortcutLabels } from '@/composables/ui/useShortcutLabels';
import type { AlignEdge, DistributeAxis } from '@/lib/editor/align';
import { EDITOR_SHORTCUTS, shortcutKeys, type EditorShortcut } from '@/lib/editor/shortcuts';

// The toolbar above the canvas of an editor. The help comes first, then the document slot with the file menu,
// the document setup, and the choice of the document, then undo, redo, the zoom, and the zoom to the selection.
// The second group holds the magnets, the menu of the view options, the grid, the tools of the editor in the default slot,
// the alignment, and the image, and on the right the view mode, the fullscreen mode, the studio, and saving.
// A group that does not fit beside the first one takes its own row, and its buttons wrap where even that row is too narrow.
// Every tooltip names its shortcut. The view mode hides the view options, so their controls are disabled meanwhile.
const props = defineProps<{
  workspace: EditorWorkspace;
  history: History;
  // The zoom relative to the actual size of the content
  zoom: number;
  // Whether items are selected that the zoom to the selection can show
  hasSelection: boolean;
  // The number of selected items that can move, which the alignment works on
  alignCount: number;
  image: BackgroundImage;
  // What the editor calls its image
  imageLabel: string;
  guides: EditorGuides;
  // The unit of the content, which the grid is set in, such as "px" or "mm"
  unit: string;
  // View options of the editor that follow the common ones in the view menu
  extraViewItems?: DropdownMenuItem[];
}>();

const emit = defineEmits<{
  zoomIn: [];
  zoomOut: [];
  resetZoom: [];
  zoomToSelection: [];
  // Zooms to a share of the actual size, such as 1 for 100 percent
  zoomTo: [factor: number];
  align: [edge: AlignEdge];
  distribute: [axis: DistributeAxis];
  pickImage: [];
  clearImage: [];
}>();

defineSlots<{
  document?: () => unknown;
  default?: () => unknown;
  actions?: () => unknown;
}>();

const { t, locale } = useI18n();
const { keyLabels } = useShortcutLabels();

// The zoom levels the menu at the zoom offers, as shares of the actual size
const ZOOM_LEVELS = [0.25, 0.5, 1, 2, 4];

/** Formats a share as a percentage in the language of the page. */
function percent(value: number): string {
  return new Intl.NumberFormat(locale.value, {
    style: 'percent',
    maximumFractionDigits: 0,
  }).format(value);
}

const zoomItems = computed<DropdownMenuItem[][]>(() => [
  ZOOM_LEVELS.map((level) => ({
    label: percent(level),
    onSelect: () => emit('zoomTo', level),
  })),
  [
    {
      label: t('editor.resetZoom'),
      icon: 'i-lucide-maximize',
      kbds: kbds('resetZoom'),
      onSelect: () => emit('resetZoom'),
    },
    {
      label: t('editor.zoomToSelection'),
      icon: 'i-lucide-scan-search',
      kbds: kbds('zoomToSelection'),
      disabled: !props.hasSelection,
      onSelect: () => emit('zoomToSelection'),
    },
  ],
]);

const viewMode = computed(() => props.workspace.viewMode.value);
const sidebar = computed(() => props.workspace.sidebarOpen.value);
const fullscreen = computed(() => props.workspace.fullscreen.isFullscreen.value);

/** Returns the key labels of an editor shortcut for a tooltip. */
function kbds(shortcut: EditorShortcut): string[] {
  return keyLabels(shortcutKeys(EDITOR_SHORTCUTS[shortcut]));
}

// The view options in the order of the menu, with their icons. The magnets have a button of their own as well,
// since they are switched most often.
const VIEW_OPTIONS: { key: keyof EditorViewOptions; icon: string }[] = [
  {
    key: 'grid',
    icon: 'i-lucide-grid-3x3',
  },
  {
    key: 'guides',
    icon: 'i-lucide-crosshair',
  },
  {
    key: 'rulers',
    icon: 'i-lucide-ruler',
  },
  {
    key: 'loupe',
    icon: 'i-lucide-search',
  },
  {
    key: 'preview',
    icon: 'i-lucide-eye',
  },
  {
    key: 'snapping',
    icon: 'i-lucide-magnet',
  },
];

const viewItems = computed<DropdownMenuItem[][]>(() => [
  [
    ...VIEW_OPTIONS.map<DropdownMenuItem>((option) => ({
      label: t(`editor.view.${option.key}`),
      icon: option.icon,
      type: 'checkbox' as const,
      checked: props.workspace.view[option.key].value,
      kbds: kbds(option.key),
      onUpdateChecked: () => props.workspace.toggle(props.workspace.view[option.key]),
      // The menu stays open, so several options can be switched in a row
      onSelect: (event: Event) => event.preventDefault(),
    })),
    ...(props.extraViewItems ?? []),
  ],
  [
    {
      label: t('editor.guideLines.clear'),
      icon: 'i-lucide-eraser',
      disabled: props.guides.lines.value.length === 0,
      onSelect: () => props.guides.clear(),
    },
  ],
]);
</script>

<template>
  <div class="bg-elevated border-default flex flex-wrap items-center gap-1 rounded-md border p-1">
    <div class="flex min-w-0 flex-1 items-center gap-1 lg:flex-none">
      <UTooltip :text="t('editor.help')" :kbds="kbds('help')">
        <UButton
          icon="i-lucide-circle-help"
          size="sm"
          color="neutral"
          variant="ghost"
          :aria-label="t('editor.help')"
          @click="workspace.openHelp()"
        />
      </UTooltip>
      <div class="bg-accented mx-1 hidden h-5 w-px shrink-0 sm:block"></div>
      <div v-if="$slots.document" class="flex min-w-0 flex-1 items-center gap-1 lg:flex-none">
        <slot name="document" />
      </div>
    </div>

    <div
      class="order-last flex basis-full items-center gap-1 overflow-x-auto lg:order-none lg:grow lg:basis-auto lg:flex-wrap lg:overflow-visible"
    >
      <div class="bg-accented mx-1 hidden h-5 w-px shrink-0 lg:block"></div>
      <UTooltip :text="t('editor.undo')" :kbds="kbds('undo')">
        <UButton
          icon="i-lucide-undo-2"
          size="sm"
          color="neutral"
          variant="ghost"
          :aria-label="t('editor.undo')"
          :disabled="!history.canUndo.value"
          @click="history.undo()"
        />
      </UTooltip>
      <UTooltip :text="t('editor.redo')" :kbds="kbds('redo')">
        <UButton
          icon="i-lucide-redo-2"
          size="sm"
          color="neutral"
          variant="ghost"
          :aria-label="t('editor.redo')"
          :disabled="!history.canRedo.value"
          @click="history.redo()"
        />
      </UTooltip>

      <div class="bg-accented mx-1 h-5 w-px shrink-0"></div>

      <UTooltip :text="t('editor.zoomOut')" :kbds="kbds('zoomOut')">
        <UButton
          icon="i-lucide-zoom-out"
          size="sm"
          color="neutral"
          variant="ghost"
          :aria-label="t('editor.zoomOut')"
          @click="emit('zoomOut')"
        />
      </UTooltip>
      <UDropdownMenu :items="zoomItems" :content="{ align: 'start' }">
        <UButton
          :label="percent(zoom)"
          size="sm"
          color="neutral"
          variant="ghost"
          class="w-16 shrink-0 justify-center tabular-nums"
          :aria-label="t('editor.zoomLevel')"
        />
      </UDropdownMenu>
      <UTooltip :text="t('editor.zoomIn')" :kbds="kbds('zoomIn')">
        <UButton
          icon="i-lucide-zoom-in"
          size="sm"
          color="neutral"
          variant="ghost"
          :aria-label="t('editor.zoomIn')"
          @click="emit('zoomIn')"
        />
      </UTooltip>
      <UTooltip :text="t('editor.resetZoom')" :kbds="kbds('resetZoom')">
        <UButton
          icon="i-lucide-maximize"
          size="sm"
          color="neutral"
          variant="ghost"
          :aria-label="t('editor.resetZoom')"
          @click="emit('resetZoom')"
        />
      </UTooltip>
      <UTooltip :text="t('editor.zoomToSelection')" :kbds="kbds('zoomToSelection')">
        <UButton
          icon="i-lucide-scan-search"
          size="sm"
          color="neutral"
          variant="ghost"
          :aria-label="t('editor.zoomToSelection')"
          :disabled="!hasSelection"
          @click="emit('zoomToSelection')"
        />
      </UTooltip>

      <div class="bg-accented mx-1 h-5 w-px shrink-0"></div>

      <UTooltip :text="t('editor.view.snapping')" :kbds="kbds('snapping')">
        <UToggle
          :model-value="workspace.view.snapping.value"
          icon="i-lucide-magnet"
          size="sm"
          color="neutral"
          variant="ghost"
          active-color="primary"
          active-variant="soft"
          :aria-label="t('editor.view.snapping')"
          :disabled="viewMode"
          @update:model-value="workspace.toggle(workspace.view.snapping)"
        />
      </UTooltip>
      <UDropdownMenu :items="viewItems" :content="{ align: 'start' }" :disabled="viewMode">
        <UButton
          :label="t('editor.view.title')"
          icon="i-lucide-eye"
          trailing-icon="i-lucide-chevron-down"
          size="sm"
          color="neutral"
          variant="ghost"
          :ui="{ label: 'hidden md:inline' }"
          :aria-label="t('editor.view.title')"
          :disabled="viewMode"
        />
      </UDropdownMenu>
      <EditorGridControl :grid="workspace.grid" :unit="unit" :disabled="viewMode" />

      <div class="bg-accented mx-1 h-5 w-px shrink-0"></div>
      <slot />
      <EditorAlignMenu
        :count="alignCount"
        @align="(edge) => emit('align', edge)"
        @distribute="(axis) => emit('distribute', axis)"
      />
      <EditorImageControl
        :label="imageLabel"
        :opacity="image.opacity.value"
        :has-image="!!image.image.value"
        :kbds="kbds('image')"
        @update:opacity="image.setOpacity"
        @pick="emit('pickImage')"
        @clear="emit('clearImage')"
      />

      <div class="flex items-center gap-1 lg:ml-auto">
        <UTooltip
          :text="viewMode ? t('editor.exitViewMode') : t('editor.viewMode')"
          :kbds="kbds('viewMode')"
        >
          <UToggle
            :model-value="viewMode"
            icon="i-lucide-scan-eye"
            size="sm"
            color="neutral"
            variant="ghost"
            active-color="primary"
            active-variant="soft"
            :aria-label="viewMode ? t('editor.exitViewMode') : t('editor.viewMode')"
            @update:model-value="workspace.toggleViewMode()"
          />
        </UTooltip>
        <UTooltip
          v-if="workspace.fullscreen.isSupported.value"
          :text="fullscreen ? t('editor.exitFullscreen') : t('editor.fullscreen')"
          :kbds="kbds('fullscreen')"
        >
          <UToggle
            :model-value="fullscreen"
            :icon="fullscreen ? 'i-lucide-minimize-2' : 'i-lucide-maximize-2'"
            size="sm"
            color="neutral"
            variant="ghost"
            active-color="primary"
            active-variant="soft"
            :aria-label="fullscreen ? t('editor.exitFullscreen') : t('editor.fullscreen')"
            @update:model-value="void workspace.fullscreen.toggle()"
          />
        </UTooltip>
      </div>
    </div>

    <div class="ml-auto flex shrink-0 items-center gap-1">
      <UTooltip
        :text="sidebar ? t('editor.hideSidebar') : t('editor.showSidebar')"
        :kbds="kbds('sidebar')"
      >
        <UToggle
          :model-value="sidebar"
          :icon="sidebar ? 'i-lucide-panel-right-close' : 'i-lucide-panel-right-open'"
          size="sm"
          color="neutral"
          variant="ghost"
          active-color="neutral"
          active-variant="ghost"
          class="max-lg:hidden"
          :aria-label="sidebar ? t('editor.hideSidebar') : t('editor.showSidebar')"
          @update:model-value="workspace.toggle(workspace.sidebarOpen)"
        />
      </UTooltip>
      <slot name="actions" />
    </div>
  </div>
</template>
