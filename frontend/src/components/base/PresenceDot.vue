<script setup lang="ts">
// Built for T-201; hidden in v1 (no view renders it).
defineProps<{ state: "ready" | "busy" | "offline" }>();
</script>

<template>
  <span class="inline-block h-2 w-2 rounded-full" :class="{ 'bg-ok': state === 'ready', 'bg-busy': state === 'busy', 'bg-offline': state === 'offline' }" />
</template>
