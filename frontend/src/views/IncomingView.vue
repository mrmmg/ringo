<script setup lang="ts">
import { computed, onMounted, onUnmounted } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useCalls } from "@/stores/calls";
import { useContacts } from "@/stores/contacts";
import { useSettings } from "@/stores/settings";
import { useAccounts } from "@/stores/accounts";
import { digits } from "@/lib/format";
import { ipc } from "@/ipc";
import Avatar from "@/components/base/Avatar.vue";
import BaseButton from "@/components/base/BaseButton.vue";
import { IconBellOff, IconCallEnd, IconPhone } from "@/icons";
import { isCtrl } from "@/lib/shortcuts";

const { t } = useI18n();
const router = useRouter();
const route = useRoute();
const isPopup = computed(() => !!route.meta.bare);
const calls = useCalls();
const contacts = useContacts();
const settings = useSettings();
const accounts = useAccounts();

const call = computed(() => calls.incoming[0]);
// Contact name first, then the provider's CNAM, then "Unknown".
const name = computed(() =>
  call.value ? (contacts.lookup(call.value.remote)?.name ?? call.value.remoteName ?? t("incoming.unknown")) : "",
);

async function answer() {
  const c = call.value;
  if (!c) return;
  try {
    await calls.answer(c.id);
  } catch {
    /* the caller hung up first: nothing to answer */
  }
  if (isPopup.value) {
    await ipc.app.showMain(); // the main window moves to the call screen on its own
    ipc.app.closeSelf();
  } else router.push("/call");
}
function decline() {
  if (call.value) void calls.reject(call.value.id, settings.dndCode === 486 ? 486 : 603);
}
/** Esc: in the popup it only dismisses the window (the call keeps ringing in the app). */
function ignore() {
  if (isPopup.value) ipc.app.closeSelf();
  else decline();
}
function silence() {
  void ipc.audio.stopRinging();
}
function onKey(e: KeyboardEvent) {
  if (e.key === "Escape") ignore();
  if (isCtrl(e) && e.key === "Enter") void answer();
}
onMounted(() => window.addEventListener("keydown", onKey));
onUnmounted(() => window.removeEventListener("keydown", onKey));
</script>

<template>
  <div v-if="call" class="mx-auto flex min-h-[340px] w-full max-w-[460px] flex-col gap-5 rounded-2xl border border-border-strong bg-surface p-6 shadow-window" role="alertdialog" :aria-label="t('incoming.title')">
    <div class="flex items-center justify-between text-small text-text-3">
      <span class="flex items-center gap-2 font-semibold text-accent-text"><span class="h-2 w-2 rounded-full bg-accent" />{{ t("incoming.title") }}</span>
      <span>{{ t("incoming.toExt", { n: accounts.active?.username ?? "" }) }}</span>
    </div>
    <div class="flex items-center gap-[18px]">
      <div class="relative h-[76px] w-[76px] flex-none">
        <span class="ring-pulse absolute -inset-2 rounded-full border-2 border-accent-ring" />
        <span class="ring-pulse absolute -inset-4 rounded-full border-2 border-accent-ring opacity-60" />
        <Avatar :name="name" :size="72" class="absolute inset-0 !h-full !w-full" />
      </div>
      <div class="min-w-0 flex-1">
        <div class="truncate text-[24px] font-bold">{{ name }}</div>
        <div dir="ltr" class="mt-1 text-[13.5px] text-text-3 text-start">{{ digits(call.remote, settings.locale) }}</div>
      </div>
    </div>
    <div v-if="calls.incoming.length > 1" class="text-caption text-text-3">{{ t("incoming.waiting") }}</div>
    <div class="mt-auto flex gap-2.5">
      <BaseButton variant="decline" class="flex-1" :aria-label="t('incoming.declineLabel')" @click="decline"><IconCallEnd class="h-6 w-6" aria-hidden="true" />{{ t("incoming.decline") }}</BaseButton>
      <button type="button" :aria-label="t('incoming.silence')" @click="silence" class="flex h-14 w-14 items-center justify-center rounded-lg border border-border-strong bg-surface text-text-2"><IconBellOff class="h-[22px] w-[22px]" aria-hidden="true" /></button>
      <BaseButton variant="accept" class="flex-1" :aria-label="t('incoming.answerLabel')" @click="answer"><IconPhone class="h-6 w-6" aria-hidden="true" />{{ t("incoming.answer") }}</BaseButton>
    </div>
  </div>
</template>
