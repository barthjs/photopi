<script setup lang="ts">
import { computed } from 'vue';

import EditorTextFields, { type EditorFontOption } from '@/components/editor/EditorTextFields.vue';
import { LAYOUT_LIMITS, useLayoutForm } from '@/composables/layout/useLayoutForm';
import { applyTextChange } from '@/lib/editor/texts';

// The fields of the selected texts in the context bar, with the fonts of the server and the placeholders of the print
const layout = useLayoutForm();
const { files, placeholders, selectedTexts } = layout;

// The fonts of the application and of the operating system first, then the uploaded ones,
// each shown in its own font in the list.
const fontOptions = computed<EditorFontOption[]>(() =>
  files.fonts.value.map((font) => ({
    name: font.name,
    family: font.family,
    style: font.style,
    previewFamily: files.familyOf(font.name),
    removable: !font.system,
  })),
);

/** Reads the fonts again and loads all of them into the page, so the list can show each in its font. */
async function onOpenFonts(): Promise<void> {
  await files.load();
  for (const font of files.fonts.value) void files.ensureFont(font.name);
}
</script>

<template>
  <EditorTextFields
    v-if="selectedTexts"
    :text="selectedTexts"
    :fonts="fontOptions"
    :placeholders="placeholders"
    :template-max="LAYOUT_LIMITS.template"
    :uploading-font="files.uploadingFont.value"
    @update="(change) => applyTextChange(selectedTexts!, change)"
    @open-fonts="onOpenFonts"
    @upload-font="files.uploadFont"
    @remove-font="files.removeFont"
  />
</template>
