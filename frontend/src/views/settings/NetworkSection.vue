<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { useSettings } from "@/stores/settings";
import SettingsGroup from "@/components/base/SettingsGroup.vue";
import StatusBanner from "@/components/base/StatusBanner.vue";
import TextField from "@/components/base/TextField.vue";

const { t } = useI18n();
const s = useSettings();
const num = (get: () => number, set: (n: number) => void) =>
  computed({ get, set: (v: string | number) => set(Math.max(0, Math.trunc(Number(v) || 0))) });

const sipPort = num(() => s.network.sipPort, (n) => (s.network.sipPort = Math.min(65535, n)));
const rtpMin = num(() => s.network.rtpMin, (n) => (s.network.rtpMin = n));
const rtpMax = num(() => s.network.rtpMax, (n) => (s.network.rtpMax = n));
const keepalive = num(() => s.network.keepalive, (n) => (s.network.keepalive = Math.min(300, n)));
const stun = computed({ get: () => s.network.stun, set: (v: string | number) => (s.network.stun = String(v).trim()) });
const dscp = num(() => s.network.dscp, (n) => (s.network.dscp = Math.min(63, n)));
const rangeBad = computed(() => s.network.rtpMin < 1024 || s.network.rtpMax > 65535 || s.network.rtpMax <= s.network.rtpMin);
</script>

<template>
  <StatusBanner kind="ok" :title="`${t('settings.network.restart')} / ${t('settings.network.nextCall')}`" />
  <SettingsGroup :title="t('settings.sections.network')">
    <div class="flex flex-col gap-4 py-3">
      <TextField v-model="sipPort" :label="`${t('settings.network.sipPort')} (0 = ${t('settings.network.auto')})`" type="number" ltr />
      <div class="grid grid-cols-2 gap-4">
        <TextField v-model="rtpMin" :label="`${t('settings.network.rtp')}: ${t('settings.network.from')}`" type="number" ltr :error="rangeBad ? t('settings.network.invalidRange') : ''" />
        <TextField v-model="rtpMax" :label="`${t('settings.network.rtp')}: ${t('settings.network.to')}`" type="number" ltr />
      </div>
      <TextField v-model="keepalive" :label="t('settings.network.keepalive')" type="number" ltr />
    </div>
  </SettingsGroup>
  <SettingsGroup :title="t('settings.network.stun')">
    <div class="py-3">
      <TextField v-model="stun" :label="t('settings.network.stun')" ltr placeholder="stun.example.com:3478" />
      <p class="mt-1.5 text-caption text-text-3">{{ t("settings.network.stunHint") }}</p>
    </div>
    <div class="py-3">
      <TextField v-model="dscp" :label="t('settings.network.dscp')" type="number" ltr />
      <p class="mt-1.5 text-caption text-text-3">{{ t("settings.network.dscpHint") }}</p>
    </div>
  </SettingsGroup>
</template>
