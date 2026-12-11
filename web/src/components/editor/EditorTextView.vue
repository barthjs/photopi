<script setup lang="ts">
import { computed } from 'vue';

import { tabularMeasure } from '@/lib/browser/fonts';
import { layoutText, type TextMeasure } from '@/lib/editor/textLayout';
import { MM_PER_PT, type EditorText } from '@/lib/editor/texts';

// The lines of a text in its box, broken and placed by the rules of textLayout and drawn in its font.
// Until the font has loaded, the text shows in the fallback font of the browser with estimated widths.
// It is styled inline, so pages without Tailwind can show it as well.
const props = defineProps<{
  text: EditorText;
  // The text with its placeholders filled
  content: string;
  // The size of the box on screen before zooming, in pixels
  width: number;
  height: number;
  // The screen pixels per millimeter before zooming
  pxPerMm: number;
  // The family the font is loaded under, its measure once it has loaded, and its extent if the font list knows it
  family: string;
  measure: TextMeasure | null;
  ascent?: number;
  descent?: number;
  // The radius of the corners of the background on screen before zooming, in pixels
  backgroundRadius?: number;
  // Draws and measures figures at equal width where the font has them
  tabularFigures?: boolean;
}>();

// The size of the smallest font and of a step a text that fits its box shrinks by, as textLayout expects them
const MIN_FONT_SIZE_PT = 6;
const FIT_STEP_PT = 0.5;
// The width of a character in the fallback font relative to the font size, until the font has loaded
const ESTIMATED_CHARACTER_WIDTH = 0.55;
// The extent of a font above and below the baseline when the font list does not know it
const ESTIMATED_ASCENT = 0.9;
const ESTIMATED_DESCENT = 0.25;

// The text fills the box of its element and keeps the spaces of its lines
const BOX_STYLE = {
  position: 'absolute',
  top: '0',
  left: '0',
  width: '100%',
  height: '100%',
  overflow: 'hidden',
  pointerEvents: 'none',
} as const;
const LINE_STYLE = {
  whiteSpace: 'pre',
} as const;
const TABULAR_LINE_STYLE = {
  ...LINE_STYLE,
  fontVariantNumeric: 'tabular-nums',
} as const;

// The measure of the font with figures at equal width if the text sets them, kept while the font stays
const fontMeasure = computed(() =>
  props.tabularFigures && props.measure
    ? tabularMeasure(props.family, props.measure)
    : props.measure,
);

const lines = computed(() => {
  const ptToPx = MM_PER_PT * props.pxPerMm;
  const measure =
    fontMeasure.value ?? ((line: string) => Array.from(line).length * ESTIMATED_CHARACTER_WIDTH);
  return layoutText(
    props.content,
    {
      width: props.width,
      height: props.height,
      fontSize: props.text.fontSizePt * ptToPx,
      lineHeight: props.text.lineHeight,
      ascent: props.ascent ?? ESTIMATED_ASCENT,
      descent: props.descent ?? ESTIMATED_DESCENT,
      fit: props.text.fitToBox,
      minFontSize: MIN_FONT_SIZE_PT * ptToPx,
      fitStep: FIT_STEP_PT * ptToPx,
      alignY: props.text.alignY,
    },
    measure,
  );
});

/** Returns where a line starts by the horizontal alignment of the text. */
function lineX(width: number): number {
  if (props.text.alignX === 'center') return (props.width - width) / 2;
  if (props.text.alignX === 'right') return props.width - width;
  return 0;
}
</script>

<template>
  <svg
    :style="BOX_STYLE"
    :viewBox="`0 0 ${Math.max(width, 1)} ${Math.max(height, 1)}`"
    preserveAspectRatio="none"
    aria-hidden="true"
  >
    <rect
      v-if="text.background.enabled"
      width="100%"
      height="100%"
      :fill="text.background.color"
      :rx="backgroundRadius"
      :ry="backgroundRadius"
      :fill-opacity="text.background.opacity"
    />
    <text
      v-for="(line, index) in lines.lines"
      :key="index"
      :x="lineX(line.width)"
      :y="line.baseline"
      :fill="text.color"
      :font-size="lines.fontSize"
      :font-family="`'${family}', sans-serif`"
      :style="tabularFigures ? TABULAR_LINE_STYLE : LINE_STYLE"
      v-text="line.text"
    />
  </svg>
</template>
