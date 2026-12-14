<script setup lang="ts">
import { computed } from 'vue';

import { useMetaStore } from '@/stores/meta';

// The icon of the app with its configured name, large above the forms of the guest pages
withDefaults(
  defineProps<{
    size?: 'md' | 'lg';
  }>(),
  {
    size: 'md',
  },
);

const metaStore = useMetaStore();
const appName = computed(() => metaStore.meta?.name || 'PhotoPi');
</script>

<template>
  <span
    class="text-highlighted flex min-w-0 items-center font-semibold"
    :class="size === 'lg' ? 'gap-3 text-2xl font-bold tracking-tight' : 'gap-2'"
  >
    <img
      src="/icons/logo-light.svg"
      alt=""
      class="w-auto shrink-0 dark:hidden"
      :class="size === 'lg' ? 'h-12' : 'h-7'"
    />
    <img
      src="/icons/logo-dark.svg"
      alt=""
      class="hidden w-auto shrink-0 dark:block"
      :class="size === 'lg' ? 'h-12' : 'h-7'"
    />
    <span class="truncate">{{ appName }}</span>
  </span>
</template>
