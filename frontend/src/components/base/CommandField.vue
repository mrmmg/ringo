<script setup lang="ts">
import { ref } from "vue";
import { IconSearch } from "@/icons";

defineProps<{ placeholder: string; label: string }>();
const model = defineModel<string>({ required: true });
const emit = defineEmits<{ submit: [] }>();
const input = ref<HTMLInputElement>();
defineExpose({ focus: () => input.value?.focus() });
</script>

<template>
  <!-- The ring belongs to the pill, not to the bare input inside it. -->
  <div
    class="flex h-16 items-center gap-3 rounded-[18px] border border-border-strong bg-surface px-5 shadow-sm has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-offset-2 has-[:focus-visible]:outline-accent"
  >
    <IconSearch class="h-[22px] w-[22px] text-text-3" aria-hidden="true" />
    <input
      ref="input"
      v-model="model"
      :dir="model ? 'auto' : undefined"
      :aria-label="label"
      :placeholder="placeholder"
      class="min-w-0 flex-1 border-0 bg-transparent text-input text-text outline-0 placeholder:text-text-3 focus-visible:outline-0"
      :class="model ? '[unicode-bidi:plaintext]' : ''"
      @keydown.enter="emit('submit')"
    />
    <span dir="ltr" class="rounded-[7px] bg-surface-muted px-[9px] py-1 text-[12px] font-semibold text-text-3">Ctrl K</span>
  </div>
</template>
