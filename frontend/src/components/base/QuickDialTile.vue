<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { useSettings } from "@/stores/settings";
import { digits } from "@/lib/format";
import { IconPhone } from "@/icons";

defineProps<{ name: string; number: string; kind?: string; more?: number }>();
const { t } = useI18n();
const settings = useSettings();
</script>

<template>
  <button
    type="button"
    :aria-label="more ? t('home.chooseNumber', { name }) : t('call.callTo', { name })"
    class="flex flex-col items-start gap-1.5 rounded-lg border border-border bg-surface p-3.5 text-start hover:bg-accent-wash"
  >
    <span class="flex w-full items-center gap-2">
      <span class="min-w-0 flex-1 truncate text-body font-semibold text-text">{{ name }}</span>
      <IconPhone class="h-[18px] w-[18px] flex-none text-accent" aria-hidden="true" />
    </span>
    <span class="flex items-center gap-2 text-caption text-text-3">
      <span v-if="kind">{{ kind }}</span>
      <span dir="ltr">{{ digits(number, settings.locale) }}</span>
      <span v-if="more" class="rounded-full bg-accent-tint px-2 font-semibold text-accent-text">{{ t("home.more", { n: digits(more, settings.locale) }) }}</span>
    </span>
  </button>
</template>
