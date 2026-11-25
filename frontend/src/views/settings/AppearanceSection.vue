<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { useSettings, type ThemeMode } from "@/stores/settings";
import type { Locale } from "@/lib/format";
import Segmented from "@/components/base/Segmented.vue";
import SettingsGroup from "@/components/base/SettingsGroup.vue";
import SettingsRow from "@/components/base/SettingsRow.vue";

const { t } = useI18n();
const s = useSettings();
const themes = computed(() => [
  { value: "light" as ThemeMode, label: t("settings.appearance.light") },
  { value: "dark" as ThemeMode, label: t("settings.appearance.dark") },
  { value: "system" as ThemeMode, label: t("settings.appearance.system") },
]);
const langs = computed(() => [
  { value: "fa" as Locale, label: t("settings.appearance.fa") },
  { value: "en" as Locale, label: t("settings.appearance.en") },
]);
const shortcuts = [
  ["focus", "Ctrl K"],
  ["dial", "Enter"],
  ["answer", "Ctrl Enter"],
  ["decline", "Esc"],
  ["mute", "Ctrl M"],
] as const;
</script>

<template>
  <SettingsGroup :title="t('settings.sections.appearance')">
    <SettingsRow :label="t('settings.appearance.language')"><Segmented v-model="s.locale" :options="langs" :label="t('settings.appearance.language')" /></SettingsRow>
    <SettingsRow :label="t('settings.appearance.theme')"><Segmented v-model="s.theme" :options="themes" :label="t('settings.appearance.theme')" /></SettingsRow>
  </SettingsGroup>
  <SettingsGroup :title="t('settings.advanced.shortcuts')">
    <SettingsRow v-for="[k, keys] in shortcuts" :key="k" :label="t(`settings.shortcuts.${k}`)">
      <span dir="ltr" class="rounded-[8px] bg-surface-muted px-2.5 py-1 text-caption font-semibold text-text-2">{{ keys }}</span>
    </SettingsRow>
  </SettingsGroup>
</template>
