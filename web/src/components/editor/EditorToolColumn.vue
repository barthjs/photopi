<script setup lang="ts">
/**
 * A tool of the column, with the label of its tooltip and its shortcut.
 * A tool with an action runs it instead of being chosen, and the action chooses the tool once it is done.
 */
export type EditorToolItem = {
  value: string;
  icon: string;
  label: string;
  // The text of the tooltip when it says more than the label
  tooltip?: string;
  kbds?: string[];
  action?: () => void;
  // Whether the tool is unavailable
  disabled?: boolean;
};

// The tools the left button uses on the canvas, a column beside the canvas from lg up and a row below it before.
// The chosen tool is filled in the primary color, like the active tool of Affinity,
// and named for screen readers by its pressed state. The tools scroll when they do not fit,
// while the default slot after them stays in view.
defineProps<{
  tools: EditorToolItem[];
  disabled: boolean;
}>();

const tool = defineModel<string>({
  required: true,
});

defineSlots<{
  default?: () => unknown;
}>();
</script>

<template>
  <div
    role="toolbar"
    class="bg-elevated border-default flex max-w-full min-w-0 shrink-0 gap-1 self-start rounded-md border p-1 lg:max-h-full lg:min-h-0 lg:flex-col"
  >
    <div
      class="flex min-w-0 gap-1 overflow-x-auto lg:min-h-0 lg:flex-col lg:overflow-x-visible lg:overflow-y-auto"
    >
      <UTooltip
        v-for="item in tools"
        :key="item.value"
        :text="item.tooltip ?? item.label"
        :kbds="item.kbds"
      >
        <UButton
          :icon="item.icon"
          size="sm"
          :color="tool === item.value ? 'primary' : 'neutral'"
          :variant="tool === item.value ? 'solid' : 'ghost'"
          :aria-label="item.label"
          :aria-pressed="tool === item.value"
          :disabled="disabled || item.disabled"
          @click="item.action ? item.action() : (tool = item.value)"
        />
      </UTooltip>
    </div>
    <slot />
  </div>
</template>
