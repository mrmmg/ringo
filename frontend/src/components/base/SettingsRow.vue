<script setup lang="ts">
defineProps<{ label: string; hint?: string }>();
</script>

<template>
  <div class="flex min-h-[46px] items-center justify-between gap-4 border-b border-divider py-2 text-[14px] last:border-b-0">
    <div class="min-w-0">
      <span>{{ label }}</span>
      <div v-if="hint" class="text-caption text-text-3">{{ hint }}</div>
    </div>
    <div class="flex shrink-0 items-center gap-2 text-text-3"><slot /></div>
  </div>
</template>
