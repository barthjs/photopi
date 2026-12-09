<script setup lang="ts" generic="T extends string">
// A row of joined buttons that picks one of several values, like the alignment buttons of Affinity.
// The chosen button is filled, and every button names its value for screen readers and in its tooltip.
// A value that differs between several selected items leaves every button unpressed.
export type EditorToggleItem<V extends string> = {
  value: V;
  icon: string;
  label: string;
};

defineProps<{
  items: EditorToggleItem<T>[];
  value: T | undefined;
  // The accessible name of the whole row
  label: string;
}>();

const emit = defineEmits<{
  select: [value: T];
}>();
</script>

<template>
  <!-- The field group renders no role of its own, so the wrapper names the row as a group -->
  <div role="group" :aria-label="label" class="flex">
    <UFieldGroup size="sm">
      <UTooltip v-for="item in items" :key="item.value" :text="item.label">
        <UButton
          :icon="item.icon"
          color="neutral"
          :variant="value === item.value ? 'subtle' : 'outline'"
          :class="{ 'text-primary': value === item.value }"
          :aria-label="item.label"
          :aria-pressed="value === item.value"
          @click="emit('select', item.value)"
        />
      </UTooltip>
    </UFieldGroup>
  </div>
</template>
