<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";

const { t } = useI18n();
const sections = computed(() =>
  (["accounts", "audio", "ringtones", "behavior", "forwarding", "network", "contactsSync", "appearance", "advanced"] as const).map((k) => ({
    to: `/settings/${k}`,
    label: t(`settings.sections.${k}`),
  })),
);
</script>

<template>
  <div class="flex min-h-0 flex-1 gap-6 px-12 py-6">
    <nav class="flex w-[220px] flex-none flex-col gap-1" :aria-label="t('nav.settings')">
      <RouterLink
        v-for="s in sections"
        :key="s.to"
        :to="s.to"
        class="flex h-[46px] items-center rounded-md px-4 text-body font-semibold text-text-2 no-underline"
        active-class="!bg-accent-tint !text-accent-text"
      >
        {{ s.label }}
      </RouterLink>
    </nav>
    <section class="flex min-w-0 flex-1 flex-col gap-4 overflow-auto pb-2">
      <RouterView />
    </section>
  </div>
</template>
