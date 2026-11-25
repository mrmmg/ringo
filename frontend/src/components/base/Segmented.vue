<script setup lang="ts" generic="T extends string">
defineProps<{ options: { value: T; label: string }[]; label?: string; ltr?: boolean }>();
const model = defineModel<T>({ required: true });
</script>

<template>
  <div role="radiogroup" :aria-label="label" :dir="ltr ? 'ltr' : undefined" class="inline-flex rounded-md bg-surface-muted p-[3px]">
    <button
      v-for="o in options"
      :key="o.value"
      type="button"
      role="radio"
      :aria-checked="model === o.value"
      class="min-w-[72px] rounded-sm px-4 py-2 text-center text-small transition-colors"
      :class="model === o.value ? 'bg-surface font-bold text-text' : 'font-medium text-text-3'"
      @click="model = o.value"
    >
      {{ o.label }}
    </button>
  </div>
</template>
