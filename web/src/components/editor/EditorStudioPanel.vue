<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import { useLocalStorage } from '@vueuse/core';

/** A tab of a panel of the studio, whose content the slot with its value draws. */
export type EditorStudioTab = {
  value: string;
  label: string;
};

// A panel group of the studio beside the canvas, flat like the studio of Affinity: the tabs of its panels
// share a header strip in equal widths, and the content of the chosen one follows below.
// A click on the chosen tab or on the arrow at the end of the strip collapses the group,
// and another click opens it again, which the arrow shows.
// The browser keeps the chosen tab and whether the group is open under storageKey.
// A group that fills the rest of the studio scrolls in itself, the others take the height of their content.
// The slot named after a tab with "-footer" adds a bar below its content, which stays in place while it scrolls.
const props = defineProps<{
  tabs: EditorStudioTab[];
  storageKey: string;
  fill?: boolean;
}>();

defineSlots<Record<string, () => unknown>>();

const { t } = useI18n();
const storedTab = useLocalStorage(`${props.storageKey}.tab`, props.tabs[0]?.value ?? '');
const open = useLocalStorage(`${props.storageKey}.open`, true);

// A stored tab that the panel no longer has falls back to the first one
const tab = computed(() =>
  props.tabs.some((item) => item.value === storedTab.value)
    ? storedTab.value
    : (props.tabs[0]?.value ?? ''),
);

/** Chooses a tab, or collapses and opens the group when the chosen tab is clicked again. */
function choose(value: string): void {
  if (value === tab.value) {
    open.value = !open.value;
    return;
  }
  storedTab.value = value;
  open.value = true;
}
</script>

<template>
  <section
    class="border-default flex flex-col border-b last:border-b-0"
    :class="fill && open ? 'min-h-40 flex-1' : 'shrink-0'"
  >
    <div
      role="tablist"
      class="bg-default/40 flex items-stretch"
      :class="{ 'border-default border-b': open }"
    >
      <button
        v-for="item in tabs"
        :id="`${storageKey}-${item.value}-tab`"
        :key="item.value"
        type="button"
        role="tab"
        :aria-selected="tab === item.value"
        :aria-controls="`${storageKey}-${item.value}-panel`"
        :aria-expanded="tab === item.value ? open : undefined"
        :title="tab === item.value ? (open ? t('editor.collapse') : t('editor.expand')) : undefined"
        class="-mb-px flex-1 border-b-2 px-2 py-2 text-xs font-medium transition-colors"
        :class="
          tab === item.value && open
            ? 'border-primary text-highlighted'
            : 'text-muted hover:text-default border-transparent'
        "
        @click="choose(item.value)"
      >
        {{ item.label }}
      </button>
      <button
        type="button"
        class="text-muted hover:text-default flex items-center px-2 transition-colors"
        :aria-label="open ? t('editor.collapse') : t('editor.expand')"
        :aria-expanded="open"
        :aria-controls="`${storageKey}-${tab}-panel`"
        @click="open = !open"
      >
        <UIcon :name="open ? 'i-lucide-chevron-down' : 'i-lucide-chevron-right'" class="size-4" />
      </button>
    </div>
    <div
      v-if="open"
      :id="`${storageKey}-${tab}-panel`"
      role="tabpanel"
      :aria-labelledby="`${storageKey}-${tab}-tab`"
      class="@container flex flex-col gap-3 p-3"
      :class="{ 'min-h-0 flex-1 overflow-y-auto': fill }"
    >
      <slot :name="tab" />
    </div>
    <div
      v-if="open && $slots[`${tab}-footer`]"
      class="border-default flex shrink-0 items-center gap-1 border-t px-2 py-1.5"
    >
      <slot :name="`${tab}-footer`" />
    </div>
  </section>
</template>
