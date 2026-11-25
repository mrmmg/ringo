<script setup lang="ts">
import TextField from "./TextField.vue";

defineProps<{ label: string; error?: string }>();
const model = defineModel<string>({ required: true });
</script>

<template>
  <TextField v-model="model" :label="label" type="password" ltr :error="error" autocomplete="new-password" />
</template>
