<script setup lang="ts">
import { useTemplateRef } from 'vue';
import { useI18n } from 'vue-i18n';

import FormModal from '@/components/form/FormModal.vue';
import { useEditDialog } from '@/composables/form/useEditDialog';
import { useFormValidation, type FormErrorTarget } from '@/composables/form/useFormValidation';
import {
  LAYOUT_LIMITS,
  PAPER_MAX_MM,
  PAPER_MIN_MM,
  useLayoutForm,
  type NewLayoutInput,
} from '@/composables/layout/useLayoutForm';
import { FORM_VALIDATE_ON } from '@/lib/form/validation';
import { PAPER_PRESETS, type PaperPreset } from '@/lib/layout/paperPresets';

// Asks for the name, the paper, and the number of slots of a new layout, whose slots fill the paper in an even grid.
// The layout stays a draft in the editor until it is saved, so the dialog stores nothing itself.
type NewLayoutState = {
  name: string;
  widthMM: number;
  heightMM: number;
  slots: number;
};

// The slots a new layout starts with, one for a single photo per print
const DEFAULT_SLOTS = 1;

const { t } = useI18n();
const layout = useLayoutForm();
const form = useTemplateRef<FormErrorTarget>('form');
const [firstPreset] = PAPER_PRESETS;

const {
  open: openProxy,
  state,
  save,
} = useEditDialog<never, NewLayoutState, boolean>({
  open: layout.newLayoutOpen,
  initial: () => ({
    name: '',
    widthMM: firstPreset?.widthMM ?? PAPER_MIN_MM,
    heightMM: firstPreset?.heightMM ?? PAPER_MIN_MM,
    slots: DEFAULT_SLOTS,
  }),
  create: async (current) => layout.createLayout(toInput(current)),
  form,
});

const { validate } = useFormValidation<NewLayoutState>(() => ({
  name: {
    required: 'required',
    max: LAYOUT_LIMITS.name,
  },
}));

/** Takes the paper size of a common paper. */
function applyPreset(preset: PaperPreset): void {
  state.widthMM = preset.widthMM;
  state.heightMM = preset.heightMM;
}

/** Reports whether the paper has the size of a common one. */
function isCurrentPreset(preset: PaperPreset): boolean {
  return state.widthMM === preset.widthMM && state.heightMM === preset.heightMM;
}

/** Turns the fields into the new layout the form starts. */
function toInput(current: NewLayoutState): NewLayoutInput {
  return {
    name: current.name.trim(),
    paper: {
      widthMM: current.widthMM,
      heightMM: current.heightMM,
      safeMarginMM: 0,
    },
    slots: current.slots,
  };
}
</script>

<template>
  <FormModal
    v-model:open="openProxy"
    :title="t('pages.editor.newLayout')"
    form-id="layout-new-form"
    :submit-label="t('common.create')"
  >
    <UForm
      id="layout-new-form"
      ref="form"
      :validate-on="FORM_VALIDATE_ON"
      :state="state"
      :validate="validate"
      class="@container flex flex-col gap-4"
      @submit="void save()"
    >
      <UFormField :label="t('fields.name')" name="name" required>
        <UInput v-model="state.name" :maxlength="LAYOUT_LIMITS.name" class="w-full" />
      </UFormField>

      <div class="flex flex-col gap-2">
        <div class="grid grid-cols-2 gap-2">
          <UFormField :label="t('fields.paper.widthMM')" name="widthMM" required>
            <UInputNumber
              v-model="state.widthMM"
              :min="PAPER_MIN_MM"
              :max="PAPER_MAX_MM"
              class="w-full"
            />
          </UFormField>
          <UFormField :label="t('fields.paper.heightMM')" name="heightMM" required>
            <UInputNumber
              v-model="state.heightMM"
              :min="PAPER_MIN_MM"
              :max="PAPER_MAX_MM"
              class="w-full"
            />
          </UFormField>
        </div>
        <div class="grid grid-cols-2 gap-1 @xs:grid-cols-3">
          <UButton
            v-for="preset in PAPER_PRESETS"
            :key="preset.label"
            :label="preset.label"
            size="xs"
            class="justify-center px-1.5"
            :color="isCurrentPreset(preset) ? 'primary' : 'neutral'"
            :variant="isCurrentPreset(preset) ? 'soft' : 'outline'"
            @click="applyPreset(preset)"
          />
        </div>
      </div>

      <UFormField
        :label="t('pages.editor.newSlots')"
        :description="t('pages.editor.newSlotsHint')"
        name="slots"
        required
      >
        <UInputNumber v-model="state.slots" :min="1" :step="1" class="w-full" />
      </UFormField>
    </UForm>
  </FormModal>
</template>
