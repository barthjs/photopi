<script setup lang="ts">
import { ref, useTemplateRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import { useSaveShortcut } from '@/composables/form/useSaveShortcut';
import { focusFieldOnOpen, focusFirstField } from '@/lib/form/focus';
import { SUBMIT_ANOTHER_ATTRIBUTE } from '@/lib/form/submit';

// A dialog with a form in its body, cancel on the left of its footer and the submit button on the right.
// The submit button submits the form with the id formId, and so do Enter and Ctrl+S.
// Cancel, Escape and the close button close it through the open model,
// whose owner asks first while there are unsaved changes.
// A click beside the dialog leaves it open, since a stray click would otherwise end the input.
// The slot footer-start takes side actions next to cancel, the slot footer-end further ways to submit.
// The buttons stay in one row on a phone and only wrap once they do not fit. Opening it focuses the first field.
// With anotherLabel, a second submit button saves a new record and keeps the dialog open for the next,
// see useEditDialog, and the first field takes the focus again once that save is done.
const props = defineProps<{
  title: string;
  formId: string;
  submitLabel: string;
  anotherLabel?: string;
  description?: string;
  loading?: boolean;
  disabled?: boolean;
  ui?: Record<string, string>;
}>();

const open = defineModel<boolean>('open', {
  required: true,
});

defineSlots<{
  default: () => unknown;
  'footer-start'?: () => unknown;
  'footer-end'?: () => unknown;
}>();

const { t } = useI18n();

const body = useTemplateRef<HTMLElement>('body');

// The attribute by which useEditDialog tells the button for another record from the main one
const anotherMarker = {
  [SUBMIT_ANOTHER_ATTRIBUTE]: '',
};

// Whether the running save came from the button for another record
const savingAnother = ref(false);

watch(
  () => props.loading,
  (loading, wasLoading) => {
    if (loading || !wasLoading || !savingAnother.value) return;
    savingAnother.value = false;
    if (open.value) focusFirstField(body.value);
  },
);

/** Submits the form like its submit button, so the checks of the form run as well. */
function submit(): void {
  savingAnother.value = false;
  const form = document.getElementById(props.formId);
  if (form instanceof HTMLFormElement) form.requestSubmit();
}

const { kbds } = useSaveShortcut(
  submit,
  () => open.value && !props.loading && !props.disabled,
  body,
);

/** Keeps the dialog open when a click lands beside it. */
function keepOpen(event: Event): void {
  event.preventDefault();
}
</script>

<template>
  <UModal
    v-model:open="open"
    :title="title"
    :description="description"
    :content="{
      onOpenAutoFocus: focusFieldOnOpen,
      onPointerDownOutside: keepOpen,
    }"
    :ui="ui"
  >
    <template #body>
      <div ref="body">
        <slot />
      </div>
    </template>
    <template #footer>
      <div class="flex w-full flex-wrap items-center gap-2">
        <UButton variant="ghost" color="neutral" :disabled="loading" @click="open = false">
          {{ t('common.cancel') }}
        </UButton>
        <slot name="footer-start" />
        <div class="ms-auto flex flex-wrap items-center justify-end gap-2">
          <slot name="footer-end" />
          <!-- Enter in a field sends the form with its first submit button, so the main one comes first in the DOM -->
          <UTooltip :text="submitLabel" :kbds="kbds">
            <UButton
              type="submit"
              :form="formId"
              :loading="loading"
              :disabled="disabled"
              @click="savingAnother = false"
            >
              {{ submitLabel }}
            </UButton>
          </UTooltip>
          <UButton
            v-if="anotherLabel"
            type="submit"
            :form="formId"
            variant="outline"
            :disabled="loading || disabled"
            v-bind="anotherMarker"
            class="order-first"
            @click="savingAnother = true"
          >
            {{ anotherLabel }}
          </UButton>
        </div>
      </div>
    </template>
  </UModal>
</template>
