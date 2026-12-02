import { beforeEach, describe, expect, it, vi } from "vitest";
import { createPinia, setActivePinia } from "pinia";
import type { CallInfo } from "@/ipc";

// The store only needs the two event hooks; the real ipc starts a Wails runtime that fetches.
const h = vi.hoisted(() => ({ state: new Set<(c: CallInfo) => void>(), ended: new Set<(c: CallInfo) => void>() }));
vi.mock("@/ipc", () => ({
  ipc: {
    calls: { list: async () => [], reject: async () => {}, dial: async () => ({}) },
    onCallState: (f: (c: CallInfo) => void) => (h.state.add(f), () => h.state.delete(f)),
    onCallEnded: (f: (c: CallInfo) => void) => (h.ended.add(f), () => h.ended.delete(f)),
  },
}));
vi.mock("./history", () => ({ useHistory: () => ({ record() {} }) }));
vi.mock("./settings", () => ({ useSettings: () => ({ dnd: false, dndCode: 486, locale: "en" }) }));

import { useCalls } from "./calls";

const out: CallInfo = { id: "c1", account: "a", direction: "out", remote: "300", state: "dialing", muted: false, startedAt: new Date().toISOString() };
const emit = (set: Set<(c: CallInfo) => void>, c: CallInfo) => set.forEach((f) => f(c));

describe("failed outgoing call", () => {
  beforeEach(() => setActivePinia(createPinia()));

  it.each([486, 503])("is shown for %i, and dismissFailure clears it", (code) => {
    const calls = useCalls();
    const stop = calls.start(true);
    emit(h.state, out);
    expect(calls.current?.id).toBe("c1");
    emit(h.ended, { ...out, state: "ended", result: "failed", endCode: code });
    expect(calls.current?.state).toBe("ended");
    calls.dismissFailure();
    expect(calls.current).toBeUndefined();
    stop();
  });

  it("does not resurrect a call from a late dialing snapshot", () => {
    const calls = useCalls();
    const stop = calls.start(true);
    emit(h.ended, { ...out, state: "ended", result: "failed", endCode: 486 });
    emit(h.state, out);
    calls.dismissFailure();
    expect(calls.current).toBeUndefined();
    stop();
  });
});
