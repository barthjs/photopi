<script setup lang="ts">
import { computed, type Component } from 'vue';
import { useI18n } from 'vue-i18n';

import type { LayoutElementKind } from '@/api/types/layout';
import EditorContextBar from '@/components/editor/EditorContextBar.vue';
import LayoutSlotFields from '@/components/layout-editor/LayoutSlotFields.vue';
import { LAYOUT_LIMITS, useLayoutForm } from '@/composables/layout/useLayoutForm';
import { useShortcutLabels } from '@/composables/ui/useShortcutLabels';
import { shortcutKeys } from '@/lib/editor/shortcuts';
import { LAYOUT_EDITOR_SHORTCUTS } from '@/lib/layout/layoutEditorShortcuts';
import { elementLabel, LAYOUT_KINDS } from '@/lib/layout/layoutElements';

// The fields and actions of the selected elements in the context toolbar: the name of a single element,
// the fields of the kind all selected elements share, and locking, grouping, and removing.
const { t } = useI18n();
const { keyLabels } = useShortcutLabels();
const layout = useLayoutForm();
const { selectedElements, selectedKind } = layout;

// The fields each kind brings into the context bar, shown while every selected element is of that kind
const KIND_FIELDS: Record<LayoutElementKind, Component | null> = {
  slot: LayoutSlotFields,
  group: null,
};

const single = computed(() => {
  const [element] = selectedElements.value;
  return selectedElements.value.length === 1 ? element : undefined;
});

const title = computed(() =>
  single.value
    ? elementLabel(single.value, t)
    : t('pages.editor.multipleSelected', {
        n: selectedElements.value.length,
      }),
);

const locked = computed(() => selectedElements.value.every((element) => element.locked));

/** Returns the key labels of a shortcut of the layout editor for a tooltip. */
function kbds(shortcut: keyof typeof LAYOUT_EDITOR_SHORTCUTS): string[] {
  return keyLabels(shortcutKeys(LAYOUT_EDITOR_SHORTCUTS[shortcut]));
}
</script>

<template>
  <EditorContextBar
    :label="t('editor.contextBar')"
    :empty-label="t('editor.nothingSelected')"
    :empty="selectedElements.length === 0"
  >
    <div class="flex min-w-0 items-center gap-1.5">
      <UIcon
        v-if="selectedKind"
        :name="LAYOUT_KINDS[selectedKind].icon"
        class="text-dimmed size-4 shrink-0"
      />
      <span class="text-highlighted truncate text-sm font-medium">{{ title }}</span>
      <UTooltip v-if="selectedKind" :text="t('editor.selectAllOfKind')">
        <UButton
          icon="i-lucide-list-checks"
          size="xs"
          color="neutral"
          variant="ghost"
          :aria-label="t('editor.selectAllOfKind')"
          @click="layout.selectAllOfKind"
        />
      </UTooltip>
    </div>

    <div class="bg-accented h-5 w-px"></div>

    <UInput
      v-if="single"
      :model-value="single.name"
      :maxlength="LAYOUT_LIMITS.elementName"
      :placeholder="t('pages.editor.element.namePlaceholder')"
      :aria-label="t('pages.editor.element.name')"
      size="sm"
      class="w-44"
      @update:model-value="(name) => layout.rename(single!.id, String(name))"
    />

    <component :is="KIND_FIELDS[selectedKind]" v-if="selectedKind && KIND_FIELDS[selectedKind]" />

    <div class="ml-auto flex items-center gap-1">
      <UTooltip
        :text="locked ? t('editor.items.unlock') : t('editor.items.lock')"
        :kbds="kbds('lock')"
      >
        <UToggle
          :model-value="locked"
          :icon="locked ? 'i-lucide-lock' : 'i-lucide-lock-open'"
          size="sm"
          color="neutral"
          variant="ghost"
          active-color="primary"
          active-variant="soft"
          :aria-label="locked ? t('editor.items.unlock') : t('editor.items.lock')"
          @update:model-value="layout.toggleLock"
        />
      </UTooltip>
      <UTooltip v-if="!single" :text="t('pages.editor.group')" :kbds="kbds('group')">
        <UButton
          icon="i-lucide-group"
          size="sm"
          color="neutral"
          variant="ghost"
          :aria-label="t('pages.editor.group')"
          @click="layout.groupSelection"
        />
      </UTooltip>
      <UTooltip
        v-if="selectedElements.some((element) => element.group)"
        :text="t('pages.editor.ungroup')"
        :kbds="kbds('ungroup')"
      >
        <UButton
          icon="i-lucide-ungroup"
          size="sm"
          color="neutral"
          variant="ghost"
          :aria-label="t('pages.editor.ungroup')"
          @click="layout.ungroupSelection"
        />
      </UTooltip>
      <UTooltip :text="t('common.remove')" :kbds="kbds('remove')">
        <UButton
          icon="i-lucide-trash-2"
          size="sm"
          color="error"
          variant="ghost"
          :aria-label="t('common.remove')"
          @click="layout.removeSelected"
        />
      </UTooltip>
    </div>
  </EditorContextBar>
</template>
