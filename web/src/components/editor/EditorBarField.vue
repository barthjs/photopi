<script setup lang="ts">
// A field of a context bar like the one of Affinity: a small symbol directly in front of its control.
// A field with an explanation shows the help cursor over the symbol,
// and hovering, focusing, or tapping it opens the name and the explanation.
// A field without one names itself in an ordinary tooltip.
// The control carries the name of the field as its own accessible name.
defineProps<{
  icon: string;
  label: string;
  help?: string;
}>();
</script>

<template>
  <div class="flex shrink-0 items-center gap-1">
    <UPopover
      v-if="help"
      mode="hover"
      enable-touch
      :open-delay="300"
      :close-delay="150"
      :content="{ side: 'bottom', align: 'start' }"
    >
      <button
        type="button"
        class="text-muted hover:text-default flex size-5 cursor-help items-center justify-center"
        :aria-label="label"
      >
        <UIcon :name="icon" class="size-4" />
      </button>
      <template #content>
        <div class="max-w-72 p-3 text-sm">
          <p class="text-highlighted font-medium">{{ label }}</p>
          <p class="text-muted mt-1 whitespace-pre-line">{{ help }}</p>
        </div>
      </template>
    </UPopover>
    <UTooltip v-else :text="label">
      <UIcon :name="icon" class="text-muted size-4" />
    </UTooltip>
    <slot />
  </div>
</template>
