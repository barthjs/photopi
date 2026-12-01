<script setup lang="ts">
import { computed, ref, useTemplateRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useToast } from '@nuxt/ui/composables';
import { useIntersectionObserver } from '@vueuse/core';

import { ApiError } from '@/api/client/errors';
import { layoutRepository } from '@/api/repositories/layout';
import { printerRepository } from '@/api/repositories/printer';
import type { PrintSettings } from '@/api/types/config';
import type { LayoutResponse } from '@/api/types/layout';
import type { PaperSizeResponse, PrinterResponse } from '@/api/types/printer';
import ConfigFieldHint from '@/components/config/ConfigFieldHint.vue';
import { useApiError } from '@/composables/form/useApiError';
import { useConfigForm } from '@/composables/config/useConfigForm';
import { useConfirm } from '@/composables/ui/useConfirm';
import { useConnectionTestReport } from '@/composables/config/useConnectionTestReport';
import { useMutation } from '@/composables/form/useMutation';
import { samePaperShape } from '@/lib/layout/layoutGeometry';
import { layoutMenuItems } from '@/lib/layout/layoutItems';

/** The single queue of the log driver. */
const LOG_QUEUE = 'log';

// The printer and the layout used to print a run, with a test of the printer
const { t, n } = useI18n();
const toast = useToast();
const { messageFor } = useApiError();
const { state, fieldProps } = useConfigForm();
const { reportTestConnection } = useConnectionTestReport();
const { confirm } = useConfirm();

const driverItems = computed((): { label: string; value: PrintSettings['driver'] }[] => [
  {
    label: 'CUPS',
    value: 'cups',
  },
  {
    label: t('pages.config.print.driverLog'),
    value: 'log',
  },
]);

// The log driver has a single queue that never stops, so there is no printer to choose, test, resume, or cancel
const printsThroughCUPS = computed(() => state.print.driver === 'cups');
watch(
  () => state.print.driver,
  (driver) => {
    if (driver === 'log') state.print.printerName = LOG_QUEUE;
    else if (state.print.printerName === LOG_QUEUE) state.print.printerName = '';
  },
);

const printers = ref<PrinterResponse[]>([]);
const layouts = ref<LayoutResponse[]>([]);
const paperSizes = ref<PaperSizeResponse[]>([]);
const loadingPrinters = ref(false);
const loadingLayouts = ref(false);
const loadingPaperSizes = ref(false);

/** Reads the printers the print system knows. */
async function loadPrinters(): Promise<void> {
  loadingPrinters.value = true;
  try {
    printers.value = await printerRepository.list();
  } catch (err) {
    toast.add({
      title: messageFor(err),
      icon: 'i-lucide-circle-alert',
      color: 'error',
    });
  } finally {
    loadingPrinters.value = false;
  }
}

/** Reads the stored print layouts. */
async function loadLayouts(): Promise<void> {
  loadingLayouts.value = true;
  try {
    layouts.value = await layoutRepository.list();
  } catch (err) {
    toast.add({
      title: messageFor(err),
      icon: 'i-lucide-circle-alert',
      color: 'error',
    });
  } finally {
    loadingLayouts.value = false;
  }
}

/** Reads the page sizes the driver of the selected printer offers. */
async function loadPaperSizes(): Promise<void> {
  const printerName = state.print.printerName;
  if (!printerName) {
    paperSizes.value = [];
    return;
  }

  loadingPaperSizes.value = true;
  try {
    paperSizes.value = await printerRepository.listPaperSizes(printerName);
  } catch (err) {
    paperSizes.value = [];
    // The running print system does not know a printer of a driver that is not saved yet
    if (err instanceof ApiError && err.code === 'not_found') return;
    toast.add({
      title: messageFor(err),
      icon: 'i-lucide-circle-alert',
      color: 'error',
    });
  } finally {
    loadingPaperSizes.value = false;
  }
}

// The configuration page shows every section at once, so the print system is only asked once the section is in view
const sectionVisible = ref(false);
const card = useTemplateRef('card');
const { stop: stopObserving } = useIntersectionObserver(card, ([entry]) => {
  if (!entry?.isIntersecting) return;
  stopObserving();
  sectionVisible.value = true;
  void loadPrinters();
  void loadLayouts();
});

watch(
  () => [sectionVisible.value, state.print.printerName] as const,
  ([visible]) => {
    if (visible) void loadPaperSizes();
  },
);

const selectedPrinterStatus = computed(() => {
  const status = printers.value.find((printer) => printer.name === state.print.printerName)?.status;
  return status && t(`printer.status.${status}`);
});

// The select reserves the empty string to clear the selection and rejects it as an item value.
// No paper size therefore uses null and maps it to the empty paper size of the configuration.
const paperSizeSelection = computed<string | null>({
  get: () => state.print.paperSize || null,
  set: (value) => {
    state.print.paperSize = value ?? '';
  },
});

const paperSizeItems = computed(() => {
  const items = paperSizes.value.map((size) => ({
    label: size.name,
    value: size.name,
    description: [
      size.widthMM > 0 ? `${n(size.widthMM)} × ${n(size.heightMM)} mm` : '',
      size.default ? t('pages.config.print.paperSizeDefault') : '',
    ]
      .filter(Boolean)
      .join(' · '),
  }));
  // A stored size the driver no longer offers stays selectable, so it shows instead of an empty field
  const stored = state.print.paperSize;
  if (stored && !items.some((item) => item.value === stored)) {
    items.push({
      label: stored,
      value: stored,
      description: '',
    });
  }
  return items;
});

const effectivePaperSize = computed(() =>
  paperSizes.value.find((size) =>
    state.print.paperSize ? size.name === state.print.paperSize : size.default,
  ),
);

const selectedLayout = computed(() =>
  layouts.value.find((layout) => layout.name === state.print.layout),
);

// A layout with another number of slots than photos per run leaves slots blank or photos unprinted
const slotMismatch = computed(
  () =>
    selectedLayout.value !== undefined && selectedLayout.value.slots !== state.capture.imagesPerRun,
);

const paperMismatch = computed(() => {
  const paper = effectivePaperSize.value;
  const layout = selectedLayout.value;
  if (!paper || paper.widthMM <= 0 || !layout) return false;
  return !samePaperShape(
    {
      widthMM: layout.paperWidthMM,
      heightMM: layout.paperHeightMM,
    },
    paper,
  );
});

const { mutate: resumePrinter, pending: resumingPrinter } = useMutation(
  async () =>
    printerRepository.resume({
      printerName: state.print.printerName,
    }),
  {
    success: () => t('pages.config.print.resumeSuccess'),
    onSuccess: loadPrinters,
  },
);

const { mutate: cancelJobs, pending: cancelingJobs } = useMutation(
  async () =>
    printerRepository.cancel({
      printerName: state.print.printerName,
    }),
  {
    confirm: async () =>
      confirm({
        title: t('pages.config.print.cancelConfirmTitle'),
        description: t('pages.config.print.cancelConfirmText', {
          printer: state.print.printerName,
        }),
        confirmLabel: t('pages.config.print.cancelJobs'),
        color: 'error',
        icon: 'i-lucide-list-x',
      }),
    success: () => t('pages.config.print.cancelSuccess'),
    onSuccess: loadPrinters,
  },
);

const { mutate: testPrinter, pending: testingPrinter } = useMutation(
  async () =>
    printerRepository.test({
      printerName: state.print.printerName,
    }),
  {
    onSuccess: reportTestConnection,
  },
);
</script>

<template>
  <UCard ref="card" variant="subtle">
    <!--
      The switch takes a row of its own, the printer of CUPS stands next to the print system that asks for it,
      and the layout starts a row below them.
    -->
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
      <p class="text-muted text-sm sm:col-span-2">{{ t('pages.config.print.hint') }}</p>
      <div class="grid grid-cols-1 gap-4 sm:col-span-2 sm:grid-cols-2">
        <UFormField :label="t('fields.print.enabled')" name="print.enabled">
          <template #label="{ label }">
            <span class="inline-flex items-center gap-1.5">
              {{ label }}
              <ConfigFieldHint path="print.enabled" />
            </span>
          </template>
          <USwitch v-model="state.print.enabled" v-bind="fieldProps('print.enabled')" />
        </UFormField>
      </div>
      <UFormField :label="t('fields.print.driver')" name="print.driver">
        <template #hint>
          <ConfigFieldHint path="print.driver" :options="driverItems" />
        </template>
        <USelect
          v-model="state.print.driver"
          v-bind="fieldProps('print.driver')"
          :items="driverItems"
          class="w-full"
        />
      </UFormField>
      <UFormField
        v-if="state.print.enabled && printsThroughCUPS"
        :label="t('fields.print.printerName')"
        :help="
          selectedPrinterStatus &&
          t('pages.config.print.printerStatus', { status: selectedPrinterStatus })
        "
        name="print.printerName"
        required
      >
        <template #hint>
          <ConfigFieldHint path="print.printerName" />
        </template>
        <USelectMenu
          v-model="state.print.printerName"
          v-bind="fieldProps('print.printerName')"
          value-key="name"
          label-key="name"
          :items="printers"
          :placeholder="t('pages.config.print.printerNone')"
          class="w-full"
        >
          <template #trailing>
            <UButton
              icon="i-lucide-refresh-cw"
              size="xs"
              color="neutral"
              variant="ghost"
              :loading="loadingPrinters"
              :aria-label="t('pages.config.print.reloadPrinters')"
              @click.stop="loadPrinters"
            />
          </template>
        </USelectMenu>
      </UFormField>
      <template v-if="state.print.enabled">
        <UFormField
          class="sm:col-start-1"
          :label="t('fields.print.layout')"
          :help="
            selectedLayout &&
            t('pages.config.print.layoutDescription', {
              width: selectedLayout.paperWidthMM,
              height: selectedLayout.paperHeightMM,
              slots: selectedLayout.slots,
            })
          "
          name="print.layout"
          required
        >
          <template #hint>
            <ConfigFieldHint path="print.layout" :help="t('pages.config.print.layoutHint')" />
          </template>
          <USelectMenu
            v-model="state.print.layout"
            v-bind="fieldProps('print.layout')"
            value-key="name"
            label-key="name"
            :items="layoutMenuItems(layouts)"
            :placeholder="t('pages.config.print.layoutNone')"
            class="w-full"
          >
            <template #trailing>
              <UButton
                icon="i-lucide-refresh-cw"
                size="xs"
                color="neutral"
                variant="ghost"
                :loading="loadingLayouts"
                :aria-label="t('pages.config.print.reloadLayouts')"
                @click.stop="loadLayouts"
              />
            </template>
          </USelectMenu>
        </UFormField>
        <UFormField :label="t('fields.print.paperSize')" name="print.paperSize">
          <template #hint>
            <ConfigFieldHint path="print.paperSize" :help="t('pages.config.print.paperSizeHint')" />
          </template>
          <USelectMenu
            v-model="paperSizeSelection"
            v-bind="fieldProps('print.paperSize')"
            value-key="value"
            :items="paperSizeItems"
            :loading="loadingPaperSizes"
            :placeholder="t('pages.config.print.paperSizeNone')"
            clear
            class="w-full"
          />
        </UFormField>
        <UFormField :label="t('fields.print.mediaCapacity')" name="print.mediaCapacity">
          <template #hint>
            <ConfigFieldHint
              path="print.mediaCapacity"
              :help="t('pages.config.print.mediaCapacityHint')"
            />
          </template>
          <UInputNumber
            v-model="state.print.mediaCapacity"
            v-bind="fieldProps('print.mediaCapacity')"
            :min="0"
            :max="10000"
            class="w-full"
          />
        </UFormField>
      </template>
      <UAlert
        v-if="state.print.enabled && slotMismatch && selectedLayout"
        class="sm:col-span-2"
        color="warning"
        variant="subtle"
        icon="i-lucide-triangle-alert"
        :title="
          t('pages.config.print.slotMismatch', {
            slots: selectedLayout.slots,
            images: state.capture.imagesPerRun,
          })
        "
      />
      <UAlert
        v-if="state.print.enabled && paperMismatch && effectivePaperSize && selectedLayout"
        class="sm:col-span-2"
        color="warning"
        variant="subtle"
        icon="i-lucide-triangle-alert"
        :title="
          t('pages.config.print.paperMismatch', {
            paper: effectivePaperSize.name,
          })
        "
      />
      <div class="sm:col-span-2">
        <UButton
          :label="t('pages.config.print.manageLayouts')"
          icon="i-lucide-layout-grid"
          size="sm"
          color="neutral"
          variant="link"
          :to="{ name: 'layouts' }"
        />
      </div>
      <div
        v-if="state.print.enabled && printsThroughCUPS"
        class="flex flex-wrap items-center gap-1.5 sm:col-span-2"
      >
        <UButton
          :label="t('pages.config.testConnection')"
          icon="i-lucide-plug-zap"
          color="neutral"
          variant="outline"
          :loading="testingPrinter"
          :disabled="!state.print.printerName"
          @click="testPrinter()"
        />
        <UButton
          :label="t('pages.config.print.resume')"
          icon="i-lucide-play"
          color="neutral"
          variant="outline"
          class="ms-2"
          :loading="resumingPrinter"
          :disabled="!state.print.printerName"
          @click="resumePrinter()"
        />
        <UButton
          :label="t('pages.config.print.cancelJobs')"
          icon="i-lucide-list-x"
          color="error"
          variant="outline"
          class="ms-2"
          :loading="cancelingJobs"
          :disabled="!state.print.printerName"
          @click="cancelJobs()"
        />
      </div>
    </div>
  </UCard>
</template>
