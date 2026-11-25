<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { useSettings } from "@/stores/settings";
import { useAccounts } from "@/stores/accounts";
import { useCalls } from "@/stores/calls";
import { digits } from "@/lib/format";
import TopTabs from "@/components/base/TopTabs.vue";
import BaseSwitch from "@/components/base/BaseSwitch.vue";
import { IconPhone } from "@/icons";

const { t } = useI18n();
const settings = useSettings();
const accounts = useAccounts();
const calls = useCalls();

const tabs = computed(() => [
  { to: "/", label: t("nav.home") },
  ...(calls.current ? [{ to: "/call", label: t("nav.call"), live: true }] : []),
  { to: "/recents", label: t("nav.recents"), badge: calls.missedCount ? digits(calls.missedCount, settings.locale) : undefined, badgeLabel: t("call.missed") },
  { to: "/contacts", label: t("nav.contacts") },
  { to: "/settings", label: t("nav.settings") },
]);

const status = computed(() => {
  const a = accounts.active;
  if (!a) return { dot: "bg-offline", text: t("status.noAccount") };
  const s = accounts.activeState;
  const text = s === "ok" ? t("status.registered") : s === "failed" ? t("status.failed") : s === "disabled" ? t("status.disabled") : t("status.registering");
  const dot = s === "ok" ? "bg-ok" : s === "failed" ? "bg-danger-solid" : s === "registering" ? "bg-busy" : "bg-offline";
  return { dot, text: `${t("ext", { n: digits(a.username, settings.locale) })} · ${text}` };
});
</script>

<template>
  <header class="flex h-16 flex-none items-center justify-between border-b border-border bg-surface px-8">
    <div class="flex items-center gap-7">
      <div class="flex h-[34px] w-[34px] items-center justify-center rounded-sm bg-accent text-on-accent"><IconPhone class="h-[18px] w-[18px]" aria-hidden="true" /></div>
      <TopTabs :tabs="tabs" />
    </div>
    <div class="flex items-center gap-4 text-small text-text-2">
      <RouterLink to="/settings/accounts" class="flex items-center gap-2 text-text-2 no-underline">
        <span class="h-2 w-2 rounded-full" :class="status.dot" />{{ status.text }}
      </RouterLink>
      <span class="h-5 w-px bg-border" />
      <span class="flex items-center gap-2.5">{{ t("dnd") }}<BaseSwitch v-model="settings.dnd" :label="t('dnd')" small /></span>
    </div>
  </header>
</template>
