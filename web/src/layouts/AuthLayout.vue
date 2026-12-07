<script setup lang="ts">
// The switch floats above the corner, so the form with the logo stands in the middle of the window.
// The same space above and below keeps a tall form clear of it.
</script>

<template>
  <div class="bg-chrome relative flex min-h-svh flex-col">
    <header class="absolute top-0 right-0 flex items-center gap-1 p-4">
      <UColorModeButton />
    </header>

    <UMain class="flex min-h-0 flex-1 flex-col items-center justify-center px-4 py-16">
      <RouterView />
    </UMain>
  </div>
</template>
