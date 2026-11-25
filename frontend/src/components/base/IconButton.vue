<script setup lang="ts">
import type { Component } from "vue";

withDefaults(defineProps<{ icon: Component; label: string; variant?: "call" | "outline" | "ghost"; pressed?: boolean }>(), { variant: "call" });
</script>

<template>
  <button
    type="button"
    :aria-label="label"
    :title="label"
    :aria-pressed="pressed"
    class="inline-flex shrink-0 items-center justify-center transition-colors"
    :class="{
      'h-[38px] w-[38px] rounded-full bg-accent text-on-accent hover:brightness-110': variant === 'call',
      'h-11 w-11 rounded-md border border-border-strong bg-surface text-text-2 hover:bg-surface-muted': variant === 'outline',
      'h-9 w-9 rounded-sm text-text-3 hover:bg-surface-muted': variant === 'ghost',
      '!bg-accent !text-on-accent': pressed,
    }"
  >
    <component :is="icon" :class="variant === 'call' ? 'h-[18px] w-[18px]' : 'h-5 w-5'" aria-hidden="true" />
  </button>
</template>
