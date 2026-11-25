<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import { useCalls } from "@/stores/calls";
import { useContacts } from "@/stores/contacts";
import { useSettings } from "@/stores/settings";
import { digits, formatDuration } from "@/lib/format";
import { useNow } from "@/lib/useNow";
import { IconCallEnd, IconForward, IconMic, IconMicOff } from "@/icons";

// Always-visible way back to the call while browsing other pages.
const { t } = useI18n();
const route = useRoute();
const calls = useCalls();
const contacts = useContacts();
const settings = useSettings();
const now = useNow();

const call = computed(() => calls.current);
const visible = computed(() => !!call.value && route.path !== "/call");
const name = computed(() => (call.value ? contacts.lookup(call.value.remote)?.name ?? digits(call.value.remote, settings.locale) : ""));
const status = computed(() => {
  const c = call.value;
  if (!c) return "";
  if (c.answeredAt && c.state !== "held") return formatDuration((now.value - new Date(c.answeredAt).getTime()) / 1000, settings.locale);
  if (c.state === "held") return t("call.held");
  return c.state === "dialing" ? t("call.dialing") : t("call.ringing");
});
const others = computed(() => calls.held.length);

const toggleMute = () => call.value && calls.mute(call.value.id, !call.value.muted);
const end = () => call.value && calls.hangup(call.value.id);
</script>

<template>
  <div v-if="visible && call" role="region" :aria-label="t('call.ongoing')" class="flex h-12 flex-none items-center gap-3 bg-accept px-8 text-white">
    <RouterLink to="/call" class="flex min-w-0 flex-1 items-center gap-3 text-white no-underline" :aria-label="t('call.returnToCall')">
      <span class="ring-pulse h-2.5 w-2.5 flex-none rounded-full bg-white" aria-hidden="true" />
      <span class="truncate text-body font-bold">{{ name }}</span>
      <span dir="ltr" class="flex-none text-small font-medium tabular-nums opacity-90">{{ status }}</span>
      <span v-if="others" class="flex-none rounded-full bg-white/25 px-2 text-caption font-semibold">+{{ digits(others, settings.locale) }}</span>
      <span class="ms-auto flex flex-none items-center gap-1 text-small font-semibold">{{ t("call.returnToCall") }}<IconForward class="h-4 w-4 rtl:rotate-180" aria-hidden="true" /></span>
    </RouterLink>
    <button type="button" class="flex h-9 w-9 flex-none items-center justify-center rounded-full" :class="call.muted ? 'bg-white text-accept' : 'bg-white/20 text-white'" :aria-label="t('call.mute')" :aria-pressed="call.muted" @click="toggleMute">
      <component :is="call.muted ? IconMicOff : IconMic" class="h-5 w-5" aria-hidden="true" />
    </button>
    <button type="button" class="flex h-9 w-9 flex-none items-center justify-center rounded-full bg-danger-solid text-white" :aria-label="t('home.endCall')" @click="end">
      <IconCallEnd class="h-5 w-5" aria-hidden="true" />
    </button>
  </div>
</template>
