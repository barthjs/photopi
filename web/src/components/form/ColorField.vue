<script setup lang="ts">
import { useI18n } from 'vue-i18n';

withDefaults(
  defineProps<{
    color?: 'warning';
    highlight?: boolean;
    placeholder?: string;
    // Shows only the swatch, such as in a toolbar
    compact?: boolean;
    // The accessible name of the swatch, by default that of picking a color
    label?: string;
  }>(),
  {
    color: undefined,
    highlight: false,
    placeholder: '#0ea5e9',
    compact: false,
    label: undefined,
  },
);

const model = defineModel<string>({
  required: true,
});

// A swatch that opens the color picker in a popover, next to a hex text input bound to the same model,
// which fills the width of the field. The compact field shows the input below the picker instead.
// The saved value is always the visible one, and a color can be typed or pasted as well.
const { t } = useI18n();

/** Takes the color of the picker, which reports undefined when it has none. */
function updateColor(value: string | undefined): void {
  if (value !== undefined) model.value = value;
}
</script>

<template>
  <div class="flex items-center gap-2">
    <UPopover>
      <button
        type="button"
        :style="model ? { backgroundColor: model } : undefined"
        class="border-default flex shrink-0 items-center justify-center rounded-md border"
        :class="[compact ? 'size-7' : 'size-8', highlight ? 'ring-warning ring-2' : '']"
        :aria-label="label ?? t('common.pickColor')"
      >
        <UIcon v-if="!model" name="i-lucide-pipette" class="text-muted size-4" />
      </button>

      <template #content>
        <div class="flex flex-col gap-2 p-3">
          <UColorPicker :model-value="model" @update:model-value="updateColor" />
          <UInput
            v-if="compact"
            v-model="model"
            :placeholder="placeholder"
            size="sm"
            :aria-label="label ?? t('common.pickColor')"
            class="w-full font-mono"
          />
        </div>
      </template>
    </UPopover>

    <UInput
      v-if="!compact"
      v-model="model"
      :color="color"
      :highlight="highlight"
      :placeholder="placeholder"
      class="min-w-0 flex-1 font-mono"
    />
  </div>
</template>
