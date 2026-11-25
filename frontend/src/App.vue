<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useCalls } from "@/stores/calls";
import { useAccounts } from "@/stores/accounts";
import { useSettings } from "@/stores/settings";
import { useSync } from "@/stores/sync";
import { useContacts } from "@/stores/contacts";
import { useHistory } from "@/stores/history";
import AppHeader from "@/components/app/AppHeader.vue";
import OngoingCallBar from "@/components/app/OngoingCallBar.vue";
import IncomingView from "@/views/IncomingView.vue";
import StatusBanner from "@/components/base/StatusBanner.vue";
import BaseButton from "@/components/base/BaseButton.vue";
import { ipc } from "@/ipc";
import { isCtrl, keyOf } from "@/lib/shortcuts";

const route = useRoute();
const router = useRouter();
const { t } = useI18n();
const calls = useCalls();
const accounts = useAccounts();
const appSettings = useSettings();
let stop = () => {};

const mockMode = ref(false);
function onKey(e: KeyboardEvent) {
  if (route.meta.bare) return;
  // Ctrl/Cmd+M mutes the foreground call (Ctrl+K, Enter, Esc live in their own views).
  if (isCtrl(e) && keyOf(e) === "m" && calls.current) {
    e.preventDefault();
    void calls.mute(calls.current.id, !calls.current.muted);
  }
}
onMounted(async () => {
  await router.isReady();
  const popup = !!route.meta.bare; // the incoming popup is a second webview with the same app
  stop = calls.start(!popup);
  accounts.boot();
  void useContacts().boot(popup);
  if (!popup) void useHistory().boot();
  appSettings.boot(popup).then(() => !popup && useSync().startScheduler());
  if (!popup) window.addEventListener("keydown", onKey);
  mockMode.value = (await ipc.mode()) === "mock";
});
onUnmounted(() => {
  stop();
  window.removeEventListener("keydown", onKey);
});

// Looking at Recents clears the missed-call badge (and the tray counter).
watch(
  () => route.path,
  (p) => {
    if (p === "/recents" && !route.meta.bare) {
      calls.missedCount = 0;
      void ipc.app.clearMissed();
    }
  },
);

// An active or dialing call always pulls the user to the call screen.
watch(
  () => calls.current?.id,
  (id) => {
    if (id && route.path !== "/call" && !route.meta.bare) router.push("/call");
  },
);
</script>

<template>
  <RouterView v-if="route.meta.bare" />
  <div v-else class="flex h-full flex-col bg-app text-text">
    <AppHeader />
    <OngoingCallBar />
    <StatusBanner v-if="calls.lastError" kind="error" :title="t('home.dialFailed')" :body="calls.lastError" class="mx-12 mt-4 !py-2" />
    <StatusBanner v-if="mockMode" kind="ok" :title="t('banner.mock')" class="mx-12 mt-4 !py-2" />
    <div v-if="calls.incoming.length" class="mx-12 mt-4"><IncomingView /></div>
    <RouterView />
    <div v-if="mockMode" class="fixed bottom-4 end-4 z-20">
      <BaseButton variant="tonal" @click="ipc.calls.simulateIncoming('104')">Simulate incoming call</BaseButton>
    </div>
  </div>
</template>
