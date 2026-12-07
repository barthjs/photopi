<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

import type { MailSettings } from '@/api/types/config';
import ConfigFieldHint from '@/components/config/ConfigFieldHint.vue';
import SecretField from '@/components/form/SecretField.vue';
import { CONFIG_LIMITS, useConfigForm } from '@/composables/config/useConfigForm';
import { countLabel } from '@/lib/form/validation';

// The delivery of the emails, which only sends them with SMTP and writes them to the log otherwise
const { t } = useI18n();
const { state, fieldProps, savedSecrets, clearedSecrets } = useConfigForm();

const driverItems = computed((): { label: string; value: MailSettings['driver'] }[] => [
  {
    label: t('pages.config.mail.driverLog'),
    value: 'log',
  },
  {
    label: 'SMTP',
    value: 'smtp',
  },
]);
</script>

<template>
  <UCard variant="subtle">
    <!-- The delivery takes a row of its own, and the settings of SMTP follow below it before the sender -->
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
      <div class="grid grid-cols-1 gap-4 sm:col-span-2 sm:grid-cols-2">
        <UFormField :label="t('fields.mail.driver')" name="mail.driver">
          <template #hint>
            <ConfigFieldHint
              path="mail.driver"
              :help="t('pages.config.mail.driverHint')"
              :options="driverItems"
            />
          </template>
          <USelect
            v-model="state.mail.driver"
            v-bind="fieldProps('mail.driver')"
            :items="driverItems"
            class="w-full"
          />
        </UFormField>
      </div>
      <template v-if="state.mail.driver === 'smtp'">
        <UFormField :label="t('fields.mail.host')" name="mail.host" required>
          <template #hint>
            <ConfigFieldHint
              path="mail.host"
              :count="countLabel(state.mail.host, CONFIG_LIMITS.mailHost)"
            />
          </template>
          <UInput
            v-model="state.mail.host"
            v-bind="fieldProps('mail.host')"
            :maxlength="CONFIG_LIMITS.mailHost"
            class="w-full"
          />
        </UFormField>
        <UFormField :label="t('fields.mail.port')" name="mail.port">
          <template #hint>
            <ConfigFieldHint path="mail.port" />
          </template>
          <UInputNumber
            v-model="state.mail.port"
            v-bind="fieldProps('mail.port')"
            :min="1"
            :max="65535"
            class="w-full"
          />
        </UFormField>
        <UFormField :label="t('fields.mail.username')" name="mail.username">
          <template #hint>
            <ConfigFieldHint
              path="mail.username"
              :count="countLabel(state.mail.username, CONFIG_LIMITS.mailUsername)"
            />
          </template>
          <UInput
            v-model="state.mail.username"
            v-bind="fieldProps('mail.username')"
            :maxlength="CONFIG_LIMITS.mailUsername"
            class="w-full"
          />
        </UFormField>
        <UFormField :label="t('fields.mail.password')" name="mail.password">
          <template #hint>
            <ConfigFieldHint path="mail.password" />
          </template>
          <SecretField
            v-model="state.mail.password"
            v-model:cleared="clearedSecrets['mail.password']"
            :saved="!!savedSecrets['mail.password']"
            v-bind="fieldProps('mail.password')"
          />
        </UFormField>
      </template>
      <UFormField :label="t('fields.mail.fromAddress')" name="mail.fromAddress">
        <template #hint>
          <ConfigFieldHint
            path="mail.fromAddress"
            :count="countLabel(state.mail.fromAddress, CONFIG_LIMITS.mailFromAddress)"
          />
        </template>
        <UInput
          v-model="state.mail.fromAddress"
          v-bind="fieldProps('mail.fromAddress')"
          :maxlength="CONFIG_LIMITS.mailFromAddress"
          type="email"
          class="w-full"
        />
      </UFormField>
      <UFormField :label="t('fields.mail.fromName')" name="mail.fromName">
        <template #hint>
          <ConfigFieldHint
            path="mail.fromName"
            :count="countLabel(state.mail.fromName, CONFIG_LIMITS.mailFromName)"
          />
        </template>
        <UInput
          v-model="state.mail.fromName"
          v-bind="fieldProps('mail.fromName')"
          :maxlength="CONFIG_LIMITS.mailFromName"
          class="w-full"
        />
      </UFormField>
      <UFormField :label="t('fields.mail.replyTo')" name="mail.replyTo">
        <template #hint>
          <ConfigFieldHint
            path="mail.replyTo"
            :count="countLabel(state.mail.replyTo, CONFIG_LIMITS.mailReplyTo)"
          />
        </template>
        <UInput
          v-model="state.mail.replyTo"
          v-bind="fieldProps('mail.replyTo')"
          :maxlength="CONFIG_LIMITS.mailReplyTo"
          type="email"
          class="w-full"
        />
      </UFormField>
      <UFormField :label="t('fields.mail.messageIdDomain')" name="mail.messageIdDomain">
        <template #hint>
          <ConfigFieldHint
            path="mail.messageIdDomain"
            :count="countLabel(state.mail.messageIdDomain, CONFIG_LIMITS.mailMessageIdDomain)"
            :help="t('pages.config.mail.messageIdDomainHint')"
          />
        </template>
        <UInput
          v-model="state.mail.messageIdDomain"
          v-bind="fieldProps('mail.messageIdDomain')"
          :maxlength="CONFIG_LIMITS.mailMessageIdDomain"
          class="w-full"
        />
      </UFormField>
    </div>
  </UCard>
</template>
