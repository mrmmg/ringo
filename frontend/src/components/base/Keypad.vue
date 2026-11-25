<script setup lang="ts">
import KeypadKey from "./KeypadKey.vue";

defineProps<{ large?: boolean; compact?: boolean }>();
const emit = defineEmits<{ press: [key: string] }>();
const keys = ["1", "2", "3", "4", "5", "6", "7", "8", "9", "*", "0", "#"];
</script>

<template>
  <div dir="ltr" class="grid grid-cols-3 gap-2">
    <KeypadKey v-for="k in keys" :key="k" :k="k" :large="large" :compact="compact" @click="emit('press', k)" />
  </div>
</template>
