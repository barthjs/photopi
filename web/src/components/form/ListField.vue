<script setup lang="ts">
defineProps<{
  placeholder?: string;
  // The number of characters of one value
  maxLength?: number;
  color?: 'warning';
  highlight?: boolean;
}>();

// A list of values entered one at a time. A comma, a space, or a paste also ends a value,
// so a pasted list turns into its values.
const model = defineModel<string[]>({
  required: true,
});
</script>

<template>
  <UInputTags
    v-model="model"
    :placeholder="placeholder"
    :max-length="maxLength"
    :color="color"
    :highlight="highlight"
    :delimiter="/[\s,]+/"
    add-on-paste
    add-on-blur
    add-on-tab
    class="w-full"
  />
</template>
