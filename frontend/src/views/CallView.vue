<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useCalls } from "@/stores/calls";
import { useContacts } from "@/stores/contacts";
import { useSettings } from "@/stores/settings";
import { digits, formatDuration } from "@/lib/format";
import { ipc, type AudioDevice } from "@/ipc";
import { useNow } from "@/lib/useNow";
import Avatar from "@/components/base/Avatar.vue";
import CallControl from "@/components/base/CallControl.vue";
import DeviceMenu from "@/components/base/DeviceMenu.vue";
import BaseButton from "@/components/base/BaseButton.vue";
import { IconCallEnd, IconHold, IconKeypad, IconMic, IconMicOff, IconSpeaker, IconTransfer } from "@/icons";
import Keypad from "@/components/base/Keypad.vue";
import TextField from "@/components/base/TextField.vue";

const { t } = useI18n();
const router = useRouter();
const calls = useCalls();
const contacts = useContacts();
const settings = useSettings();
const now = useNow();

const call = computed(() => calls.current);
const contact = computed(() => (call.value ? contacts.lookup(call.value.remote) : undefined));
// Local contact, then the name the provider sent with the INVITE, then the number.
const name = computed(() => contact.value?.name ?? call.value?.remoteName ?? call.value?.remote ?? "");
const elapsed = computed(() => {
  const a = call.value?.answeredAt;
  return a ? formatDuration((now.value - new Date(a).getTime()) / 1000, settings.locale) : "";
});
// Known codes get a friendly text; others get a generic text for their class, plus
// the code and the reason phrase the server sent, so the user can see what happened.
function failureText(code: number, reason?: string) {
  const known: Record<number, string> = {
    486: "busy", 600: "busy", 404: "notFound", 604: "notFound", 480: "unavailable", 603: "declined",
  };
  const k = known[code];
  const detail = [code || "", reason].filter(Boolean).join(" ");
  if (k) return `${t(`call.${k}`)}${detail ? ` (${digits(detail, settings.locale)})` : ""}`;
  const cls = code >= 500 && code < 600 ? "server" : code >= 400 && code < 500 ? "request" : code >= 600 && code < 700 ? "global" : "generic";
  return `${t(`call.fail_${cls}`)}${detail ? ` — ${t("call.serverSaid", { detail: digits(detail, settings.locale) })}` : ""}`;
}
const stateText = computed(() => {
  switch (call.value?.state) {
    case "ended":
      return failureText(call.value.endCode ?? 0, call.value.endReason);
    case "dialing": return t("call.dialing");
    case "ringing_out": return t("call.ringing");
    case "held": return t("call.held");
    default: return t("call.established");
  }
});

const secondsLeft = computed(() => Math.max(0, Math.ceil((calls.failUntil - now.value) / 1000)));

function backHome() {
  calls.dismissFailure();
  void router.replace("/");
}

// Switching devices mid-call: the choice is saved as the new default too, like in Jitsi.
const devices = ref<AudioDevice[]>([]);
const deviceError = ref("");
async function loadDevices() {
  try {
    devices.value = await ipc.audio.devices();
  } catch (e) {
    deviceError.value = String((e as Error)?.message ?? e);
  }
}
const deviceOptions = (input: boolean) => [
  { value: "", label: t("settings.audio.systemDefault") },
  ...devices.value.filter((d) => d.input === input).map((d) => ({ value: d.id, label: d.name })),
];
const inputOptions = computed(() => deviceOptions(true));
const outputOptions = computed(() => deviceOptions(false));
function pickDevice(kind: "inputDevice" | "outputDevice", v: string) {
  deviceError.value = "";
  settings[kind] = v;
}

const showPad = ref(false);
const showTransfer = ref(false);
const transferTo = ref("");
const sent = ref("");
const confirming = ref(false);

watch(
  () => call.value,
  (c) => {
    if (!c) router.replace("/");
  },
);

async function toggleHold() {
  if (call.value) await calls.hold(call.value.id, call.value.state !== "held");
}
async function toggleMute() {
  if (call.value) await calls.mute(call.value.id, !call.value.muted);
}
async function press(k: string) {
  if (!call.value) return;
  sent.value += k;
  if (settings.localDtmf) void ipc.audio.keyTone(k);
  await ipc.calls.dtmf(call.value.id, k);
}
async function transfer(target: string) {
  if (!call.value || !target) return;
  await ipc.calls.transferBlind(call.value.id, target);
  showTransfer.value = false;
}
async function end() {
  if (!call.value) return;
  // Optional safety net (settings): ask once before ending a call that is in progress.
  if (settings.confirmHangup && call.value.answeredAt && !confirming.value) {
    confirming.value = true;
    return;
  }
  confirming.value = false;
  await calls.hangup(call.value.id);
}
</script>

<template>
  <div v-if="call" class="flex min-h-0 flex-1 flex-col gap-4 overflow-auto px-4 py-4">
    <section class="flex min-w-0 flex-none flex-col rounded-2xl border border-border bg-surface">
     <div class="m-auto flex w-full flex-col items-center gap-6 px-6 py-7">
      <div class="flex flex-none flex-col items-center gap-2.5">
        <Avatar :name="name" :size="112" />
        <div class="mt-1.5 text-display font-bold">{{ name }}</div>
        <div class="text-[14px] text-text-3"><span dir="ltr">{{ digits(call.remote, settings.locale) }}</span><template v-if="call.state !== 'ended'"> · {{ stateText }}</template></div>
        <div v-if="call.state === 'ended'" role="alert" class="mt-1 max-w-full text-center text-body font-bold text-danger-text">{{ stateText }}</div>
        <div v-if="elapsed" dir="ltr" class="mt-1.5 text-timer font-medium tracking-[2px]">{{ elapsed }}</div>
      </div>

      <div v-if="call.state !== 'ended'" class="flex flex-none gap-3">
        <DeviceMenu
          :icon="call.muted ? IconMicOff : IconMic"
          :label="t('call.mute')"
          :on="call.muted"
          :options="inputOptions"
          :selected="settings.inputDevice"
          :menu-label="t('call.inputDevice')"
          @toggle="toggleMute"
          @open="loadDevices"
          @pick="(v) => pickDevice('inputDevice', v)"
        />
        <DeviceMenu
          :icon="IconSpeaker"
          :label="t('call.speaker')"
          :options="outputOptions"
          :selected="settings.outputDevice"
          :menu-label="t('call.outputDevice')"
          @toggle="loadDevices"
          @open="loadDevices"
          @pick="(v) => pickDevice('outputDevice', v)"
        />
        <div @click="toggleHold"><CallControl :icon="IconHold" :label="t('call.hold')" :on="call.state === 'held'" /></div>
        <div @click="showPad = !showPad"><CallControl :icon="IconKeypad" :label="t('call.keypad')" :on="showPad" /></div>
        <div @click="showTransfer = !showTransfer"><CallControl :icon="IconTransfer" :label="t('call.transfer')" :on="showTransfer" /></div>
      </div>

      <p v-if="deviceError || settings.saveError" role="alert" class="flex-none text-center text-small text-danger-text">{{ deviceError || settings.saveError }}</p>

      <div v-if="showPad" class="w-full max-w-[280px] flex-none">
        <div dir="ltr" class="mb-2 h-7 text-center text-[20px] tracking-[1px]">{{ sent }}</div>
        <Keypad compact @press="press" />
      </div>
      <form v-if="showTransfer" class="flex w-full max-w-[320px] flex-none items-end gap-2" @submit.prevent="transfer(transferTo)">
        <div class="flex-1"><TextField v-model="transferTo" :label="t('call.transferTo')" ltr /></div>
        <BaseButton type="submit">{{ t("call.transferGo") }}</BaseButton>
      </form>

      <div v-if="confirming" class="flex flex-none flex-col items-center gap-3" role="alertdialog" :aria-label="t('call.confirmEnd')">
        <span class="text-body font-semibold">{{ t("call.confirmEnd") }}</span>
        <div class="flex gap-3">
          <BaseButton variant="end-call" @click="end">{{ t("common.yes") }}</BaseButton>
          <BaseButton variant="secondary" @click="confirming = false">{{ t("common.no") }}</BaseButton>
        </div>
      </div>
      <div v-else-if="call.state === 'ended'" class="flex flex-none flex-col items-center gap-3">
        <span class="text-small text-text-3">{{ t("call.closingIn", { n: digits(String(secondsLeft), settings.locale) }) }}</span>
        <BaseButton variant="secondary" @click="backHome">{{ t("call.backHome") }}</BaseButton>
      </div>
      <BaseButton v-else variant="end-call" class="flex-none !shrink-0" @click="end"><IconCallEnd class="h-6 w-6" aria-hidden="true" />{{ t("home.endCall") }}</BaseButton>
     </div>
    </section>

    <aside v-if="call.state !== 'ended'" class="flex w-full flex-none flex-col gap-4">
      <div class="flex flex-col gap-2.5 rounded-lg border border-border bg-surface p-4">
        <div class="text-small font-bold text-text-2">{{ t("call.quickTransfer") }}</div>
        <div class="flex flex-wrap gap-2">
          <button
            v-for="f in contacts.favorites"
            :key="f.id"
            type="button"
            class="h-[38px] rounded-sm border border-border-strong bg-surface px-3.5 text-[13.5px] font-medium"
            @click="transfer(f.numbers[0]?.value ?? '')"
          >
            {{ f.name }} · <span dir="ltr">{{ digits(f.numbers[0]?.value ?? "", settings.locale) }}</span>
          </button>
        </div>
      </div>
      <div class="flex min-h-[140px] flex-col gap-2.5 rounded-lg border border-border bg-surface p-4">
        <label for="note" class="text-small font-bold text-text-2">{{ t("call.note") }}</label>
        <textarea id="note" :placeholder="t('call.notePlaceholder')" class="flex-1 resize-none rounded-md border border-border bg-surface-subtle p-3 text-[14px] leading-[1.8]" />
      </div>
    </aside>
  </div>
</template>
