<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

import ConfigFieldHint from '@/components/config/ConfigFieldHint.vue';
import ListField from '@/components/form/ListField.vue';
import { CONFIG_LIMITS, useConfigForm } from '@/composables/config/useConfigForm';
import { joinList, splitList } from '@/lib/form/list';
import { countLabel } from '@/lib/form/validation';

// How the server is reached on the network
const { t } = useI18n();
const { state, fieldProps, showsSslFiles } = useConfigForm();

// The configuration keeps the proxies as a comma-separated list
const trustedProxies = computed({
  get: () => splitList(state.server.trustedProxies),
  set: (values: string[]) => {
    state.server.trustedProxies = joinList(values);
  },
});
</script>

<template>
  <UCard variant="subtle">
    <!-- A switch takes a row of its own, and the fields it turns on follow below it -->
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
      <UFormField :label="t('fields.server.host')" name="server.host">
        <template #hint>
          <ConfigFieldHint path="server.host" />
        </template>
        <UInput
          v-model="state.server.host"
          v-bind="fieldProps('server.host')"
          :placeholder="t('pages.config.server.hostPlaceholder')"
          class="w-full"
        />
      </UFormField>
      <UFormField :label="t('fields.server.port')" name="server.port">
        <template #hint>
          <ConfigFieldHint path="server.port" />
        </template>
        <UInputNumber
          v-model="state.server.port"
          v-bind="fieldProps('server.port')"
          :min="1"
          :max="65535"
          class="w-full"
        />
      </UFormField>
      <UFormField
        class="sm:col-span-2"
        :label="t('fields.server.trustedProxies')"
        name="server.trustedProxies"
      >
        <template #hint>
          <ConfigFieldHint
            path="server.trustedProxies"
            :help="t('pages.config.server.trustedProxiesHint')"
          />
        </template>
        <ListField v-model="trustedProxies" v-bind="fieldProps('server.trustedProxies')" />
      </UFormField>
      <UFormField
        class="sm:col-span-2"
        :label="t('fields.server.sslEnabled')"
        name="server.sslEnabled"
      >
        <template #label="{ label }">
          <span class="inline-flex items-center gap-1.5">
            {{ label }}
            <ConfigFieldHint
              path="server.sslEnabled"
              :help="t('pages.config.server.sslEnabledHint')"
            />
          </span>
        </template>
        <USwitch v-model="state.server.sslEnabled" v-bind="fieldProps('server.sslEnabled')" />
      </UFormField>
      <UFormField
        v-if="showsSslFiles"
        :label="t('fields.server.sslCertFile')"
        name="server.sslCertFile"
        :required="!!state.server.sslKeyFile"
      >
        <template #hint>
          <ConfigFieldHint
            path="server.sslCertFile"
            :count="countLabel(state.server.sslCertFile, CONFIG_LIMITS.serverSslCertFile)"
          />
        </template>
        <UInput
          v-model="state.server.sslCertFile"
          v-bind="fieldProps('server.sslCertFile')"
          :placeholder="t('pages.config.server.sslCertFilePlaceholder')"
          :maxlength="CONFIG_LIMITS.serverSslCertFile"
          class="w-full"
        />
      </UFormField>
      <UFormField
        v-if="showsSslFiles"
        :label="t('fields.server.sslKeyFile')"
        name="server.sslKeyFile"
        :required="!!state.server.sslCertFile"
      >
        <template #hint>
          <ConfigFieldHint
            path="server.sslKeyFile"
            :count="countLabel(state.server.sslKeyFile, CONFIG_LIMITS.serverSslKeyFile)"
          />
        </template>
        <UInput
          v-model="state.server.sslKeyFile"
          v-bind="fieldProps('server.sslKeyFile')"
          :maxlength="CONFIG_LIMITS.serverSslKeyFile"
          class="w-full"
        />
      </UFormField>
      <UFormField
        class="sm:col-span-2"
        :label="t('fields.server.corsAllowedOrigins')"
        name="server.corsAllowedOrigins"
      >
        <template #hint>
          <ConfigFieldHint
            path="server.corsAllowedOrigins"
            :help="t('pages.config.server.corsAllowedOriginsHint')"
          />
        </template>
        <ListField
          v-model="state.server.corsAllowedOrigins"
          v-bind="fieldProps('server.corsAllowedOrigins')"
          :placeholder="t('pages.config.server.corsAllowedOriginsPlaceholder')"
          :max-length="CONFIG_LIMITS.serverCorsAllowedOrigin"
        />
      </UFormField>
      <UFormField
        class="sm:col-span-2"
        :label="t('fields.server.corsAllowCredentials')"
        name="server.corsAllowCredentials"
      >
        <template #label="{ label }">
          <span class="inline-flex items-center gap-1.5">
            {{ label }}
            <ConfigFieldHint
              path="server.corsAllowCredentials"
              :help="t('pages.config.server.corsAllowCredentialsHint')"
            />
          </span>
        </template>
        <USwitch
          v-model="state.server.corsAllowCredentials"
          v-bind="fieldProps('server.corsAllowCredentials')"
        />
      </UFormField>
    </div>
  </UCard>
</template>
