<script setup lang="ts">
defineProps<{ k: string; large?: boolean; compact?: boolean }>();
</script>

<template>
  <button
    type="button"
    class="rounded-[14px] bg-app font-medium text-text hover:bg-surface-muted active:brightness-95"
    :class="large ? 'h-[60px] text-[24px]' : compact ? 'h-11 text-[19px]' : 'h-[52px] text-[21px]'"
  >{{ k }}</button>
</template>
