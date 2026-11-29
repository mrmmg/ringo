<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { ipc, type AboutInfo, type UpdateInfo } from "@/ipc";
import { useSettings } from "@/stores/settings";
import BaseSwitch from "@/components/base/BaseSwitch.vue";
import BaseButton from "@/components/base/BaseButton.vue";
import Segmented from "@/components/base/Segmented.vue";
import SettingsGroup from "@/components/base/SettingsGroup.vue";
import SettingsRow from "@/components/base/SettingsRow.vue";
import StatusBanner from "@/components/base/StatusBanner.vue";

const { t } = useI18n();
// Required by the Flaticon free licence wherever the icon ships.
const iconCreditUrl = "https://www.flaticon.com/free-icons/telephone";
const iconCredit = "Telephone icons created by lakonicon - Flaticon";
const s = useSettings();
const about = ref<AboutInfo | null>(null);
const note = ref("");
const error = ref("");
const confirming = ref(false);

const upd = ref<UpdateInfo | null>(null);
const checking = ref(false);
async function checkNow() {
  checking.value = true;
  try {
    upd.value = await ipc.update.check();
  } catch (e) {
    upd.value = { current: "", latest: "", available: false, url: "", downloadUrl: "", error: String((e as Error)?.message ?? e) };
  } finally {
    checking.value = false;
  }
}

type Level = "debug" | "info" | "warn" | "error";
const levels = computed(() => [
  { value: "debug" as Level, label: t("settings.advanced.levelDebug") },
  { value: "info" as Level, label: t("settings.advanced.levelInfo") },
  { value: "warn" as Level, label: t("settings.advanced.levelWarn") },
  { value: "error" as Level, label: t("settings.advanced.levelError") },
]);

onMounted(async () => {
  about.value = await ipc.settings.about();
  // Auto-check once per visit; "dev" builds have nothing to compare against.
  if (s.checkUpdates && about.value.version !== "dev") void checkNow();
});

async function run(fn: () => Promise<void>) {
  error.value = note.value = "";
  try {
    await fn();
  } catch (e) {
    error.value = String((e as Error)?.message ?? e);
  }
}
const openLogs = () => run(() => ipc.settings.openLogs());
const exportBundle = () =>
  run(async () => {
    const path = await ipc.settings.exportDiagnostics();
    if (path) note.value = t("settings.advanced.exported", { path });
  });
const reset = () =>
  run(async () => {
    await s.resetAll();
    confirming.value = false;
    note.value = t("settings.advanced.resetDone");
  });
</script>

<template>
  <StatusBanner v-if="error" kind="error" :title="error" />
  <StatusBanner v-else-if="note" kind="ok" :title="note" />
  <SettingsGroup :title="t('settings.sections.advanced')">
    <SettingsRow :label="t('settings.advanced.logLevel')"><Segmented v-model="s.logLevel" :options="levels" :label="t('settings.advanced.logLevel')" /></SettingsRow>
    <SettingsRow :label="t('settings.advanced.openLogs')"><BaseButton variant="tonal" @click="openLogs">{{ t("settings.advanced.openLogs") }}</BaseButton></SettingsRow>
    <SettingsRow :label="t('settings.advanced.export')"><BaseButton variant="tonal" @click="exportBundle">{{ t("settings.advanced.export") }}</BaseButton></SettingsRow>
    <SettingsRow :label="t('settings.advanced.reset')">
      <template v-if="!confirming"><BaseButton variant="secondary" @click="confirming = true">{{ t("settings.advanced.reset") }}</BaseButton></template>
      <template v-else>
        <span class="text-caption text-text-2">{{ t("settings.advanced.resetConfirm") }}</span>
        <BaseButton variant="decline" @click="reset">{{ t("settings.advanced.resetYes") }}</BaseButton>
        <BaseButton variant="secondary" @click="confirming = false">{{ t("settings.sync.cancel") }}</BaseButton>
      </template>
    </SettingsRow>
  </SettingsGroup>
  <SettingsGroup :title="t('settings.advanced.updates')">
    <SettingsRow :label="t('settings.advanced.autoCheck')"><BaseSwitch v-model="s.checkUpdates" :label="t('settings.advanced.autoCheck')" /></SettingsRow>
    <SettingsRow :label="t('settings.advanced.checkNow')">
      <BaseButton variant="tonal" :disabled="checking" @click="checkNow">{{ checking ? t("settings.advanced.checking") : t("settings.advanced.checkNow") }}</BaseButton>
    </SettingsRow>
    <div v-if="upd" class="py-2">
      <StatusBanner v-if="upd.error" kind="error" :title="t('settings.advanced.checkFailed', { e: upd.error })" />
      <StatusBanner v-else-if="upd.available" kind="ok" :title="t('settings.advanced.available', { v: upd.latest })">
        <div class="flex flex-wrap gap-2">
          <BaseButton v-if="upd.downloadUrl" @click="ipc.update.open(upd.downloadUrl)">{{ t("settings.advanced.download") }}</BaseButton>
          <BaseButton variant="secondary" @click="ipc.update.open(upd.url)">{{ t("settings.advanced.releasePage") }}</BaseButton>
        </div>
      </StatusBanner>
      <p v-else class="text-small text-text-3">{{ t("settings.advanced.upToDate", { v: upd.current }) }}</p>
    </div>
  </SettingsGroup>
  <SettingsGroup v-if="about" :title="t('settings.advanced.about')">
    <SettingsRow :label="t('settings.advanced.version')"><span dir="ltr">{{ about.version }}</span></SettingsRow>
    <SettingsRow :label="t('settings.advanced.runtime')"><span dir="ltr">{{ about.go }} · {{ about.os }}</span></SettingsRow>
    <SettingsRow v-for="l in about.libraries" :key="l" :label="t('settings.advanced.libraries')"><span dir="ltr">{{ l }}</span></SettingsRow>
    <SettingsRow :label="t('settings.advanced.attribution')">
      <a :href="iconCreditUrl" target="_blank" rel="noreferrer noopener" class="text-accent-text underline" dir="ltr">{{ iconCredit }}</a>
    </SettingsRow>
  </SettingsGroup>
</template>
