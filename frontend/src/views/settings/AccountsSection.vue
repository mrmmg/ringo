<script setup lang="ts">
import { computed, reactive, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useAccounts, blankAccount, type Account, type Transport } from "@/stores/accounts";
import { useSettings } from "@/stores/settings";
import { formatTime, toAsciiDigits } from "@/lib/format";
import BaseButton from "@/components/base/BaseButton.vue";
import BaseSwitch from "@/components/base/BaseSwitch.vue";
import Segmented from "@/components/base/Segmented.vue";
import StatusBanner from "@/components/base/StatusBanner.vue";
import TextField from "@/components/base/TextField.vue";
import PasswordField from "@/components/base/PasswordField.vue";
import SettingsGroup from "@/components/base/SettingsGroup.vue";
import SettingsRow from "@/components/base/SettingsRow.vue";

const { t } = useI18n();
const store = useAccounts();
const settings = useSettings();

const form = ref<Account | null>(null);
const password = ref("");
const errors = reactive<Record<string, string>>({});

const transports = [
  { value: "udp" as Transport, label: "UDP" },
  { value: "tcp" as Transport, label: "TCP" },
  { value: "tls" as Transport, label: "TLS" },
];
const codecInput = computed({
  get: () => form.value?.codecs.join(", ") ?? "",
  set: (v: string) => form.value && (form.value.codecs = v.split(",").map((s) => s.trim()).filter(Boolean)),
});

function startNew() {
  form.value = blankAccount();
  password.value = "";
}
function startEdit(a: Account) {
  form.value = { ...a, codecs: [...a.codecs] };
  password.value = "";
}
/** Ports, usernames, hosts and proxies are technical values: store ASCII only. */
const ascii = (v: string | undefined) => toAsciiDigits((v ?? "").trim());
const asciiNum = (v: number | string) => Math.trunc(Number(toAsciiDigits(String(v)))) || 0;

async function save() {
  const f = form.value!;
  f.username = ascii(f.username);
  f.domain = ascii(f.domain);
  f.authUsername = ascii(f.authUsername);
  f.outboundProxy = ascii(f.outboundProxy);
  f.stunServer = ascii(f.stunServer);
  f.port = asciiNum(f.port);
  f.regExpiry = asciiNum(f.regExpiry);
  f.keepalive = asciiNum(f.keepalive);
  errors.username = f.username ? "" : t("settings.accounts.required");
  errors.domain = f.domain ? "" : t("settings.accounts.required");
  if (errors.username || errors.domain) return;
  if (!f.displayName) f.displayName = f.username;
  if (f.id) await store.update(f, password.value);
  else await store.create(f, password.value);
  if (store.lastError) return; // keep the form open so the error can be read
  form.value = null;
}
function stateOf(id: string) {
  return store.state[id];
}
</script>

<template>
  <StatusBanner v-if="store.lastError" kind="error" :title="store.lastError" class="mb-4" />
  <div v-if="!form" class="flex flex-col gap-4">
    <div v-if="!store.items.length" class="flex flex-col items-center gap-3 rounded-xl border border-border bg-surface p-10 text-center">
      <h2 class="text-subtitle font-bold">{{ t("settings.accounts.empty") }}</h2>
      <BaseButton @click="startNew">{{ t("settings.accounts.first") }}</BaseButton>
    </div>
    <template v-else>
      <div v-for="a in store.items" :key="a.id" class="flex flex-col gap-3">
        <StatusBanner
          v-if="stateOf(a.id)?.s === 'ok'"
          kind="ok"
          :title="`${a.displayName} · ${t('settings.accounts.registeredAt')}`"
          :body="stateOf(a.id)?.at ? formatTime(new Date(stateOf(a.id)!.at!), settings.locale, settings.timeZone) : ''"
        />
        <StatusBanner v-else-if="stateOf(a.id)?.s === 'failed'" kind="error" :title="t('settings.accounts.failedTitle')" :body="t('settings.accounts.failedReason', { reason: stateOf(a.id)?.reason ?? '' })" />
        <SettingsGroup :title="a.displayName">
          <SettingsRow :label="t('settings.accounts.server')"><span dir="ltr">{{ a.domain }}:{{ a.port }}</span></SettingsRow>
          <SettingsRow :label="t('settings.accounts.username')"><span dir="ltr">{{ a.username }}</span></SettingsRow>
          <SettingsRow :label="t('settings.accounts.transport')"><span dir="ltr">{{ a.transport.toUpperCase() }}</span></SettingsRow>
          <SettingsRow :label="t('settings.accounts.active')">
            <BaseButton v-if="store.active?.id !== a.id" variant="tonal" @click="store.setActive(a.id)">{{ t("settings.accounts.makeActive") }}</BaseButton>
            <span v-else class="font-semibold text-ok-text">{{ t("settings.accounts.active") }}</span>
          </SettingsRow>
          <SettingsRow label=" ">
            <BaseButton variant="secondary" @click="startEdit(a)">{{ t("contacts.edit") }}</BaseButton>
            <BaseButton variant="secondary" @click="store.remove(a.id)">{{ t("settings.accounts.delete") }}</BaseButton>
          </SettingsRow>
        </SettingsGroup>
      </div>
      <BaseButton class="self-start" @click="startNew">{{ t("settings.accounts.add") }}</BaseButton>
    </template>
  </div>

  <form v-else class="flex flex-col gap-[18px] rounded-xl border border-border bg-surface px-[26px] py-[22px]" @submit.prevent="save">
    <h2 class="text-subtitle font-bold">{{ t("settings.accounts.title") }}</h2>
    <div class="grid grid-cols-2 gap-4">
      <TextField v-model="form.displayName" :label="t('settings.accounts.displayName')" />
      <TextField v-model="form.username" :label="t('settings.accounts.username')" ltr :error="errors.username" />
      <TextField v-model="form.authUsername" :label="t('settings.accounts.authUser')" ltr />
      <PasswordField v-model="password" :label="t('settings.accounts.password')" />
      <TextField v-model="form.domain" :label="t('settings.accounts.server')" ltr :error="errors.domain" />
      <TextField v-model.number="form.port" :label="t('settings.accounts.port')" ltr type="number" />
      <TextField v-model="form.outboundProxy" :label="t('settings.accounts.proxy')" ltr />
      <TextField v-model="form.stunServer" :label="t('settings.accounts.stun')" ltr />
      <TextField v-model.number="form.regExpiry" :label="t('settings.accounts.expiry')" ltr type="number" />
      <TextField v-model.number="form.keepalive" :label="t('settings.accounts.keepalive')" ltr type="number" />
      <TextField v-model="codecInput" :label="t('settings.accounts.codecs')" ltr />
    </div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div class="flex flex-col gap-1.5 text-caption font-semibold text-text-2">
        {{ t("settings.accounts.transport") }}
        <Segmented v-model="form.transport" :options="transports" :label="t('settings.accounts.transport')" ltr />
      </div>
      <label class="flex items-center gap-2.5 text-[14px]">{{ t("settings.accounts.srtp") }}<BaseSwitch v-model="form.srtp" :label="t('settings.accounts.srtp')" /></label>
      <label class="flex items-center gap-2.5 text-[14px]">{{ t("settings.accounts.enabled") }}<BaseSwitch v-model="form.enabled" :label="t('settings.accounts.enabled')" /></label>
    </div>
    <div class="flex gap-2.5">
      <BaseButton type="submit" class="!h-[46px] !px-7">{{ t("settings.accounts.save") }}</BaseButton>
      <BaseButton variant="secondary" class="!h-[46px]" @click="form = null">{{ t("settings.accounts.cancel") }}</BaseButton>
    </div>
  </form>
</template>
