<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { useSettings } from "@/stores/settings";
import Segmented from "@/components/base/Segmented.vue";
import SettingsGroup from "@/components/base/SettingsGroup.vue";
import SettingsRow from "@/components/base/SettingsRow.vue";
import StatusBanner from "@/components/base/StatusBanner.vue";
import TextField from "@/components/base/TextField.vue";

const { t } = useI18n();
const s = useSettings();
type Mode = "off" | "always" | "busy" | "no_answer";
const modes = computed(() => [
  { value: "off" as Mode, label: t("settings.forwarding.off") },
  { value: "always" as Mode, label: t("settings.forwarding.always") },
  { value: "busy" as Mode, label: t("settings.forwarding.busy") },
  { value: "no_answer" as Mode, label: t("settings.forwarding.noAnswer") },
]);
const target = computed({ get: () => s.forwarding.target, set: (v: string | number) => (s.forwarding.target = String(v).trim()) });
const seconds = computed({
  get: () => s.forwarding.seconds,
  set: (v: string | number) => (s.forwarding.seconds = Math.min(60, Math.max(5, Number(v) || 20))),
});
const needsTarget = computed(() => s.forwarding.mode !== "off" && !s.forwarding.target);
</script>

<template>
  <StatusBanner kind="ok" :title="t('settings.forwarding.note')" />
  <StatusBanner v-if="s.forwarding.mode !== 'off' && s.forwarding.target" kind="ok" :title="`${t('settings.forwarding.active')}: ${s.forwarding.target}`" />
  <SettingsGroup :title="t('settings.sections.forwarding')">
    <SettingsRow :label="t('settings.forwarding.mode')">
      <Segmented v-model="s.forwarding.mode" :options="modes" :label="t('settings.forwarding.mode')" />
    </SettingsRow>
    <div class="flex flex-col gap-4 py-3">
      <TextField v-model="target" :label="t('settings.forwarding.target')" ltr :error="needsTarget ? t('settings.accounts.required') : ''" />
      <TextField v-if="s.forwarding.mode === 'no_answer'" v-model="seconds" :label="t('settings.forwarding.seconds')" type="number" ltr />
    </div>
  </SettingsGroup>
</template>
