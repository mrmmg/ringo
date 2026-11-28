<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { useSettings } from "@/stores/settings";
import BaseSwitch from "@/components/base/BaseSwitch.vue";
import Segmented from "@/components/base/Segmented.vue";
import SettingsGroup from "@/components/base/SettingsGroup.vue";
import SettingsRow from "@/components/base/SettingsRow.vue";
import ComboBox from "@/components/base/ComboBox.vue";
import StatusBanner from "@/components/base/StatusBanner.vue";
import { digits, zones } from "@/lib/format";

const { t } = useI18n();
const s = useSettings();
const codes = computed(() => [
  { value: "486", label: t("settings.behavior.busy") },
  { value: "603", label: t("settings.behavior.decline") },
]);
const code = computed({ get: () => String(s.dndCode), set: (v: string) => (s.dndCode = v === "603" ? 603 : 486) });
const autoOpts = computed(() =>
  [0, 3, 5, 10].map((n) => ({ value: String(n), label: n === 0 ? t("settings.forwarding.off") : `${digits(n, s.locale)} ${t("common.seconds")}` })),
);
const auto = computed({ get: () => String(s.autoAnswer), set: (v: string) => (s.autoAnswer = Number(v) || 0) });
// The OS zone is the default; naming it in the picker removes the guesswork.
const systemZone = Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC";
const zoneOptions = computed(() => [
  { value: "", label: t("settings.behavior.systemZone", { zone: systemZone }) },
  ...zones().map((z) => ({ value: z, label: z })),
]);
const toggles = [
  ["autostart", "autostart"],
  ["startMinimized", "startMinimized"],
  ["closeToTray", "closeToTray"],
  ["callWaiting", "callWaiting"],
  ["confirmHangup", "confirmHangup"],
  ["localDtmf", "localDtmf"],
  ["missedNotify", "missedNotify"],
  ["popup", "popup"],
] as const;
</script>

<template>
  <StatusBanner v-if="s.saveError" kind="error" :title="s.saveError" />
  <SettingsGroup :title="t('settings.sections.behavior')">
    <SettingsRow v-for="[k, label] in toggles" :key="k" :label="t(`settings.behavior.${label}`)">
      <BaseSwitch v-model="s[k]" :label="t(`settings.behavior.${label}`)" />
    </SettingsRow>
    <SettingsRow :label="t('settings.behavior.dnd')"><BaseSwitch v-model="s.dnd" :label="t('settings.behavior.dnd')" /></SettingsRow>
    <SettingsRow :label="t('settings.behavior.dndCode')"><Segmented v-model="code" :options="codes" :label="t('settings.behavior.dndCode')" /></SettingsRow>
    <SettingsRow :label="t('settings.behavior.autoAnswer')"><Segmented v-model="auto" :options="autoOpts" :label="t('settings.behavior.autoAnswer')" /></SettingsRow>
    <div class="py-3">
      <ComboBox
        v-model="s.timeZone"
        :label="t('settings.behavior.timeZone')"
        :options="zoneOptions"
        :placeholder="t('settings.behavior.pickZone')"
        :search-placeholder="t('settings.behavior.timeZoneSearch')"
        :empty="t('common.noMatch')"
      />
      <p class="mt-1.5 text-caption text-text-3">{{ t("settings.behavior.timeZoneHint") }}</p>
    </div>
  </SettingsGroup>
</template>
