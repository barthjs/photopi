<script setup lang="ts">
import { computed, nextTick, ref, useTemplateRef } from 'vue';
import { useI18n } from 'vue-i18n';

import { isAdditiveSelect } from '@/composables/editor/useEditorSelection';

/** One row of the layer list, with the rows of a group as its children. */
export type EditorLayer = {
  key: string;
  label: string;
  icon: string;
  locked: boolean;
  hidden: boolean;
  // A short note behind the label
  badge?: string;
  children?: EditorLayer[];
  // A row that only holds its children, which opens and closes on a click
  // and can be neither selected, renamed, moved, locked, nor hidden.
  container?: boolean;
};

/** Where a dragged row lands relative to the row it is dropped on. */
export type EditorLayerDrop = 'above' | 'below';

// The elements of an editor as layers like in Affinity, the topmost first, with their type, lock, and visibility.
// A click selects a layer, with Shift, Ctrl, or Cmd in addition to the selection, and a double click renames it.
// A sortable list moves a layer that is dragged onto another one of the same group above or below it.
// The groups open and close by their arrow, a container by a click on its row.
const props = defineProps<{
  layers: EditorLayer[];
  selected: ReadonlySet<string>;
  sortable?: boolean;
  renamable?: boolean;
  // The longest name a rename takes
  nameMax?: number;
}>();

const emit = defineEmits<{
  select: [key: string, additive: boolean];
  toggleLock: [key: string];
  toggleHidden: [key: string];
  rename: [key: string, name: string];
  move: [key: string, target: string, drop: EditorLayerDrop];
}>();

const { t } = useI18n();

// The groups whose rows are hidden, a matter of the moment and not kept
const collapsed = ref(new Set<string>());

type Row = {
  layer: EditorLayer;
  depth: number;
  // The key of the group the layer belongs to, or null for the top level, since only siblings swap places
  parent: string | null;
};

// The rows that show, a group followed by its open children
const rows = computed<Row[]>(() => {
  const result: Row[] = [];
  const add = (layers: EditorLayer[], depth: number, parent: string | null): void => {
    for (const layer of layers) {
      result.push({
        layer,
        depth,
        parent,
      });
      if (layer.children && !collapsed.value.has(layer.key)) {
        add(layer.children, depth + 1, layer.key);
      }
    }
  };
  add(props.layers, 0, null);
  return result;
});

/** Selects a layer, or opens or closes a container. */
function onRowClick(event: MouseEvent, layer: EditorLayer): void {
  if (layer.container) {
    toggleCollapsed(layer.key);
    return;
  }
  emit('select', layer.key, isAdditiveSelect(event));
}

/** Opens or closes a group. */
function toggleCollapsed(key: string): void {
  const next = new Set(collapsed.value);
  if (next.has(key)) next.delete(key);
  else next.add(key);
  collapsed.value = next;
}

// The row being renamed and the name typed so far
const renaming = ref<string | null>(null);
const draftName = ref('');
// The input sits in the list of rows, so the template ref is a list with at most one entry
const renameInputs = useTemplateRef<{ inputRef?: HTMLInputElement }[]>('renameInput');

/** Starts renaming a layer with its current name. */
async function startRename(layer: EditorLayer): Promise<void> {
  if (!props.renamable || layer.container) return;
  renaming.value = layer.key;
  draftName.value = layer.label;
  await nextTick();
  renameInputs.value?.[0]?.inputRef?.select();
}

/** Takes the typed name over, unless the renaming was cancelled meanwhile. */
function commitRename(): void {
  const key = renaming.value;
  renaming.value = null;
  if (key !== null) emit('rename', key, draftName.value);
}

/** Ends renaming without a change. */
function cancelRename(): void {
  renaming.value = null;
}

// The row that is dragged, and the row it is dragged over with the half it is over
const dragged = ref<Row | null>(null);
const over = ref<{
  key: string;
  drop: EditorLayerDrop;
} | null>(null);

/** Remembers the dragged row. */
function onDragStart(event: DragEvent, row: Row): void {
  if (row.layer.container) return;
  dragged.value = row;
  event.dataTransfer?.setData('text/plain', row.layer.key);
}

/** Marks where a dragged row would land, only among the rows of its own group. */
function onDragOver(event: DragEvent, row: Row): void {
  const from = dragged.value;
  if (from?.parent !== row.parent || from.layer.key === row.layer.key || row.layer.container) {
    return;
  }
  event.preventDefault();
  const target = event.currentTarget;
  const lowerHalf =
    target instanceof HTMLElement && event.offsetY > target.getBoundingClientRect().height / 2;
  over.value = {
    key: row.layer.key,
    drop: lowerHalf ? 'below' : 'above',
  };
}

/** Moves the dragged row next to the row it was dropped on. */
function onDrop(row: Row): void {
  const from = dragged.value;
  const target = over.value;
  onDragEnd();
  if (from && target?.key === row.layer.key) {
    emit('move', from.layer.key, row.layer.key, target.drop);
  }
}

/** Forgets the dragged row. */
function onDragEnd(): void {
  dragged.value = null;
  over.value = null;
}

/**
 * Returns the classes that show the lock of a row only under the pointer or the keyboard focus, unless it is on.
 * A touch screen has no pointer to hover with, so it always shows the switches.
 */
function revealClass(on: boolean): string {
  if (on) return '';
  return 'pointer-fine:opacity-0 pointer-fine:group-hover/row:opacity-100 pointer-fine:group-has-focus-visible/row:opacity-100';
}
</script>

<template>
  <!--
    The rows sit flat in the panel like the layers of Affinity, each with a small tile of its type.
    The eye stays at the right edge of every row, the lock shows under the pointer, with the keyboard focus,
    and always while it is on, so a hidden or locked layer stands out.
    Every row keeps a transparent border on top and bottom, which a drag colors without moving the rows.
  -->
  <ul class="flex flex-col">
    <li
      v-for="row in rows"
      :key="row.layer.key"
      class="group/row flex h-8 items-center gap-2 rounded-md border-y-2 border-transparent pr-1 text-sm"
      :class="{
        'bg-primary/15 text-highlighted': props.selected.has(row.layer.key),
        'hover:bg-accented/50': !props.selected.has(row.layer.key),
        'border-t-primary': over?.key === row.layer.key && over.drop === 'above',
        'border-b-primary': over?.key === row.layer.key && over.drop === 'below',
        'text-dimmed': row.layer.hidden,
      }"
      :style="{ paddingLeft: `${0.25 + row.depth * 1.25}rem` }"
      :draggable="sortable && !row.layer.container && renaming !== row.layer.key"
      @dragstart="onDragStart($event, row)"
      @dragover="onDragOver($event, row)"
      @drop="onDrop(row)"
      @dragend="onDragEnd"
    >
      <UButton
        v-if="row.layer.children"
        :icon="collapsed.has(row.layer.key) ? 'i-lucide-chevron-right' : 'i-lucide-chevron-down'"
        size="xs"
        color="neutral"
        variant="link"
        class="-mx-1 p-0.5"
        :aria-label="
          collapsed.has(row.layer.key) ? t('editor.layers.expand') : t('editor.layers.collapse')
        "
        :aria-expanded="!collapsed.has(row.layer.key)"
        @click="toggleCollapsed(row.layer.key)"
      />
      <span
        class="border-default bg-default flex size-6 shrink-0 items-center justify-center rounded-sm border"
      >
        <UIcon :name="row.layer.icon" class="text-muted size-3.5" />
      </span>
      <UInput
        v-if="renaming === row.layer.key"
        ref="renameInput"
        v-model="draftName"
        size="xs"
        :maxlength="nameMax"
        :aria-label="t('editor.layers.rename')"
        class="min-w-0 flex-1"
        @keydown.enter.prevent="commitRename"
        @keydown.escape.prevent.stop="cancelRename"
        @blur="commitRename"
      />
      <button
        v-else
        type="button"
        class="min-w-0 flex-1 self-stretch truncate text-left"
        :class="{ 'text-muted font-medium': row.layer.container }"
        :aria-expanded="row.layer.container ? !collapsed.has(row.layer.key) : undefined"
        @click="onRowClick($event, row.layer)"
        @dblclick="startRename(row.layer)"
      >
        {{ row.layer.label }}
      </button>
      <UBadge
        v-if="row.layer.badge"
        :label="row.layer.badge"
        size="sm"
        color="neutral"
        variant="subtle"
      />
      <template v-if="!row.layer.container">
        <UTooltip :text="row.layer.locked ? t('editor.items.unlock') : t('editor.items.lock')">
          <UToggle
            :model-value="row.layer.locked"
            :icon="row.layer.locked ? 'i-lucide-lock' : 'i-lucide-lock-open'"
            size="xs"
            color="neutral"
            variant="ghost"
            active-color="primary"
            active-variant="ghost"
            :class="revealClass(row.layer.locked)"
            :aria-label="row.layer.locked ? t('editor.items.unlock') : t('editor.items.lock')"
            @update:model-value="emit('toggleLock', row.layer.key)"
          />
        </UTooltip>
        <UTooltip :text="row.layer.hidden ? t('editor.items.show') : t('editor.items.hide')">
          <UToggle
            :model-value="row.layer.hidden"
            :icon="row.layer.hidden ? 'i-lucide-eye-off' : 'i-lucide-eye'"
            size="xs"
            color="neutral"
            variant="ghost"
            active-color="neutral"
            active-variant="ghost"
            :aria-label="row.layer.hidden ? t('editor.items.show') : t('editor.items.hide')"
            @update:model-value="emit('toggleHidden', row.layer.key)"
          />
        </UTooltip>
      </template>
    </li>
  </ul>
</template>
