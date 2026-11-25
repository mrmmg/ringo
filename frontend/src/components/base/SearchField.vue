<script setup lang="ts">
import { IconSearch } from "@/icons";

defineProps<{ placeholder: string }>();
const model = defineModel<string>({ required: true });
</script>

<template>
  <label class="flex h-11 items-center gap-2.5 rounded-md border border-border-strong bg-surface px-3.5 text-text-3">
    <IconSearch class="h-[18px] w-[18px]" aria-hidden="true" />
    <input v-model="model" :aria-label="placeholder" :placeholder="placeholder" class="min-w-0 flex-1 border-0 bg-transparent text-[14px] text-text outline-0 placeholder:text-text-3" />
  </label>
</template>
