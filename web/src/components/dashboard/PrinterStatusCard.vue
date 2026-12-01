<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useIntervalFn } from '@vueuse/core';

import { printerRepository } from '@/api/repositories/printer';
import type { PrintStatusResponse } from '@/api/types/printer';
import { useApiError } from '@/composables/form/useApiError';
import { useMutation } from '@/composables/form/useMutation';
import { useConfirm } from '@/composables/ui/useConfirm';
import { printerReasonKey } from '@/lib/print/printerReason';

/** How often the state of the printer is read while the dashboard is open. */
const REFRESH_INTERVAL_MS = 10_000;

// The state of the printer during an event, with the actions the team needs at the printer
const { t, te, n } = useI18n();
const { messageFor } = useApiError();
const { confirm } = useConfirm();

const status = ref<PrintStatusResponse | null>(null);
const loadError = ref<unknown>(null);

/** Reads the state of the printer and keeps the last one while a read fails. */
async function load(): Promise<void> {
  try {
    status.value = await printerRepository.getStatus();
    loadError.value = null;
  } catch (err) {
    loadError.value = err;
  }
}

onMounted(load);
useIntervalFn(() => void load(), REFRESH_INTERVAL_MS);

const stopped = computed(
  () =>
    status.value !== null &&
    (!status.value.accepting || !['idle', 'printing'].includes(status.value.status)),
);

const statusColor = computed(() => {
  if (!status.value) return 'neutral';
  if (stopped.value) return 'error';
  return status.value.reasons.length > 0 ? 'warning' : 'success';
});

/** Returns the text of a reason the printer reports, or the reason itself for one without a translation. */
function reasonLabel(reason: string): string {
  const key = `printer.reason.${printerReasonKey(reason)}`;
  return te(key) ? t(key) : reason;
}

const mediaShare = computed(() =>
  status.value && status.value.mediaCapacity > 0
    ? (status.value.mediaLeft / status.value.mediaCapacity) * 100
    : 0,
);

const { mutate: resume, pending: resuming } = useMutation(
  async () =>
    printerRepository.resume({
      printerName: status.value?.printerName ?? '',
    }),
  {
    success: () => t('pages.config.print.resumeSuccess'),
    onSuccess: load,
  },
);

const { mutate: resetMedia, pending: resettingMedia } = useMutation(
  async () => printerRepository.resetMedia(),
  {
    confirm: async () =>
      confirm({
        title: t('pages.dashboard.printer.mediaResetConfirmTitle'),
        description: t('pages.dashboard.printer.mediaResetConfirmText', {
          capacity: status.value?.mediaCapacity ?? 0,
        }),
        confirmLabel: t('pages.dashboard.printer.mediaReset'),
        icon: 'i-lucide-refresh-ccw',
      }),
    success: () => t('pages.dashboard.printer.mediaResetSuccess'),
    onSuccess: load,
  },
);
</script>

<template>
  <UCard variant="subtle">
    <template #header>
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h2 class="text-highlighted heading-section">{{ t('pages.dashboard.printer.title') }}</h2>
        <div v-if="status" class="flex flex-wrap gap-2">
          <UButton
            v-if="stopped && status.status !== 'unavailable'"
            :label="t('pages.config.print.resume')"
            icon="i-lucide-play"
            :loading="resuming"
            @click="resume()"
          />
          <UButton
            v-if="status.mediaCapacity > 0"
            :label="t('pages.dashboard.printer.mediaReset')"
            icon="i-lucide-refresh-ccw"
            color="neutral"
            variant="outline"
            :loading="resettingMedia"
            @click="resetMedia()"
          />
        </div>
      </div>
    </template>

    <USkeleton v-if="!status && !loadError" class="h-16 w-full" />

    <UAlert
      v-else-if="!status"
      :title="t('pages.dashboard.printer.loadError')"
      :description="messageFor(loadError)"
      icon="i-lucide-circle-alert"
      color="error"
      variant="subtle"
    />

    <div v-else class="flex flex-col gap-4">
      <div class="flex flex-wrap items-center gap-2">
        <UBadge
          :label="
            status.accepting || status.status === 'unavailable'
              ? t(`printer.status.${status.status}`)
              : t('pages.dashboard.printer.rejecting')
          "
          :color="statusColor"
          variant="subtle"
          size="lg"
        />
        <span class="text-muted text-sm">{{ status.printerName }}</span>
      </div>

      <ul v-if="status.reasons.length > 0" class="flex flex-col gap-1 text-sm">
        <li v-for="reason in status.reasons" :key="reason" class="flex items-center gap-2">
          <UIcon name="i-lucide-triangle-alert" class="text-warning size-4 shrink-0" />
          {{ reasonLabel(reason) }}
        </li>
      </ul>

      <div v-if="status.mediaCapacity > 0" class="flex flex-col gap-1">
        <div class="flex justify-between gap-2 text-sm">
          <span>{{ t('pages.dashboard.printer.media') }}</span>
          <span class="text-highlighted font-medium">
            {{
              t('pages.dashboard.printer.mediaLeft', {
                left: n(status.mediaLeft),
                capacity: n(status.mediaCapacity),
              })
            }}
          </span>
        </div>
        <UProgress
          :model-value="mediaShare"
          :color="status.mediaLow ? 'warning' : 'primary'"
          :aria-label="t('pages.dashboard.printer.media')"
        />
      </div>

      <ul v-if="status.markers.length > 0" class="flex flex-col gap-1 text-sm">
        <li v-for="marker in status.markers" :key="marker.name" class="flex justify-between gap-2">
          <span>{{ marker.name }}</span>
          <span class="text-muted">
            {{
              marker.level === null
                ? t('pages.dashboard.printer.markerUnknown')
                : `${n(marker.level)} %`
            }}
          </span>
        </li>
      </ul>

      <p v-if="loadError" class="text-error text-sm">
        {{ t('pages.dashboard.printer.loadError') }}
      </p>
    </div>
  </UCard>
</template>
