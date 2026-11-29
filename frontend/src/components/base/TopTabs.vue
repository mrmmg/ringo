<script setup lang="ts">
defineProps<{ tabs: { to: string; label: string; live?: boolean; badge?: string; badgeLabel?: string }[] }>();
</script>

<template>
  <nav class="flex min-w-0 flex-1 gap-0.5 overflow-x-auto">
    <RouterLink
      v-for="t in tabs"
      :key="t.to"
      :to="t.to"
      class="flex h-9 flex-none items-center rounded-sm px-2.5 text-small font-semibold text-text-2 no-underline"
      active-class="!bg-accent-tint !text-accent-text"
    >
      <span v-if="t.live" class="ring-pulse me-2 h-2 w-2 rounded-full bg-accept" aria-hidden="true" />{{ t.label }}<span v-if="t.badge" role="status" :aria-label="`${t.badgeLabel}: ${t.badge}`" class="ms-2 min-w-[20px] rounded-full bg-danger-solid px-1.5 text-center text-caption font-bold text-white">{{ t.badge }}</span>
    </RouterLink>
  </nav>
</template>
