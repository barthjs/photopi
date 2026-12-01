<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, useTemplateRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import QRCode from 'qrcode';

import { ApiError } from '@/api/client/errors';
import { shareRepository } from '@/api/repositories/share';
import type { ShareEmailRequest } from '@/api/types/share';
import VirtualKeyboard from '@/components/form/VirtualKeyboard.vue';
import { useApiError } from '@/composables/form/useApiError';
import { useFormValidation, type FormErrorTarget } from '@/composables/form/useFormValidation';
import { useMutation } from '@/composables/form/useMutation';
import { useOnScreenKeyboard } from '@/composables/kiosk/useOnScreenKeyboard';
import { useShareJob } from '@/composables/kiosk/useShareJob';
import { useInactivityTimer } from '@/composables/timer/useInactivityTimer';
import { useConfirm } from '@/composables/ui/useConfirm';
import { FORM_VALIDATE_ON } from '@/lib/form/validation';
import { useBoothStore } from '@/stores/booth';
import { useMetaStore } from '@/stores/meta';

const GENERAL_TIMEOUT_MS = 90_000;
const DISABLED_TIMEOUT_MS = 10_000;
const SUCCESS_TIMEOUT_MS = 10_000;
const LOCKOUT_TIMEOUT_MS = 60_000;
const QR_CODE_SIZE = 512;

const { t } = useI18n();
const router = useRouter();
const booth = useBoothStore();
const metaStore = useMetaStore();
const { messageFor } = useApiError();
const { confirm, settle } = useConfirm();

const emailEnabled = computed(() => metaStore.meta?.share.emailEnabled ?? false);
const cloudEnabled = computed(() => metaStore.meta?.share.cloudEnabled ?? false);
const printEnabled = computed(() => metaStore.meta?.share.printEnabled ?? false);
const sharingConfigured = computed(
  () => emailEnabled.value || cloudEnabled.value || printEnabled.value,
);

const inactivity = useInactivityTimer(
  () =>
    void router.push({
      name: 'welcome',
    }),
);

const emailState = reactive<ShareEmailRequest>({
  email: '',
});
const emailForm = useTemplateRef<FormErrorTarget>('emailForm');

// The server also checks the format of the address, the client only that it is given
const { validate: validateEmail } = useFormValidation<ShareEmailRequest>(() => ({
  email: {
    required: 'required',
  },
}));
const emailError = ref('');
// A guest with a real keyboard types right into the field
const {
  open: keyboardOpen,
  onFocus: onEmailFocus,
  toggle: toggleKeyboard,
  close: closeKeyboard,
} = useOnScreenKeyboard();
const emailJob = useShareJob(async () => shareRepository.getEmail(booth.run!));
const emailSent = computed(() => emailJob.phase.value === 'done');

/** Returns the message for a failed email, naming the admin contact if there is one. */
function emailFailedMessage(): string {
  const adminEmail = metaStore.meta?.share.adminEmail;
  return adminEmail
    ? t('pages.share.emailFailedContact', {
        adminEmail,
        run: booth.run,
      })
    : t('pages.share.emailFailed');
}

const { mutate: sendEmail, pending: sendingEmail } = useMutation(
  async () =>
    shareRepository.sendEmail(booth.run!, {
      email: emailState.email,
    }),
  {
    form: emailForm,
    values: emailState,
    toast: false,
    onSuccess: () => {
      emailError.value = '';
      closeKeyboard();
      emailJob.track();
    },
    onError: (err) => {
      // An email of this run is already on its way, its state is all that is left to follow
      if (err instanceof ApiError && err.code === 'conflict') {
        emailJob.track();
        return true;
      }

      emailError.value =
        err instanceof ApiError && err.code === 'rate_limited'
          ? messageFor(err)
          : emailFailedMessage();

      // The backend limits the attempts per run. Another attempt would fail the same way,
      // so the page returns to the welcome screen sooner.
      if (err instanceof ApiError && err.code === 'rate_limited') {
        inactivity.arm(LOCKOUT_TIMEOUT_MS);
      }
      return true;
    },
  },
);

const sending = computed(() => sendingEmail.value || emailJob.phase.value === 'pending');

watch(emailJob.phase, (phase) => {
  if (phase === 'failed') {
    emailError.value =
      emailJob.reason.value === 'unreachable'
        ? t('pages.share.emailUnreachable')
        : emailFailedMessage();
  }
});

const printJob = useShareJob(async () => shareRepository.getPrint(booth.run!));
const printOffered = computed(
  () => printEnabled.value && ['idle', 'failed'].includes(printJob.phase.value),
);

const { mutate: submitPrint, pending: submittingPrint } = useMutation(
  async () => shareRepository.print(booth.run!),
  {
    toast: false,
    onSuccess: () => {
      printJob.track();
    },
    onError: (err) => {
      // The printer is not ready, the guest may try again once it is
      if (err instanceof ApiError && err.code === 'conflict') {
        printJob.fail('queue_unavailable');
        return true;
      }

      // The backend limits the attempts per run, so a retry would fail the same way
      if (err instanceof ApiError && err.code === 'rate_limited') {
        inactivity.arm(LOCKOUT_TIMEOUT_MS);
      }
      printJob.fail('failed');
      return true;
    },
  },
);

const printing = computed(() => ['pending', 'printing'].includes(printJob.phase.value));

const printMessage = computed(() => {
  switch (printJob.phase.value) {
    case 'pending':
      return t('pages.share.printPending');
    case 'printing':
      return t('pages.share.printPrinting');
    case 'waiting':
      return t('pages.share.printWaiting');
    case 'done':
      return t('pages.share.printSuccess');
    case 'failed':
      return printJob.reason.value === 'queue_unavailable'
        ? t('pages.share.printQueueUnavailable')
        : t('pages.share.printFailed');
    default:
      return '';
  }
});

// The guest is done once every offered way to get the photos is used, so the page returns sooner
const finished = computed(
  () =>
    (!emailEnabled.value || emailSent.value) &&
    (!printEnabled.value || printJob.phase.value === 'done'),
);
watch(finished, (done) => {
  if (done) inactivity.arm(SUCCESS_TIMEOUT_MS);
});

const printPromptShown = computed(
  () => !emailEnabled.value && printEnabled.value && printJob.phase.value !== 'done',
);
const cloudPromptShown = computed(
  () => !emailEnabled.value && !printPromptShown.value && cloudEnabled.value,
);

const actionCount = computed(
  () => Number(emailEnabled.value && !emailSent.value) + Number(printOffered.value),
);

const previewPages = ref<number[] | null>(null);
const previewFailed = ref(false);
const previewIndex = ref(0);
const previewCarousel = useTemplateRef('previewCarousel');

/** Reads how many pages the print has, so the preview can page through them. */
async function loadPrintPreview(run: number): Promise<void> {
  try {
    const { pages } = await shareRepository.getPrintPreview(run);
    previewPages.value = Array.from(
      {
        length: pages,
      },
      (_, index) => index + 1,
    );
  } catch {
    previewFailed.value = true;
  }
}

const cloudJob = useShareJob(async () => shareRepository.getCloudUpload(booth.run!));
const qrCode = ref('');

watch(cloudJob.url, async (url) => {
  if (!url) return;
  qrCode.value = await QRCode.toDataURL(url, {
    width: QR_CODE_SIZE,
    margin: 1,
  });
});

/** Starts sharing the run as a link and follows it until the QR code can be shown. */
async function startCloudUpload(run: number): Promise<void> {
  try {
    await shareRepository.startCloudUpload(run);
    cloudJob.track();
  } catch {
    cloudJob.fail('failed');
  }
}

onMounted(async () => {
  if (booth.run === null) {
    await router.replace({
      name: 'welcome',
    });
    return;
  }

  // Without sharing, the screen offers nothing to do, so input does not keep it open
  if (!sharingConfigured.value) {
    inactivity.armFixed(DISABLED_TIMEOUT_MS);
    return;
  }

  inactivity.arm(GENERAL_TIMEOUT_MS);

  await Promise.all([
    printEnabled.value ? loadPrintPreview(booth.run) : undefined,
    cloudEnabled.value ? startCloudUpload(booth.run) : undefined,
  ]);
});

// A timeout leaves the page while the dialog may still be open, which only belongs to this page
onBeforeUnmount(() => settle(false));

/** Asks before the guest finishes and then returns to the welcome screen. */
async function confirmFinish(): Promise<void> {
  const confirmed = await confirm({
    title: t('pages.share.finishDialog.title'),
    description: t('pages.share.finishDialog.text'),
    confirmLabel: t('pages.share.finishDialog.confirm'),
    cancelLabel: t('pages.share.finishDialog.back'),
  });
  if (confirmed) onFinish();
}

/** Returns to the welcome screen. */
function onFinish(): void {
  void router.push({
    name: 'welcome',
  });
}
</script>

<template>
  <div class="relative flex h-full flex-col items-center overflow-hidden p-4">
    <div
      v-if="!sharingConfigured"
      class="flex flex-1 flex-col items-center justify-center gap-3 text-center"
    >
      <UIcon name="i-lucide-heart" class="text-primary size-12" />
      <p class="text-highlighted text-2xl font-semibold">{{ t('pages.share.disabledMessage') }}</p>
      <UButton :label="t('pages.share.finish')" size="xl" class="mt-6" @click="onFinish" />
    </div>

    <template v-else>
      <div class="flex w-full flex-1 flex-col items-center gap-3 overflow-hidden">
        <p
          v-if="emailEnabled"
          class="text-highlighted w-full max-w-2xl shrink-0 text-center text-lg font-medium"
        >
          {{
            emailSent
              ? t('pages.share.emailSuccess', { email: emailState.email })
              : t('pages.share.emailPrompt')
          }}
        </p>
        <p
          v-else-if="printPromptShown"
          class="text-highlighted w-full max-w-2xl shrink-0 text-center text-lg font-medium"
        >
          {{ t('pages.share.printPrompt') }}
        </p>
        <p
          v-else-if="cloudPromptShown"
          class="text-highlighted w-full max-w-2xl shrink-0 text-center text-lg font-medium"
        >
          {{ t('pages.share.cloudPrompt') }}
        </p>

        <UForm
          ref="emailForm"
          :validate-on="FORM_VALIDATE_ON"
          :state="emailState"
          :validate="validateEmail"
          class="flex w-full max-w-2xl shrink-0 flex-col items-center gap-3"
          @submit="sendEmail()"
        >
          <UFormField
            v-if="emailEnabled && !emailSent"
            name="email"
            :ui="{ error: 'text-center text-base font-medium' }"
            class="w-full shrink-0"
          >
            <UInput
              v-model="emailState.email"
              type="email"
              autocomplete="off"
              :inputmode="keyboardOpen ? 'none' : 'email'"
              icon="i-lucide-mail"
              size="xl"
              :placeholder="t('pages.share.emailPlaceholder')"
              class="w-full"
              @focus="onEmailFocus"
            >
              <template #trailing>
                <UButton
                  icon="i-lucide-keyboard"
                  :color="keyboardOpen ? 'primary' : 'neutral'"
                  variant="link"
                  :aria-label="t('keyboard.toggle')"
                  @click="toggleKeyboard"
                />
              </template>
            </UInput>
          </UFormField>
          <p v-if="emailError" class="text-error shrink-0 text-center text-base font-medium">
            {{ emailError }}
          </p>

          <div
            v-if="actionCount > 0"
            class="grid w-full shrink-0 gap-3"
            :class="actionCount > 1 ? 'grid-cols-2' : 'grid-cols-1'"
          >
            <UButton
              v-if="emailEnabled && !emailSent"
              :label="t('pages.share.emailSend')"
              icon="i-lucide-send"
              type="submit"
              size="xl"
              block
              :loading="sending"
            />
            <UButton
              v-if="printOffered"
              :label="t('pages.share.printSend')"
              icon="i-lucide-printer"
              size="xl"
              block
              :loading="submittingPrint"
              @click="submitPrint()"
            />
          </div>
          <div
            v-if="printEnabled && printMessage"
            class="text-muted flex shrink-0 items-center justify-center gap-2 text-base font-medium"
            :class="{ 'text-error': printJob.phase.value === 'failed' }"
            role="status"
          >
            <UIcon
              v-if="printing"
              name="i-lucide-loader-circle"
              class="size-5 shrink-0 animate-spin"
            />
            <p class="text-center">{{ printMessage }}</p>
          </div>
        </UForm>

        <div class="relative flex min-h-0 w-full flex-1 justify-center">
          <div class="flex min-h-0 w-full max-w-2xl gap-4">
            <div
              v-if="printEnabled && booth.run !== null"
              class="flex min-h-0 min-w-0 flex-1 flex-col items-center justify-center gap-2"
            >
              <p v-if="previewFailed" class="text-muted text-center text-sm">
                {{ t('pages.share.printPreviewFailed') }}
              </p>
              <USkeleton v-else-if="previewPages === null" class="h-full w-full" />
              <template v-else>
                <UCarousel
                  ref="previewCarousel"
                  v-slot="{ item }"
                  :items="previewPages"
                  :ui="{
                    root: 'min-h-0 w-full flex-1',
                    viewport: 'h-full',
                    container: 'h-full',
                    item: 'flex h-full items-center justify-center',
                  }"
                  @select="(index: number) => (previewIndex = index)"
                >
                  <img
                    :src="shareRepository.printPreviewUrl(booth.run, item)"
                    :alt="t('pages.share.printPreviewAlt', { page: item })"
                    class="ring-default max-h-full max-w-full rounded-lg object-contain shadow-sm ring-1"
                    @error="previewFailed = true"
                  />
                </UCarousel>
                <div v-if="previewPages.length > 1" class="flex shrink-0 items-center gap-3">
                  <UButton
                    icon="i-lucide-arrow-left"
                    color="neutral"
                    variant="outline"
                    :aria-label="t('pages.share.printPreviewPrev')"
                    :disabled="previewIndex === 0"
                    @click="previewCarousel?.emblaApi?.scrollPrev()"
                  />
                  <p class="text-muted text-sm">
                    {{ t('pages.share.printPages', { count: previewPages.length }) }}
                  </p>
                  <UButton
                    icon="i-lucide-arrow-right"
                    color="neutral"
                    variant="outline"
                    :aria-label="t('pages.share.printPreviewNext')"
                    :disabled="previewIndex === previewPages.length - 1"
                    @click="previewCarousel?.emblaApi?.scrollNext()"
                  />
                </div>
              </template>
            </div>

            <div
              v-if="cloudEnabled"
              class="flex min-h-0 min-w-0 flex-1 flex-col items-center justify-center gap-2"
            >
              <div
                v-if="cloudJob.phase.value === 'pending'"
                class="flex items-center gap-2"
                role="status"
              >
                <UIcon
                  name="i-lucide-loader-circle"
                  class="text-primary size-5 shrink-0 animate-spin"
                />
                <p class="text-muted text-sm">{{ t('pages.share.cloudPreparing') }}</p>
              </div>
              <template v-else-if="cloudJob.phase.value === 'done' && qrCode">
                <img
                  :src="qrCode"
                  :alt="t('pages.share.cloudQrLabel')"
                  class="aspect-square min-h-0 max-w-full flex-1 rounded-lg object-contain"
                />
                <p v-if="!cloudPromptShown" class="text-muted shrink-0 text-sm">
                  {{ t('pages.share.cloudQrLabel') }}
                </p>
              </template>
              <div v-else-if="cloudJob.phase.value === 'failed'" class="flex items-center gap-2">
                <UIcon name="i-lucide-circle-alert" class="text-error size-5 shrink-0" />
                <p class="text-muted text-sm">
                  {{
                    cloudJob.reason.value === 'unreachable'
                      ? t('pages.share.cloudUnreachable')
                      : t('pages.share.cloudFailed')
                  }}
                </p>
              </div>
            </div>
          </div>

          <div v-if="keyboardOpen" class="absolute inset-0 z-10 flex">
            <div
              class="bg-elevated ring-default flex w-full flex-col items-center gap-1 rounded-lg p-2 ring-1"
            >
              <div class="flex w-full shrink-0 justify-center">
                <UButton
                  icon="i-lucide-chevron-down"
                  size="xs"
                  color="neutral"
                  variant="ghost"
                  :aria-label="t('keyboard.hide')"
                  @click="closeKeyboard"
                />
              </div>
              <VirtualKeyboard v-model="emailState.email" fill class="min-h-0 flex-1" />
            </div>
          </div>
        </div>

        <UButton
          v-if="!keyboardOpen"
          :label="t('pages.share.finish')"
          icon="i-lucide-camera"
          color="neutral"
          variant="outline"
          size="lg"
          block
          class="w-full max-w-2xl shrink-0"
          @click="confirmFinish"
        />
      </div>
    </template>
  </div>
</template>
