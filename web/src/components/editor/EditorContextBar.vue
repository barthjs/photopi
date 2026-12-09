<script setup lang="ts">
// The context toolbar below the toolbar, like the one of Affinity: the fields and actions of the selection in one row,
// which wraps from lg up and scrolls sideways below, so the bar keeps one height on a narrow screen.
// Without content it names the empty selection, so the bar keeps its height and the canvas does not jump.
defineProps<{
  label: string;
  // The text the bar shows while nothing is selected
  emptyLabel: string;
  empty: boolean;
}>();

defineSlots<{
  default: () => unknown;
}>();
</script>

<template>
  <div
    role="toolbar"
    :aria-label="label"
    class="bg-elevated border-default flex min-h-11 items-center gap-x-2 gap-y-1 overflow-x-auto rounded-md border px-2 py-1 lg:flex-wrap lg:overflow-visible"
  >
    <span v-if="empty" class="text-muted px-1 text-sm">{{ emptyLabel }}</span>
    <slot v-else />
  </div>
</template>
