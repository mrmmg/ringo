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
  const FAIL_SECONDS = 10;
  const failUntil = ref(0);
  let failTimer: ReturnType<typeof setTimeout> | undefined;
  function showFailure(c: CallInfo) {
    failedCall.value = c;
    failUntil.value = Date.now() + FAIL_SECONDS * 1000;
    clearTimeout(failTimer);
    failTimer = setTimeout(() => (failedCall.value = undefined), FAIL_SECONDS * 1000);
  }

  function dismissFailure() {
    clearTimeout(failTimer);
    failedCall.value = undefined;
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

  // Ids that already ended: a late "dialing" snapshot (Dial emits it after the engine may have
  // closed a fast-failing call) must not resurrect them as a ghost call.
  const endedIds = new Set<string>();
  function upsert(c: CallInfo) {
    if (endedIds.has(c.id)) return;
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
      endedIds.add(c.id);
      calls.value = calls.value.filter((x) => x.id !== c.id);
      if (record && c.direction === "out" && !c.answeredAt && ((c.endCode ?? 0) >= 300 || !c.endCode) && c.endCode !== 487) showFailure(c);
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

  return { failUntil, dismissFailure, calls, incoming, current, held, missedCount, lastError, placeCall, start, dial, answer, reject, hangup, hold, mute };
});
