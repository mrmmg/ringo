<script setup lang="ts">
defineProps<{ label: string; small?: boolean }>();
const model = defineModel<boolean>({ required: true });
</script>

<template>
  <button
    type="button"
    role="switch"
    :aria-label="label"
    :aria-checked="model"
    class="flex shrink-0 items-center rounded-full p-[3px] transition-colors"
    :class="[model ? 'bg-accent' : 'bg-switch-off', small ? 'h-6 w-10' : 'h-[26px] w-11']"
    @click="model = !model"
  >
    <span
      class="rounded-full bg-white transition-transform"
      :class="[small ? 'h-[18px] w-[18px]' : 'h-5 w-5', model ? (small ? 'ltr:translate-x-4 rtl:-translate-x-4' : 'ltr:translate-x-[18px] rtl:-translate-x-[18px]') : '']"
    />
  </button>
</template>
