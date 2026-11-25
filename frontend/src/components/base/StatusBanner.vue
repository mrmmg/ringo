<script setup lang="ts">
defineProps<{ kind: "ok" | "error"; title: string; body?: string }>();
</script>

<template>
  <div
    :role="kind === 'error' ? 'alert' : 'status'"
    class="flex items-center gap-3 rounded-lg border px-[18px] py-3.5"
    :class="kind === 'ok' ? 'border-ok-border bg-ok-bg text-ok-text' : 'border-danger-border bg-danger-bg text-danger-text'"
  >
    <span class="h-2.5 w-2.5 shrink-0 rounded-full" :class="kind === 'ok' ? 'bg-ok' : 'bg-danger-solid'" />
    <div class="min-w-0 flex-1">
      <div class="text-body font-bold">{{ title }}</div>
      <div v-if="body" class="mt-0.5 text-caption">{{ body }}</div>
    </div>
    <slot />
  </div>
</template>
