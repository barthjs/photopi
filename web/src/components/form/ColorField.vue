<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

/** A named color the field offers to pick at once, which it stores as its value. */
export type ColorSwatch = {
  label: string;
  value: string;
  // The color the swatch shows
  color: string;
};

const props = withDefaults(
  defineProps<{
    color?: 'warning';
    highlight?: boolean;
    placeholder?: string;
    // Shows only the swatch
    compact?: boolean;
    // The accessible name of the swatch, by default that of picking a color
    label?: string;
    swatches?: ColorSwatch[];
  }>(),
  {
    color: undefined,
    highlight: false,
    placeholder: '#0ea5e9',
    compact: false,
    label: undefined,
    swatches: () => [],
  },
);

const model = defineModel<string>({
  required: true,
});

// A swatch that opens the color picker in a popover, next to a hex text input bound to the same model,
// which fills the width of the field. The compact field shows the input below the picker instead.
// The saved value is always the visible one, and a color can be typed or pasted as well.
// Named swatches above the picker store their value, which the field shows by its label and its color.
const { t } = useI18n();

// The swatch the value names, whose color and label the field shows in place of the value
const chosenSwatch = computed(() => props.swatches.find((swatch) => swatch.value === model.value));
const shownColor = computed(() => chosenSwatch.value?.color ?? model.value);
const shownValue = computed(() => chosenSwatch.value?.label ?? model.value);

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
        :style="shownColor ? { backgroundColor: shownColor } : undefined"
        class="border-default flex shrink-0 items-center justify-center rounded-md border"
        :class="[compact ? 'size-7' : 'size-8', highlight ? 'ring-warning ring-2' : '']"
        :aria-label="label ?? t('common.pickColor')"
      >
        <UIcon v-if="!shownColor" name="i-lucide-pipette" class="text-muted size-4" />
      </button>

      <template #content>
        <div class="flex flex-col gap-2 p-3">
          <ul v-if="swatches.length" class="flex flex-wrap gap-1">
            <li v-for="swatch in swatches" :key="swatch.value">
              <UTooltip :text="swatch.label">
                <button
                  type="button"
                  class="border-default flex size-6 rounded-md border"
                  :class="{ 'ring-primary ring-2': swatch.value === model }"
                  :style="{ backgroundColor: swatch.color }"
                  :aria-label="swatch.label"
                  :aria-pressed="swatch.value === model"
                  @click="model = swatch.value"
                ></button>
              </UTooltip>
            </li>
          </ul>
          <UColorPicker
            :model-value="chosenSwatch ? undefined : model"
            @update:model-value="updateColor"
          />
          <UInput
            v-if="compact"
            :model-value="shownValue"
            :placeholder="placeholder"
            size="sm"
            :aria-label="label ?? t('common.pickColor')"
            class="w-full font-mono"
            @update:model-value="(value) => (model = String(value))"
          />
        </div>
      </template>
    </UPopover>

    <UInput
      v-if="!compact"
      :model-value="shownValue"
      :color="color"
      :highlight="highlight"
      :placeholder="placeholder"
      class="min-w-0 flex-1 font-mono"
      @update:model-value="(value) => (model = String(value))"
    />
  </div>
</template>
