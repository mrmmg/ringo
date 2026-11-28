<script setup lang="ts">
import { computed, reactive, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useSettings } from "@/stores/settings";
import { useSync } from "@/stores/sync";
import { digits, formatDate, formatTime } from "@/lib/format";
import BaseButton from "@/components/base/BaseButton.vue";
import SelectField from "@/components/base/SelectField.vue";
import SettingsGroup from "@/components/base/SettingsGroup.vue";
import SettingsRow from "@/components/base/SettingsRow.vue";
import StatusBanner from "@/components/base/StatusBanner.vue";
import TextField from "@/components/base/TextField.vue";

const { t } = useI18n();
const s = useSettings();
const sync = useSync();
const editing = ref(false);
const err = ref("");
const form = reactive({ url: "", intervalMin: "0", auth: "none", secret: "" });

const intervals = computed(() => [
  { value: "0", label: t("settings.sync.manual") },
  ...[15, 60, 360, 1440].map((m) => ({ value: String(m), label: `${digits(m, s.locale)} ${t("settings.sync.interval").match(/\((.*)\)/)?.[1] ?? "min"}` })),
]);
const auths = computed(() => [
  { value: "none", label: t("settings.sync.none") },
  { value: "bearer", label: t("settings.sync.bearer") },
  { value: "basic", label: t("settings.sync.basic") },
]);
const isHttp = computed(() => form.url.trim().toLowerCase().startsWith("http://"));

function add() {
  Object.assign(form, { url: "", intervalMin: "0", auth: "none", secret: "" });
  err.value = "";
  editing.value = true;
}
function save() {
  const url = form.url.trim();
  if (!/^https?:\/\/[^/\s]+/i.test(url)) {
    err.value = t("settings.sync.urlRequired");
    return;
  }
  s.syncSources.push({
    id: crypto.randomUUID(),
    url,
    intervalMin: Number(form.intervalMin) || 0,
    auth: form.auth as "none" | "bearer" | "basic",
    secret: form.auth === "none" ? "" : form.secret,
    lastSynced: "",
    lastStatus: "",
  });
  editing.value = false;
}
function remove(id: string) {
  s.syncSources = s.syncSources.filter((x) => x.id !== id);
}
function when(iso: string) {
  if (!iso) return t("settings.sync.never");
  const d = new Date(iso);
  return `${formatDate(d, s.locale, s.timeZone)} ${formatTime(d, s.locale, s.timeZone)}`;
}
function outcome(id: string) {
  const r = sync.results[id];
  if (!r) return "";
  if ("error" in r) return t("settings.sync.failed", { reason: r.error });
  return `${t("settings.sync.added", { n: digits(r.added, s.locale) })} · ${t("settings.sync.skipped", { n: digits(r.skipped + r.invalid, s.locale) })}`;
}
</script>

<template>
  <SettingsGroup v-if="!editing" :title="t('settings.sections.contactsSync')">
    <p v-if="!s.syncSources.length" class="py-4 text-text-3">{{ t("settings.sync.empty") }}</p>
    <SettingsRow
      v-for="src in s.syncSources"
      :key="src.id"
      :label="src.url"
      :hint="`${t('settings.sync.last')}: ${when(src.lastSynced)}${src.lastStatus && src.lastStatus !== 'ok' ? ' · ' + src.lastStatus : ''}${outcome(src.id) ? ' · ' + outcome(src.id) : ''}`"
    >
      <BaseButton variant="tonal" :disabled="!!sync.busy" @click="sync.run(src.id)">{{ sync.busy === src.id ? t("settings.sync.syncing") : t("settings.sync.syncNow") }}</BaseButton>
      <BaseButton variant="secondary" @click="remove(src.id)">{{ t("settings.sync.remove") }}</BaseButton>
    </SettingsRow>
    <div class="py-3"><BaseButton @click="add">{{ t("settings.sync.add") }}</BaseButton></div>
  </SettingsGroup>

  <SettingsGroup v-else :title="t('settings.sync.add')">
    <div class="flex flex-col gap-4 py-3">
      <TextField v-model="form.url" :label="t('settings.sync.url')" ltr placeholder="https://" :error="err" />
      <StatusBanner v-if="isHttp" kind="error" :title="t('settings.sync.httpWarn')" />
      <SelectField v-model="form.intervalMin" :label="t('settings.sync.interval')" :options="intervals" />
      <SelectField v-model="form.auth" :label="t('settings.sync.auth')" :options="auths" />
      <TextField v-if="form.auth !== 'none'" v-model="form.secret" :label="t('settings.sync.secret')" type="password" ltr autocomplete="off" />
      <div class="flex gap-3">
        <BaseButton @click="save">{{ t("settings.sync.saveSource") }}</BaseButton>
        <BaseButton variant="secondary" @click="editing = false">{{ t("settings.sync.cancel") }}</BaseButton>
      </div>
    </div>
  </SettingsGroup>
</template>
