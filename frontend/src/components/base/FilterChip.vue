<script setup lang="ts">
defineProps<{ active?: boolean; count?: string | number }>();
</script>

<template>
  <button
    type="button"
    :aria-pressed="active"
    class="flex h-9 items-center gap-1.5 rounded-full border px-3.5 text-small font-semibold"
    :class="active ? 'border-text bg-text text-surface' : 'border-border-strong bg-surface text-text-2'"
  >
    <slot />
    <span v-if="count !== undefined" class="font-medium opacity-80">{{ count }}</span>
  </button>
</template>
