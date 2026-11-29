<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { IconChevron } from "@/icons";

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const sections = computed(() =>
  (["accounts", "audio", "ringtones", "behavior", "forwarding", "network", "contactsSync", "appearance", "advanced"] as const).map((k) => ({
    to: `/settings/${k}`,
    label: t(`settings.sections.${k}`),
  })),
);
// "/settings" shows the list of sections; a section opens full-width with a back button.
const current = computed(() => sections.value.find((s) => s.to === route.path));
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col gap-3 px-4 py-3">
    <nav v-if="!current" class="flex min-h-0 flex-1 flex-col gap-1 overflow-auto pb-2" :aria-label="t('nav.settings')">
      <RouterLink
        v-for="s in sections"
        :key="s.to"
        :to="s.to"
        class="flex h-[52px] flex-none items-center justify-between rounded-md border border-border bg-surface px-4 text-body font-semibold text-text no-underline"
      >
        {{ s.label }}
        <IconChevron class="h-5 w-5 text-text-3 -rotate-90 rtl:rotate-90" aria-hidden="true" />
      </RouterLink>
    </nav>
    <template v-else>
      <button type="button" class="flex flex-none items-center gap-2 self-start text-body font-semibold text-accent-text" @click="router.push('/settings')">
        <IconChevron class="h-5 w-5 rotate-90 rtl:-rotate-90" aria-hidden="true" />{{ t("common.back") }} · {{ current.label }}
      </button>
      <section class="flex min-w-0 flex-1 flex-col gap-4 overflow-auto pb-2">
        <RouterView />
      </section>
    </template>
  </div>
</template>
