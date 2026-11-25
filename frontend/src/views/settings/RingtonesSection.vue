<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { ipc, type Ringtone } from "@/ipc";
import { useSettings } from "@/stores/settings";
import { digits } from "@/lib/format";
import BaseButton from "@/components/base/BaseButton.vue";
import SettingsGroup from "@/components/base/SettingsGroup.vue";
import SettingsRow from "@/components/base/SettingsRow.vue";
import StatusBanner from "@/components/base/StatusBanner.vue";

const { t } = useI18n();
const s = useSettings();
const tones = ref<Ringtone[]>([]);
const error = ref("");
const playing = ref("");

async function load() {
  tones.value = await ipc.audio.ringtones();
}
onMounted(() => load().catch((e) => (error.value = String(e?.message ?? e))));

async function toggle(id: string) {
  error.value = "";
  try {
    if (playing.value === id) {
      await ipc.audio.stopPreview();
      playing.value = "";
      return;
    }
    await ipc.audio.preview(id);
    playing.value = id;
    setTimeout(() => playing.value === id && (playing.value = ""), 6000); // previews are short
  } catch (e) {
    error.value = String((e as Error)?.message ?? e);
    playing.value = "";
  }
}

async function pick(ev: Event) {
  const input = ev.target as HTMLInputElement;
  const f = input.files?.[0];
  input.value = "";
  if (!f) return;
  error.value = "";
  if (f.size > 10 * 1024 * 1024) {
    error.value = t("settings.ringtones.wavOnly");
    return;
  }
  try {
    const bytes = new Uint8Array(await f.arrayBuffer());
    let bin = "";
    for (let i = 0; i < bytes.length; i += 0x8000) bin += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
    await ipc.audio.addRingtone(f.name, btoa(bin));
    await load();
  } catch {
    error.value = t("settings.ringtones.wavOnly"); // backend rejects non-WAV / too long
  }
}

async function remove(id: string) {
  error.value = "";
  try {
    await ipc.audio.removeRingtone(id);
    if (s.ringtoneId === id) s.ringtoneId = "classic";
    await load();
  } catch (e) {
    error.value = String((e as Error)?.message ?? e);
  }
}
</script>

<template>
  <StatusBanner v-if="error" kind="error" :title="error" />
  <SettingsGroup :title="t('settings.sections.ringtones')">
    <SettingsRow :label="t('settings.ringtones.volume')">
      <input v-model.number="s.ringVolume" type="range" min="0" max="100" :aria-label="t('settings.ringtones.volume')" class="w-40" />
      <span class="w-10 text-end text-caption">{{ digits(s.ringVolume, s.locale) }}</span>
    </SettingsRow>
    <SettingsRow v-for="r in tones" :key="r.id" :label="r.name" :hint="r.builtin ? t('settings.ringtones.builtin') : t('settings.ringtones.custom')">
      <label class="flex items-center gap-2 text-text">
        <input v-model="s.ringtoneId" type="radio" name="ringtone" :value="r.id" :aria-label="`${t('settings.ringtones.default')}: ${r.name}`" />
      </label>
      <BaseButton variant="tonal" @click="toggle(r.id)">{{ playing === r.id ? t("settings.ringtones.stop") : t("settings.ringtones.preview") }}</BaseButton>
      <BaseButton v-if="!r.builtin" variant="secondary" @click="remove(r.id)">{{ t("settings.ringtones.remove") }}</BaseButton>
    </SettingsRow>
    <div class="flex flex-col gap-2 py-3">
      <label class="inline-flex h-11 w-fit cursor-pointer items-center rounded-md bg-accent-tint px-5 text-body font-semibold text-accent-text">
        {{ t("settings.ringtones.choose") }}
        <input type="file" accept=".wav,audio/wav" class="sr-only" @change="pick" />
      </label>
      <span class="text-caption text-text-3">{{ t("settings.ringtones.wavOnly") }}</span>
    </div>
  </SettingsGroup>
</template>
