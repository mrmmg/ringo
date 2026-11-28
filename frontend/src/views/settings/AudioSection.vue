<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { ipc, type AudioDevice } from "@/ipc";
import { useSettings } from "@/stores/settings";
import { digits } from "@/lib/format";
import BaseButton from "@/components/base/BaseButton.vue";
import SelectField from "@/components/base/SelectField.vue";
import SettingsGroup from "@/components/base/SettingsGroup.vue";
import SettingsRow from "@/components/base/SettingsRow.vue";
import BaseSwitch from "@/components/base/BaseSwitch.vue";
import StatusBanner from "@/components/base/StatusBanner.vue";

const { t } = useI18n();
const s = useSettings();
const devices = ref<AudioDevice[]>([]);
const error = ref("");
const level = ref<number | null>(null);
const testing = ref(false);

onMounted(async () => {
  try {
    devices.value = await ipc.audio.devices();
  } catch (e) {
    error.value = String((e as Error)?.message ?? e);
  }
});

const opts = (input: boolean) =>
  computed(() => [
    { value: "", label: t("settings.audio.systemDefault") },
    ...devices.value.filter((d) => d.input === input).map((d) => ({ value: d.id, label: d.name })),
  ]);
const inputs = opts(true);
const outputs = opts(false);

async function testMic() {
  testing.value = true;
  level.value = null;
  error.value = "";
  try {
    level.value = await ipc.audio.micLevel(s.inputDevice);
  } catch (e) {
    error.value = String((e as Error)?.message ?? e);
  } finally {
    testing.value = false;
  }
}
</script>

<template>
  <StatusBanner v-if="error" kind="error" :title="error" />
  <StatusBanner v-else-if="!devices.length" kind="error" :title="t('settings.audio.noDevices')" />
  <SettingsGroup :title="t('settings.sections.audio')">
    <div class="flex flex-col gap-4 py-3">
      <SelectField v-model="s.inputDevice" :label="t('settings.audio.input')" :options="inputs" />
      <SelectField v-model="s.outputDevice" :label="t('settings.audio.output')" :options="outputs" />
      <SelectField v-model="s.ringDevice" :label="t('settings.audio.ringDevice')" :options="outputs" />
    </div>
    <SettingsRow :label="t('settings.audio.level')">
      <span v-if="testing" class="text-caption">{{ t("settings.audio.testing") }}</span>
      <span v-else-if="level !== null" class="text-caption" :class="level < 2 ? 'text-danger-text' : ''">
        {{ level < 2 ? t("settings.audio.quiet") : t("settings.audio.levelResult", { n: digits(level, s.locale) }) }}
      </span>
      <BaseButton variant="tonal" :disabled="testing" @click="testMic">{{ t("settings.audio.testMic") }}</BaseButton>
    </SettingsRow>
    <SettingsRow :label="t('settings.audio.noise')">
      <BaseSwitch v-model="s.noiseSuppression" :label="t('settings.audio.noise')" />
    </SettingsRow>
    <SettingsRow :label="t('settings.audio.agc')">
      <BaseSwitch v-model="s.agc" :label="t('settings.audio.agc')" />
    </SettingsRow>
  </SettingsGroup>
  <StatusBanner kind="ok" :title="t('settings.audio.dspNote')" />
</template>
