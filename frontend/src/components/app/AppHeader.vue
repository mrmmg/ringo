<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { useSettings } from "@/stores/settings";
import { useCalls } from "@/stores/calls";
import { digits } from "@/lib/format";
import TopTabs from "@/components/base/TopTabs.vue";
import BaseSwitch from "@/components/base/BaseSwitch.vue";
import AccountSwitcher from "@/components/app/AccountSwitcher.vue";

const { t } = useI18n();
const settings = useSettings();
const calls = useCalls();

const tabs = computed(() => [
  { to: "/", label: t("nav.home") },
  ...(calls.current ? [{ to: "/call", label: t("nav.call"), live: true }] : []),
  { to: "/recents", label: t("nav.recents"), badge: calls.missedCount ? digits(calls.missedCount, settings.locale) : undefined, badgeLabel: t("call.missed") },
  { to: "/contacts", label: t("nav.contacts") },
  { to: "/settings", label: t("nav.settings") },
]);

</script>

<template>
  <header class="flex flex-none flex-col gap-1 border-b border-border bg-surface px-3 py-2">
    <div class="flex items-center gap-2">
      <img src="/phone-call.png" alt="Ringo" class="h-[30px] w-[30px] flex-none" />
      <TopTabs :tabs="tabs" />
    </div>
    <div class="flex items-center justify-between gap-3 text-small text-text-2">
      <AccountSwitcher />
      
      <span class="flex items-center gap-2.5">{{ t("dnd") }}<BaseSwitch v-model="settings.dnd" :label="t('dnd')" small /></span>
    </div>
  </header>
</template>
