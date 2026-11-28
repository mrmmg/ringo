<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { useSettings } from "@/stores/settings";
import { useCalls } from "@/stores/calls";
import { digits } from "@/lib/format";
import TopTabs from "@/components/base/TopTabs.vue";
import BaseSwitch from "@/components/base/BaseSwitch.vue";
import AccountSwitcher from "@/components/app/AccountSwitcher.vue";
import { IconPhone } from "@/icons";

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
  <header class="flex h-16 flex-none items-center justify-between border-b border-border bg-surface px-8">
    <div class="flex items-center gap-7">
      <div class="flex h-[34px] w-[34px] items-center justify-center rounded-sm bg-accent text-on-accent"><IconPhone class="h-[18px] w-[18px]" aria-hidden="true" /></div>
      <TopTabs :tabs="tabs" />
    </div>
    <div class="flex items-center gap-4 text-small text-text-2">
      <AccountSwitcher />
      <span class="h-5 w-px bg-border" />
      <span class="flex items-center gap-2.5">{{ t("dnd") }}<BaseSwitch v-model="settings.dnd" :label="t('dnd')" small /></span>
    </div>
  </header>
</template>
