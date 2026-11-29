<script setup lang="ts">
import type { Component } from "vue";

defineProps<{ icon: Component; label: string; on?: boolean; disabled?: boolean }>();
</script>

<template>
  <div class="flex w-[72px] flex-col items-center gap-2">
    <button
      type="button"
      :aria-label="label"
      :aria-pressed="on"
      :disabled="disabled"
      class="flex h-16 w-16 items-center justify-center rounded-full transition-colors disabled:opacity-50"
      :class="on ? 'bg-accent text-on-accent' : 'bg-surface-muted text-text'"
    >
      <component :is="icon" class="h-7 w-7" aria-hidden="true" />
    </button>
    <span class="text-caption font-medium text-text-2">{{ label }}</span>
  </div>
</template>
