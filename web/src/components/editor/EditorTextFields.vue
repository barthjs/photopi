<script setup lang="ts">
import { computed, nextTick, ref, useTemplateRef } from 'vue';
import { useI18n } from 'vue-i18n';

import EditorBarField from '@/components/editor/EditorBarField.vue';
import EditorToggleGroup, {
  type EditorToggleItem,
} from '@/components/editor/EditorToggleGroup.vue';
import ColorField, { type ColorSwatch } from '@/components/form/ColorField.vue';
import type { Shared } from '@/lib/editor/shared';
import type {
  EditorText,
  EditorTextAlignX,
  EditorTextAlignY,
  EditorTextChange,
  TextPlaceholder,
} from '@/lib/editor/texts';
import { countLabel } from '@/lib/form/validation';

/** A font the fields offer: its family and style, the family the page shows it in, and whether it can be deleted. */
export type EditorFontOption = {
  name: string;
  family: string;
  style: string;
  // The family the font is loaded under on the page, so the list shows each family in its own font
  previewFamily: string;
  removable: boolean;
};

// The fields of the selected texts in the context bar, compact in one row like the text toolbar of Affinity,
// where a field with different values stays empty, reporting each change for the parent to write to all of them:
// the template with its placeholders, the family and the style of the font with uploading and deleting,
// the size and the color, fitting the box, the alignment, the line height, and the background.
const props = withDefaults(
  defineProps<{
    text: Shared<EditorText>;
    fonts: EditorFontOption[];
    placeholders: readonly TextPlaceholder[];
    // The longest template the server accepts
    templateMax: number;
    uploadingFont: boolean;
    // The largest font size in points the server accepts
    fontSizeMaxPt?: number;
    // The named colors the colors of the text and of its background offer
    swatches?: ColorSwatch[];
  }>(),
  {
    fontSizeMaxPt: 200,
    swatches: () => [],
  },
);

const emit = defineEmits<{
  update: [change: EditorTextChange];
  // The font list opens, so it can load the fonts uploaded meanwhile
  openFonts: [];
  uploadFont: [file: File];
  removeFont: [name: string];
}>();

const { t } = useI18n();
const templateField = useTemplateRef<{ textareaRef?: HTMLTextAreaElement }>('templateField');
const fontInput = useTemplateRef<HTMLInputElement>('fontInput');
// Whether the font list is open, which closes before uploading or deleting a font
const fontsOpen = ref(false);

// The smallest font size in points and the range of the line height, as the server checks them
const FONT_SIZE_MIN_PT = 6;
const LINE_HEIGHT_MIN = 0.5;
const LINE_HEIGHT_MAX = 3;

// The names of the upright style of normal weight, which a text takes in another family lacking its current style
// and which shows a family in the list.
const REGULAR_STYLES = new Set(['Regular', 'Book', 'Roman', 'Normal']);

const ALIGNMENTS_X: { value: EditorTextAlignX; icon: string }[] = [
  {
    value: 'left',
    icon: 'i-lucide-align-left',
  },
  {
    value: 'center',
    icon: 'i-lucide-align-center',
  },
  {
    value: 'right',
    icon: 'i-lucide-align-right',
  },
];

const ALIGNMENTS_Y: { value: EditorTextAlignY; icon: string }[] = [
  {
    value: 'top',
    icon: 'i-lucide-align-vertical-justify-start',
  },
  {
    value: 'middle',
    icon: 'i-lucide-align-vertical-justify-center',
  },
  {
    value: 'bottom',
    icon: 'i-lucide-align-vertical-justify-end',
  },
];

// The font all selected texts share, or undefined for different fonts or a font the list lacks
const currentFont = computed(() => props.fonts.find((font) => font.name === props.text.font));

// Whether all selected texts name the same font, which the list lacks
const missingFont = computed(
  () => props.text.font !== undefined && currentFont.value === undefined,
);

// Each family once in the order of the list, shown in its regular style or else its first one
const familyItems = computed(() => {
  const families = new Map<string, EditorFontOption[]>();
  for (const font of props.fonts) {
    families.set(font.family, [...(families.get(font.family) ?? []), font]);
  }
  return [...families].map(([family, fonts]) => ({
    label: family,
    value: family,
    previewFamily: (fonts.find((font) => REGULAR_STYLES.has(font.style)) ?? fonts[0]!)
      .previewFamily,
  }));
});

// The styles of the family of the current font
const styleItems = computed(() =>
  props.fonts
    .filter((font) => font.family === currentFont.value?.family)
    .map((font) => ({
      label: font.style,
      value: font.name,
      previewFamily: font.previewFamily,
    })),
);

/**
 * Gives the texts a font of another family, in their current style if the family has it,
 * else in its regular style or its first one.
 */
function chooseFamily(family: string): void {
  const candidates = props.fonts.filter((font) => font.family === family);
  const font =
    candidates.find((candidate) => candidate.style === currentFont.value?.style) ??
    candidates.find((candidate) => REGULAR_STYLES.has(candidate.style)) ??
    candidates[0];
  if (font) {
    emit('update', {
      font: font.name,
    });
  }
}

/**
 * Closes the font list and then runs an action of its footer. A dialog that opens while the list holds the focus
 * would fight it over the focus, so the list closes first.
 */
async function afterFontsClose(action: () => void): Promise<void> {
  fontsOpen.value = false;
  await nextTick();
  action();
}

/** Inserts a placeholder at the cursor of the template, or at its end without a cursor. */
function insertPlaceholder(token: string): void {
  const field = templateField.value?.textareaRef;
  // Texts with different templates all get the placeholder alone
  const template = props.text.template ?? '';
  const start = field?.selectionStart ?? template.length;
  const end = field?.selectionEnd ?? start;
  emit('update', {
    template: template.slice(0, start) + token + template.slice(end),
  });
  requestAnimationFrame(() => {
    field?.focus();
    field?.setSelectionRange(start + token.length, start + token.length);
  });
}

/** Reports a typed number of a field, ignoring an emptied input. */
function setNumber(field: 'fontSizePt' | 'lineHeight', value: number | null | undefined): void {
  if (typeof value !== 'number') return;
  emit('update', {
    [field]: value,
  });
}

/** Uploads the chosen font file and resets the input, so choosing the same file again uploads it again. */
function onFontChange(event: Event): void {
  const input = event.target;
  if (!(input instanceof HTMLInputElement)) return;
  const file = input.files?.[0];
  input.value = '';
  if (file) emit('uploadFont', file);
}

/** Returns the alignments of an axis with their names, as the toggle group shows them. */
function alignmentItems<V extends string>(
  alignments: { value: V; icon: string }[],
): EditorToggleItem<V>[] {
  return alignments.map((alignment) => ({
    ...alignment,
    label: t(`editor.text.align.${alignment.value}`),
  }));
}

/** Returns the placeholder of a field whose texts have different values. */
function mixed(value: unknown): string | undefined {
  return value === undefined ? t('editor.mixed') : undefined;
}
</script>

<template>
  <input ref="fontInput" type="file" accept=".ttf,.otf" class="hidden" @change="onFontChange" />

  <UPopover :content="{ align: 'start' }">
    <UTooltip :text="t('editor.text.template')">
      <UButton
        icon="i-lucide-text-cursor-input"
        size="sm"
        color="neutral"
        variant="ghost"
        :aria-label="t('editor.text.template')"
      />
    </UTooltip>
    <template #content>
      <div class="flex w-80 flex-col gap-2 p-3">
        <UFormField
          :label="t('editor.text.template')"
          :hint="countLabel(text.template ?? '', templateMax)"
        >
          <UTextarea
            ref="templateField"
            :model-value="text.template ?? ''"
            :placeholder="mixed(text.template)"
            :maxlength="templateMax"
            :rows="3"
            autoresize
            class="w-full"
            @update:model-value="(value: string) => emit('update', { template: value })"
          />
        </UFormField>
        <p class="text-muted text-sm">{{ t('editor.text.placeholdersHint') }}</p>
        <ul class="flex flex-wrap gap-1">
          <li v-for="placeholder in placeholders" :key="placeholder.token">
            <UTooltip :text="placeholder.token">
              <UButton
                :label="placeholder.label"
                size="xs"
                color="neutral"
                variant="outline"
                @click="insertPlaceholder(placeholder.token)"
              />
            </UTooltip>
          </li>
        </ul>
      </div>
    </template>
  </UPopover>

  <div class="flex items-center gap-1">
    <USelectMenu
      v-model:open="fontsOpen"
      :model-value="currentFont?.family"
      :placeholder="missingFont ? t('editor.text.missingFont') : t('editor.mixed')"
      :items="familyItems"
      value-key="value"
      size="sm"
      :color="missingFont ? 'warning' : undefined"
      :highlight="missingFont"
      :aria-label="t('editor.text.font')"
      :content="{ align: 'start' }"
      :ui="{ content: 'min-w-64' }"
      class="w-40"
      @update:model-value="(family: string) => chooseFamily(family)"
      @update:open="(open: boolean) => open && emit('openFonts')"
    >
      <template #empty>{{ t('editor.files.noFonts') }}</template>
      <template #item-label="{ item }">
        <span :style="{ fontFamily: `'${item.previewFamily}', sans-serif` }">{{ item.label }}</span>
      </template>
      <template #content-bottom>
        <div class="border-default flex flex-col border-t p-1">
          <UButton
            :label="t('editor.files.uploadFont')"
            icon="i-lucide-upload"
            size="sm"
            color="neutral"
            variant="ghost"
            :loading="uploadingFont"
            @click="afterFontsClose(() => fontInput?.click())"
          />
          <UButton
            :label="t('editor.files.findFonts')"
            icon="i-lucide-external-link"
            to="https://fonts.google.com"
            target="_blank"
            size="sm"
            color="neutral"
            variant="ghost"
            class="w-full"
          />
          <UButton
            v-if="currentFont?.removable"
            :label="t('editor.files.deleteFont')"
            icon="i-lucide-trash-2"
            size="sm"
            color="error"
            variant="ghost"
            @click="afterFontsClose(() => currentFont && emit('removeFont', currentFont.name))"
          />
        </div>
      </template>
    </USelectMenu>
    <USelect
      :model-value="currentFont?.name"
      :placeholder="missingFont ? undefined : t('editor.mixed')"
      :items="styleItems"
      :disabled="styleItems.length < 2"
      size="sm"
      :aria-label="t('editor.text.style')"
      :content="{ align: 'start' }"
      :ui="{ content: 'min-w-48' }"
      class="w-28"
      @update:model-value="(font: string) => emit('update', { font })"
      @update:open="(open: boolean) => open && emit('openFonts')"
    >
      <template #item-label="{ item }">
        <span :style="{ fontFamily: `'${item.previewFamily}', sans-serif` }">{{ item.label }}</span>
      </template>
    </USelect>
  </div>

  <EditorBarField icon="i-lucide-a-large-small" :label="t('editor.text.fontSizePt')">
    <UInputNumber
      :increment="false"
      :decrement="false"
      :model-value="text.fontSizePt ?? null"
      :min="FONT_SIZE_MIN_PT"
      :max="fontSizeMaxPt"
      :step="0.5"
      size="sm"
      :aria-label="t('editor.text.fontSizePt')"
      class="w-14"
      @update:model-value="(value) => setNumber('fontSizePt', value)"
    />
  </EditorBarField>

  <UTooltip :text="t('editor.text.color')">
    <ColorField
      :model-value="text.color ?? ''"
      compact
      :swatches="swatches"
      :label="t('editor.text.color')"
      @update:model-value="(color) => emit('update', { color })"
    />
  </UTooltip>

  <EditorToggleGroup
    :items="alignmentItems(ALIGNMENTS_X)"
    :value="text.alignX"
    :label="t('editor.text.alignX')"
    @select="(alignX) => emit('update', { alignX })"
  />
  <EditorToggleGroup
    :items="alignmentItems(ALIGNMENTS_Y)"
    :value="text.alignY"
    :label="t('editor.text.alignY')"
    @select="(alignY) => emit('update', { alignY })"
  />

  <EditorBarField icon="i-lucide-move-vertical" :label="t('editor.text.lineHeight')">
    <UInputNumber
      :increment="false"
      :decrement="false"
      :model-value="text.lineHeight ?? null"
      :min="LINE_HEIGHT_MIN"
      :max="LINE_HEIGHT_MAX"
      :step="0.1"
      size="sm"
      :aria-label="t('editor.text.lineHeight')"
      class="w-14"
      @update:model-value="(value) => setNumber('lineHeight', value)"
    />
  </EditorBarField>

  <UTooltip :text="t('editor.text.fitToBoxHint')">
    <UToggle
      :model-value="text.fitToBox ?? false"
      icon="i-lucide-scaling"
      size="sm"
      color="neutral"
      variant="ghost"
      active-color="primary"
      active-variant="soft"
      :aria-label="t('editor.text.fitToBox')"
      @update:model-value="(value: boolean) => emit('update', { fitToBox: value })"
    />
  </UTooltip>

  <UPopover :content="{ align: 'start' }">
    <UTooltip :text="t('editor.text.background')">
      <UButton
        icon="i-lucide-paint-bucket"
        size="sm"
        :color="text.background.enabled ? 'primary' : 'neutral'"
        :variant="text.background.enabled ? 'soft' : 'ghost'"
        :aria-label="t('editor.text.background')"
      />
    </UTooltip>
    <template #content>
      <div class="flex w-64 flex-col gap-3 p-3">
        <USwitch
          :model-value="text.background.enabled ?? false"
          :label="t('editor.text.backgroundEnabled')"
          @update:model-value="
            (value: boolean) => emit('update', { background: { enabled: value } })
          "
        />
        <fieldset
          class="flex flex-col gap-3 disabled:opacity-50"
          :disabled="text.background.enabled !== true"
        >
          <UFormField :label="t('editor.text.backgroundColor')">
            <ColorField
              :model-value="text.background.color ?? ''"
              :swatches="swatches"
              :placeholder="mixed(text.background.color)"
              @update:model-value="(color) => emit('update', { background: { color } })"
            />
          </UFormField>
          <UFormField
            :label="t('editor.text.backgroundOpacity')"
            :hint="
              text.background.opacity === undefined
                ? undefined
                : `${Math.round(text.background.opacity * 100)} %`
            "
          >
            <USlider
              :model-value="text.background.opacity"
              :disabled="text.background.enabled !== true"
              :min="0"
              :max="1"
              :step="0.05"
              @update:model-value="
                (value) => {
                  if (typeof value === 'number') emit('update', { background: { opacity: value } });
                }
              "
            />
          </UFormField>
        </fieldset>
      </div>
    </template>
  </UPopover>
</template>
