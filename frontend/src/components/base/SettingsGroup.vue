<script setup lang="ts">
defineProps<{ title?: string }>();
</script>

<template>
  <section class="rounded-lg border border-border bg-surface px-[18px] py-0.5">
    <h3 v-if="title" class="px-0 pb-0.5 pt-3 text-caption font-bold text-text-3">{{ title }}</h3>
    <slot />
  </section>
</template>
