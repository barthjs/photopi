import { computed, inject, provide, reactive, ref, type InjectionKey } from 'vue';

import type { ConfigResponse, ConfigSaveRequest, ConfigSettings } from '@/api/types/config';
import { useConfigMeta } from '@/composables/config/useConfigMeta';
import { useDirtyForm } from '@/composables/form/useDirtyForm';
import { useFormValidation } from '@/composables/form/useFormValidation';
import type { Paths } from '@/lib/form/path';
import type { FormRules } from '@/lib/form/validation';

/** The maximum lengths the server accepts for the text fields of the configuration. */
export const CONFIG_LIMITS = {
  appName: 100,
  cameraOverlayPath: 1024,
  captureFilePrefix: 100,
  captureEventName: 100,
  captureWelcomeMessage: 70,
  logPath: 1024,
  mailHost: 255,
  mailUsername: 255,
  mailFromAddress: 255,
  mailFromName: 255,
  mailReplyTo: 255,
  mailMessageIdDomain: 255,
  printLayoutId: 100,
  serverCorsAllowedOrigin: 255,
  serverSslCertFile: 1024,
  serverSslKeyFile: 1024,
  serverTrustedProxies: 1024,
  shareEmailSubject: 255,
  shareNextcloudFolder: 1024,
  storagePath: 1024,
  systemCommand: 1024,
} as const;

/** The state shown until the configuration is loaded. */
function emptyConfig(): ConfigSettings {
  return {
    app: {
      name: '',
      env: 'production',
      language: 'en',
      secret: '',
    },
    log: {
      level: 'warn',
      channel: 'stdout',
      path: '',
      format: 'json',
      maxSizeMb: 100,
      maxAgeDays: 30,
      compress: true,
    },
    camera: {
      driver: 'webcam',
      captureWidth: 0,
      captureHeight: 0,
      previewWidth: 0,
      previewHeight: 0,
      previewFps: 0,
      overlayPath: '',
      exposureTime: 'auto',
      exposureMode: 'normal',
      analogueGain: 0,
      exposureCompensation: 0,
      whiteBalance: 'auto',
      horizontalFlip: false,
      verticalFlip: false,
      rotation: 0,
      jpegQuality: 0,
      autofocusMode: 'default',
      denoise: 'auto',
    },
    capture: {
      imagesPerRun: 4,
      filePrefix: '',
      eventName: '',
      welcomeMessage: '',
      adminEmail: '',
      saveOriginals: false,
    },
    print: {
      driver: 'cups',
      enabled: false,
      printerName: '',
      layout: '',
      paperSize: '',
      mediaCapacity: 0,
    },
    mail: {
      driver: 'log',
      host: '',
      port: 587,
      username: '',
      password: '',
      fromAddress: '',
      fromName: '',
      replyTo: '',
      messageIdDomain: '',
    },
    server: {
      host: '',
      port: 8080,
      trustedProxies: '',
      corsAllowedOrigins: [],
      corsAllowCredentials: false,
      sslEnabled: false,
      sslCertFile: '',
      sslKeyFile: '',
    },
    share: {
      email: {
        enabled: true,
        subject: '',
      },
      cloud: {
        driver: '',
        nextcloud: {
          url: '',
          username: '',
          password: '',
          folder: '',
        },
        self: {
          baseUrl: '',
        },
      },
    },
    storage: {
      driver: 'local',
      path: '',
      s3: {
        endpoint: '',
        region: '',
        bucket: '',
        accessKey: '',
        secretKey: '',
        usePathStyle: true,
      },
    },
    system: {
      serverRestartCommand: '',
      serverStopCommand: '',
      kioskRestartCommand: '',
      kioskStopCommand: '',
      allRestartCommand: '',
      allStopCommand: '',
    },
    theme: {
      primary: '',
      secondary: '',
      success: '',
      info: '',
      warning: '',
      error: '',
      neutral: '',
    },
  };
}

/**
 * Holds the edited configuration, its changes, the secrets to keep or clear,
 * and the defaults and sources of its settings.
 */
function createConfigForm() {
  const state = reactive<ConfigSettings>(emptyConfig());
  const dirtyForm = useDirtyForm(state);

  // The server never sends secrets. savedSecrets reports which are set,
  // and a secret marked in clearedSecrets is removed on save, while an empty one keeps its saved value.
  const savedSecrets = ref<Record<string, boolean>>({});
  const clearedSecrets = reactive<Record<string, boolean>>({});

  const clearSecrets = computed(() =>
    Object.entries(clearedSecrets)
      .filter(([, cleared]) => cleared)
      .map(([path]) => path),
  );

  const isDirty = computed(() => dirtyForm.isDirty.value || clearSecrets.value.length > 0);

  /** Reports whether a setting under one of the paths changed, cleared secrets included. */
  function isSectionDirty(paths: Paths<ConfigSettings>[]): boolean {
    return paths.some(
      (path) =>
        dirtyForm.isFieldDirty(path) ||
        clearSecrets.value.some((secret) => secret.startsWith(`${path}.`)),
    );
  }

  const meta = useConfigMeta(state, {
    savedSecrets,
    clearedSecrets,
    isFieldDirty: dirtyForm.isFieldDirty,
  });

  /** Reports whether saving keeps a stored secret the field leaves empty. */
  function keepsSecret(path: string): boolean {
    return !!savedSecrets.value[path] && !clearedSecrets[path];
  }

  /** Reports whether a secret is available for a save or a connection test. */
  function hasSecret(path: string, value: string): boolean {
    return !!value.trim() || keepsSecret(path);
  }

  /** Unmarks every secret that was marked to be cleared. */
  function forgetClearedSecrets(): void {
    for (const path of Object.keys(clearedSecrets)) {
      clearedSecrets[path] = false;
    }
  }

  /** Shows a configuration from the server and starts tracking changes from it. */
  function applyResponse(response: ConfigResponse): void {
    const { secrets, defaults, sources, file, ...settings } = response;
    Object.assign(state, structuredClone(settings));
    savedSecrets.value = secrets;
    meta.applyMeta({
      defaults,
      sources,
      file,
    });
    forgetClearedSecrets();
    dirtyForm.capture();
  }

  /** Restores the configuration as it was loaded or saved. */
  function resetChanges(): void {
    dirtyForm.reset();
    forgetClearedSecrets();
  }

  // The certificate and key paths stay visible while either has a value even with HTTPS off,
  // because their rules apply regardless of the switch and their errors must stay visible.
  const showsSslFiles = computed(
    () => state.server.sslEnabled || !!state.server.sslCertFile || !!state.server.sslKeyFile,
  );

  /** Builds the request that saves the edited configuration. */
  function saveRequest(): ConfigSaveRequest {
    return {
      ...state,
      clearSecrets: clearSecrets.value,
    };
  }

  // The rules repeat the required fields and maximum lengths the server checks, with its tags
  const { validate } = useFormValidation<ConfigSettings>((settings): FormRules<ConfigSettings> => {
    const rpicamRequired = settings.camera.driver === 'rpicam' ? 'required_if' : undefined;
    const printRequired = settings.print.enabled ? 'required_if' : undefined;
    const nextcloudRequired =
      settings.share.cloud.driver === 'nextcloud' ? 'required_if' : undefined;
    const s3Required = settings.storage.driver === 's3' ? 'required_if' : undefined;
    return {
      'app.name': {
        max: CONFIG_LIMITS.appName,
      },
      'log.path': {
        max: CONFIG_LIMITS.logPath,
      },
      'camera.captureWidth': {
        required: rpicamRequired,
      },
      'camera.captureHeight': {
        required: rpicamRequired,
      },
      'camera.previewWidth': {
        required: rpicamRequired,
      },
      'camera.previewHeight': {
        required: rpicamRequired,
      },
      'camera.previewFps': {
        required: rpicamRequired,
      },
      'camera.jpegQuality': {
        required: rpicamRequired,
      },
      'camera.overlayPath': {
        max: CONFIG_LIMITS.cameraOverlayPath,
      },
      'capture.filePrefix': {
        required: 'required',
        max: CONFIG_LIMITS.captureFilePrefix,
      },
      'capture.eventName': {
        required: 'required',
        max: CONFIG_LIMITS.captureEventName,
      },
      'capture.welcomeMessage': {
        max: CONFIG_LIMITS.captureWelcomeMessage,
      },
      'print.printerName': {
        required: printRequired,
      },
      'print.layout': {
        required: printRequired,
        max: CONFIG_LIMITS.printLayoutId,
      },
      'mail.host': {
        required: settings.mail.driver === 'smtp' ? 'required_if' : undefined,
        max: CONFIG_LIMITS.mailHost,
      },
      'mail.username': {
        max: CONFIG_LIMITS.mailUsername,
      },
      'mail.fromAddress': {
        max: CONFIG_LIMITS.mailFromAddress,
      },
      'mail.fromName': {
        max: CONFIG_LIMITS.mailFromName,
      },
      'mail.replyTo': {
        max: CONFIG_LIMITS.mailReplyTo,
      },
      'mail.messageIdDomain': {
        max: CONFIG_LIMITS.mailMessageIdDomain,
      },
      'server.corsAllowedOrigins': {
        entryMax: CONFIG_LIMITS.serverCorsAllowedOrigin,
      },
      'server.trustedProxies': {
        max: CONFIG_LIMITS.serverTrustedProxies,
      },
      'server.sslCertFile': {
        required: settings.server.sslKeyFile ? 'required_with' : undefined,
        max: CONFIG_LIMITS.serverSslCertFile,
      },
      'server.sslKeyFile': {
        required: settings.server.sslCertFile ? 'required_with' : undefined,
        max: CONFIG_LIMITS.serverSslKeyFile,
      },
      'share.email.subject': {
        max: CONFIG_LIMITS.shareEmailSubject,
      },
      'share.cloud.nextcloud.url': {
        required: nextcloudRequired,
      },
      'share.cloud.nextcloud.username': {
        required: nextcloudRequired,
      },
      'share.cloud.nextcloud.password': {
        required: keepsSecret('share.cloud.nextcloud.password') ? undefined : nextcloudRequired,
      },
      'share.cloud.nextcloud.folder': {
        max: CONFIG_LIMITS.shareNextcloudFolder,
      },
      'share.cloud.self.baseUrl': {
        required: settings.share.cloud.driver === 'self' ? 'required_if' : undefined,
      },
      'storage.path': {
        max: CONFIG_LIMITS.storagePath,
      },
      'storage.s3.endpoint': {
        required: s3Required,
      },
      'storage.s3.bucket': {
        required: s3Required,
      },
      'storage.s3.accessKey': {
        required: s3Required,
      },
      'storage.s3.secretKey': {
        required: keepsSecret('storage.s3.secretKey') ? undefined : s3Required,
      },
      'system.serverRestartCommand': {
        max: CONFIG_LIMITS.systemCommand,
      },
      'system.serverStopCommand': {
        max: CONFIG_LIMITS.systemCommand,
      },
      'system.kioskRestartCommand': {
        max: CONFIG_LIMITS.systemCommand,
      },
      'system.kioskStopCommand': {
        max: CONFIG_LIMITS.systemCommand,
      },
      'system.allRestartCommand': {
        max: CONFIG_LIMITS.systemCommand,
      },
      'system.allStopCommand': {
        max: CONFIG_LIMITS.systemCommand,
      },
    };
  });

  return {
    state,
    fieldProps: dirtyForm.fieldProps,
    savedSecrets,
    clearedSecrets,
    isDirty,
    isSectionDirty,
    keepsSecret,
    hasSecret,
    file: meta.file,
    sourceOf: meta.sourceOf,
    isOverridden: meta.isOverridden,
    defaultOf: meta.defaultOf,
    isSecret: meta.isSecret,
    isDefault: meta.isDefault,
    resetField: meta.resetField,
    isSectionDefault: meta.isSectionDefault,
    resetSections: meta.resetSections,
    overriddenChanges: meta.overriddenChanges,
    applyResponse,
    resetChanges,
    saveRequest,
    validate,
    showsSslFiles,
  };
}

export type ConfigForm = ReturnType<typeof createConfigForm>;

const configFormKey: InjectionKey<ConfigForm> = Symbol('configForm');

/** Creates the configuration form for a page and makes it available to its sections. */
export function provideConfigForm(): ConfigForm {
  const form = createConfigForm();
  provide(configFormKey, form);
  return form;
}

/** Returns the configuration form provided by the configuration page. */
export function useConfigForm(): ConfigForm {
  const form = inject(configFormKey);
  if (!form) {
    throw new Error('useConfigForm must be used below provideConfigForm');
  }
  return form;
}
