<script setup lang="ts">
import { IconChevron } from "@/icons";

defineProps<{ label: string; options: { value: string; label: string }[] }>();
const model = defineModel<string>({ required: true });
</script>

<template>
  <label class="flex flex-col gap-1.5 text-caption font-semibold text-text-2">
    {{ label }}
    <span class="relative block">
      <select v-model="model" class="h-11 w-full appearance-none rounded-md border border-border-strong bg-surface-subtle px-3.5 pe-9 text-body font-normal text-text">
        <option v-for="o in options" :key="o.value" :value="o.value">{{ o.label }}</option>
      </select>
      <IconChevron class="pointer-events-none absolute end-3 top-1/2 h-4 w-4 -translate-y-1/2 text-text-3" aria-hidden="true" />
    </span>
  </label>
</template>
