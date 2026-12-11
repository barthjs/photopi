<script setup lang="ts">
import { computed, type Component } from 'vue';
import { useI18n } from 'vue-i18n';

import type { LayoutElementKind } from '@/api/types/layout';
import EditorContextBar from '@/components/editor/EditorContextBar.vue';
import LayoutImageFields from '@/components/layout-editor/LayoutImageFields.vue';
import LayoutSlotFields from '@/components/layout-editor/LayoutSlotFields.vue';
import LayoutTextFields from '@/components/layout-editor/LayoutTextFields.vue';
import { useLayoutForm } from '@/composables/layout/useLayoutForm';
import { useShortcutLabels } from '@/composables/ui/useShortcutLabels';
import { shortcutKeys } from '@/lib/editor/shortcuts';
import { LAYOUT_EDITOR_SHORTCUTS } from '@/lib/layout/layoutEditorShortcuts';
import { fillPlaceholders } from '@/lib/editor/texts';
import { elementLabel, LAYOUT_KINDS } from '@/lib/layout/layoutElements';

// The fields and actions of the selected elements in the context toolbar like the one of Affinity:
// the kind of the selection, whose tooltip names it, the fields of the kind all selected elements share,
// copying and pasting the data of texts and images, showing an element on all pages, and locking, grouping, and removing.
// The selection starts with an icon of fixed width, so the fields keep their place whatever is selected.
// Elements are renamed in the layers.
const { t } = useI18n();
const { keyLabels } = useShortcutLabels();
const layout = useLayoutForm();
const { selectedElements, selectedKind } = layout;

// The fields each kind brings into the context bar, shown while every selected element is of that kind
const KIND_FIELDS: Record<LayoutElementKind, Component | null> = {
  slot: LayoutSlotFields,
  text: LayoutTextFields,
  image: LayoutImageFields,
  group: null,
};

const single = computed(() => {
  const [element] = selectedElements.value;
  return selectedElements.value.length === 1 ? element : undefined;
});

const title = computed(() =>
  single.value
    ? elementLabel(single.value, t, (template) =>
        fillPlaceholders(template, layout.placeholders.value),
      )
    : t('pages.editor.multipleSelected', {
        n: selectedElements.value.length,
      }),
);

const locked = computed(() => selectedElements.value.every((element) => element.locked));

// Whether the single selected element lies in the master, which every page shows
const onAllPages = computed(() =>
  single.value ? layout.locate(single.value.id)?.scope === 'master' : false,
);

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
    <div class="flex shrink-0 items-center gap-0.5">
      <UTooltip :text="title">
        <span
          class="text-muted flex size-7 items-center justify-center"
          role="img"
          :aria-label="title"
        >
          <UIcon
            :name="selectedKind ? LAYOUT_KINDS[selectedKind].icon : 'i-lucide-layers'"
            class="size-4"
          />
        </span>
      </UTooltip>
      <UTooltip v-if="selectedKind" :text="t('editor.selectAllOfKind')">
        <UButton
          icon="i-lucide-list-checks"
          size="sm"
          color="neutral"
          variant="ghost"
          :aria-label="t('editor.selectAllOfKind')"
          @click="layout.selectAllOfKind"
        />
      </UTooltip>
    </div>

    <div class="bg-accented h-5 w-px shrink-0"></div>

    <component :is="KIND_FIELDS[selectedKind]" v-if="selectedKind && KIND_FIELDS[selectedKind]" />

    <div class="ml-auto flex shrink-0 items-center gap-1 pl-3">
      <template v-if="selectedKind === 'text' || selectedKind === 'image'">
        <UTooltip :text="t('editor.copyProperties')" :kbds="kbds('copyProperties')">
          <UButton
            icon="i-lucide-paintbrush"
            size="sm"
            color="neutral"
            variant="ghost"
            :disabled="!layout.canCopyProperties.value"
            :aria-label="t('editor.copyProperties')"
            @click="layout.copyProperties"
          />
        </UTooltip>
        <UTooltip :text="t('editor.pasteProperties')" :kbds="kbds('pasteProperties')">
          <UButton
            icon="i-lucide-paint-roller"
            size="sm"
            color="neutral"
            variant="ghost"
            :disabled="!layout.canPasteProperties.value"
            :aria-label="t('editor.pasteProperties')"
            @click="layout.pasteProperties"
          />
        </UTooltip>
        <div class="bg-accented mx-1 h-5 w-px"></div>
      </template>
      <UTooltip
        v-if="single && layout.canMoveToMaster(single.id)"
        :text="t('pages.editor.allPages')"
      >
        <UToggle
          :model-value="onAllPages"
          icon="i-lucide-files"
          size="sm"
          color="neutral"
          variant="ghost"
          active-color="primary"
          active-variant="soft"
          :aria-label="t('pages.editor.allPages')"
          @update:model-value="layout.toggleMaster(single!.id)"
        />
      </UTooltip>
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
