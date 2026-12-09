<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

import { useLayoutForm } from '@/composables/layout/useLayoutForm';

// The pages of the layout. A run continues on the next page once the slots of one are filled.
const { t } = useI18n();
const { state, activePageIndex, setActivePage, canAddPage, addPage, removeActivePage } =
  useLayoutForm();

const pageOptions = computed(() =>
  state.pages.map((_, index) => ({
    label: t('pages.editor.pageLabel', {
      n: index + 1,
    }),
    value: index,
  })),
);
</script>

<template>
  <div class="bg-elevated border-default flex items-center gap-1 rounded-md border p-1">
    <UTabs
      :model-value="activePageIndex"
      :items="pageOptions"
      variant="pill"
      size="xs"
      :content="false"
      class="min-w-0 flex-1"
      :ui="{
        list: 'overflow-x-auto overflow-y-hidden bg-transparent p-0',
        trigger: 'shrink-0 grow-0',
      }"
      @update:model-value="setActivePage(Number($event))"
    />
    <UTooltip :text="t('pages.editor.addPage')">
      <UButton
        icon="i-lucide-plus"
        size="xs"
        color="neutral"
        variant="ghost"
        :disabled="!canAddPage"
        :aria-label="t('pages.editor.addPage')"
        @click="addPage"
      />
    </UTooltip>
    <UTooltip :text="t('pages.editor.removePage')">
      <UButton
        icon="i-lucide-trash-2"
        size="xs"
        color="error"
        variant="ghost"
        :disabled="state.pages.length <= 1"
        :aria-label="t('pages.editor.removePage')"
        @click="removeActivePage"
      />
    </UTooltip>
  </div>
</template>
