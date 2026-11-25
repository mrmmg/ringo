<script setup lang="ts">
withDefaults(defineProps<{ label: string; ltr?: boolean; type?: string; error?: string; placeholder?: string; autocomplete?: string }>(), { type: "text" });
const model = defineModel<string | number>({ required: true });
</script>

<template>
  <label class="flex flex-col gap-1.5 text-caption font-semibold text-text-2">
    {{ label }}
    <input
      v-model="model"
      :type="type"
      :dir="ltr ? 'ltr' : undefined"
      :placeholder="placeholder"
      :autocomplete="autocomplete"
      :aria-invalid="!!error"
      class="h-11 rounded-md border bg-surface-subtle px-3.5 text-body font-normal text-text"
      :class="[error ? 'border-danger' : 'border-border-strong', ltr ? 'text-start' : '']"
    />
    <span v-if="error" class="text-caption font-medium text-danger-text">{{ error }}</span>
  </label>
</template>
