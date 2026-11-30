import { defineStore } from "pinia";
import { computed, ref } from "vue";
import { ipc, type CallInfo } from "@/ipc";
import { useHistory } from "./history";
import { useSettings } from "./settings";

export const useCalls = defineStore("calls", () => {
  const calls = ref<CallInfo[]>([]);
  const missedCount = ref(0);
  const history = useHistory();
  const settings = useSettings();

  // An outgoing call that failed (busy, unavailable...) stays on the call screen briefly
  // so the user sees why, instead of being thrown back to the dialer.
  const failedCall = ref<CallInfo>();
  let failTimer: ReturnType<typeof setTimeout> | undefined;
  function showFailure(c: CallInfo) {
    failedCall.value = c;
    clearTimeout(failTimer);
    failTimer = setTimeout(() => (failedCall.value = undefined), 4000);
  }

  const incoming = computed(() => calls.value.filter((c) => c.state === "ringing_in"));
  /** Foreground call: the active one, else the newest non-ringing call. */
  const current = computed(
    () =>
      calls.value.find((c) => c.state === "active") ??
      [...calls.value].reverse().find((c) => c.state !== "ringing_in" && c.state !== "ended") ??
      failedCall.value,
  );
  const held = computed(() => calls.value.filter((c) => c.state === "held" && c.id !== current.value?.id));

  function upsert(c: CallInfo) {
    const i = calls.value.findIndex((x) => x.id === c.id);
    if (i >= 0) calls.value[i] = c;
    else {
      calls.value.push(c);
      if (c.state === "ringing_in" && settings.dnd) void ipc.calls.reject(c.id, settings.dndCode);
    }
  }

  /** record=false for the incoming popup window: only the main window writes history. */
  function start(record = true) {
    void ipc.calls.list().then((l) => (calls.value = l));
    const offState = ipc.onCallState(upsert);
    const offEnd = ipc.onCallEnded((c) => {
      calls.value = calls.value.filter((x) => x.id !== c.id);
      if (record && c.direction === "out" && !c.answeredAt && (c.endCode ?? 0) >= 300 && c.endCode !== 487) showFailure(c);
      if (!record) return;
      history.record(c);
      if (c.result === "missed") missedCount.value++;
    });
    return () => {
      offState();
      offEnd();
    };
  }

  const dial = (target: string) => ipc.calls.dial(target);

  /** Starts a call; on failure keeps a readable error (shown as a banner) and returns false. */
  const lastError = ref("");
  let errTimer: ReturnType<typeof setTimeout> | undefined;
  async function placeCall(target: string): Promise<boolean> {
    lastError.value = "";
    try {
      await ipc.calls.dial(target);
      return true;
    } catch (e) {
      lastError.value = String((e as Error)?.message ?? e);
      clearTimeout(errTimer);
      errTimer = setTimeout(() => (lastError.value = ""), 8000);
      return false;
    }
  }
  const answer = (id: string) => ipc.calls.answer(id);
  const reject = (id: string, code = 603) => ipc.calls.reject(id, code);
  const hangup = (id: string) => ipc.calls.hangup(id);
  const hold = (id: string, on: boolean) => ipc.calls.hold(id, on);
  const mute = (id: string, on: boolean) => ipc.calls.mute(id, on);

  return { calls, incoming, current, held, missedCount, lastError, placeCall, start, dial, answer, reject, hangup, hold, mute };
});
