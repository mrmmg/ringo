import { defineStore } from "pinia";
import { computed, ref, watch } from "vue";
import { i18n } from "@/i18n";
import { ipc, type BackendSettings } from "@/ipc";
import type { Locale } from "@/lib/format";

export type ThemeMode = "light" | "dark" | "system";

function read(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}
function write(key: string, v: string) {
  try {
    localStorage.setItem(key, v);
  } catch {
    /* storage unavailable */
  }
}

export function applyTheme(mode: ThemeMode) {
  const dark = mode === "dark" || (mode === "system" && matchMedia("(prefers-color-scheme: dark)").matches);
  document.documentElement.dataset.theme = dark ? "dark" : "light";
}

export function applyLocale(l: Locale) {
  document.documentElement.lang = l;
  document.documentElement.dir = l === "fa" ? "rtl" : "ltr";
}

export const useSettings = defineStore("settings", () => {
  const locale = ref<Locale>(read("locale") === "en" ? "en" : "fa");
  const theme = ref<ThemeMode>((["light", "dark", "system"].includes(read("theme") ?? "") ? read("theme") : "system") as ThemeMode);
  const timeZone = ref("");
  const noiseSuppression = ref(true);
  const agc = ref(false);
  const dnd = ref(false);
  const dndCode = ref<486 | 603>(486);
  const closeToTray = ref(true);
  const missedNotify = ref(true);
  const autostart = ref(false);
  const startMinimized = ref(false);
  const callWaiting = ref(true);
  const autoAnswer = ref(0);
  const confirmHangup = ref(false);
  const localDtmf = ref(true);
  const popup = ref(true);
  const ringVolume = ref(80);
  const inputDevice = ref("");
  const outputDevice = ref("");
  const ringDevice = ref("");
  const ringtoneId = ref("classic");
  const forwarding = ref<BackendSettings["forwarding"]>({ mode: "off", target: "", seconds: 20 });
  const network = ref<BackendSettings["network"]>({ sipPort: 0, rtpMin: 10000, rtpMax: 20000, stun: "", keepalive: 25, dscp: 0 });
  const checkUpdates = ref(true);
  const logLevel = ref<BackendSettings["logLevel"]>("info");
  const syncSources = ref<BackendSettings["syncSources"]>([]);
  const loaded = ref(false);
  const saveError = ref("");

  const isRtl = computed(() => locale.value === "fa");

  watch(
    locale,
    (l) => {
      i18n.global.locale.value = l;
      applyLocale(l);
      write("locale", l);
    },
    { immediate: true },
  );
  watch(
    theme,
    (t) => {
      applyTheme(t);
      write("theme", t);
    },
    { immediate: true },
  );
  matchMedia("(prefers-color-scheme: dark)").addEventListener("change", () => {
    if (theme.value === "system") applyTheme("system");
  });

  function snapshot(): BackendSettings {
    return {
      inputDevice: inputDevice.value, outputDevice: outputDevice.value, ringDevice: ringDevice.value,
      timeZone: timeZone.value, noiseSuppression: noiseSuppression.value, agc: agc.value,
      ringtoneId: ringtoneId.value, ringVolume: ringVolume.value, dnd: dnd.value, dndCode: dndCode.value,
      closeToTray: closeToTray.value, missedNotify: missedNotify.value, autostart: autostart.value,
      startMinimized: startMinimized.value, callWaiting: callWaiting.value, autoAnswer: autoAnswer.value, confirmHangup: confirmHangup.value,
      localDtmf: localDtmf.value, popup: popup.value, forwarding: forwarding.value, network: network.value,
      checkUpdates: checkUpdates.value, logLevel: logLevel.value, syncSources: syncSources.value,
    };
  }
  function adopt(b: BackendSettings) {
    inputDevice.value = b.inputDevice ?? "";
    timeZone.value = b.timeZone ?? "";
    noiseSuppression.value = b.noiseSuppression ?? true;
    agc.value = !!b.agc;
    outputDevice.value = b.outputDevice ?? "";
    ringDevice.value = b.ringDevice ?? "";
    ringtoneId.value = b.ringtoneId || "classic";
    ringVolume.value = b.ringVolume ?? 80;
    dnd.value = !!b.dnd;
    dndCode.value = b.dndCode === 603 ? 603 : 486;
    closeToTray.value = !!b.closeToTray;
    missedNotify.value = !!b.missedNotify;
    autostart.value = !!b.autostart;
    startMinimized.value = !!b.startMinimized;
    callWaiting.value = !!b.callWaiting;
    autoAnswer.value = b.autoAnswer ?? 0;
    confirmHangup.value = !!b.confirmHangup;
    localDtmf.value = !!b.localDtmf;
    popup.value = !!b.popup;
    forwarding.value = b.forwarding;
    network.value = b.network;
    checkUpdates.value = b.checkUpdates ?? true;
    logLevel.value = b.logLevel;
    syncSources.value = b.syncSources ?? [];
  }

  // Load from the backend once, then write back (debounced) on every change.
  let readOnly = false;
  // readOnly: the incoming popup reads settings but never writes them back.
  async function boot(ro = false) {
    readOnly = ro;
    const b = await ipc.settings.get();
    if (b) adopt(b);
    loaded.value = true;
    if (!ro) ipc.onSettingsChanged((on) => (dnd.value = on)); // tray "Do not disturb" toggle
  }
  let timer: ReturnType<typeof setTimeout> | undefined;
  watch(
    [inputDevice, outputDevice, ringDevice, ringtoneId, ringVolume, timeZone, noiseSuppression, agc, dnd, dndCode, closeToTray, missedNotify, autostart,
      startMinimized, callWaiting, autoAnswer, confirmHangup, localDtmf, popup, forwarding, network, checkUpdates, logLevel, syncSources],
    () => {
      if (!loaded.value || !ipc.inWails || readOnly) return;
      clearTimeout(timer);
      timer = setTimeout(async () => {
        try {
          saveError.value = "";
          const back = await ipc.settings.save(snapshot());
          if (back) syncSources.value = back.syncSources; // pick up masked secrets
        } catch (e) {
          saveError.value = String((e as Error)?.message ?? e);
        }
      }, 400);
    },
    { deep: true },
  );
  async function resetAll() {
    const b = await ipc.settings.reset();
    if (b) adopt(b);
  }

  return { boot, resetAll, loaded, saveError, inputDevice, outputDevice, ringDevice, ringtoneId, timeZone, noiseSuppression, agc, forwarding, network, checkUpdates, logLevel, syncSources, autoAnswer, locale, theme, dnd, dndCode, closeToTray, missedNotify, autostart, startMinimized, callWaiting, confirmHangup, localDtmf, popup, ringVolume, isRtl };
});
