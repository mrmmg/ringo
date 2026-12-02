import { beforeEach, describe, expect, it, vi } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import { createPinia, setActivePinia } from "pinia";
import { createRouter, createMemoryHistory } from "vue-router";
import type { CallInfo } from "@/ipc";

const h = vi.hoisted(() => ({ state: new Set<(c: CallInfo) => void>(), ended: new Set<(c: CallInfo) => void>() }));
vi.mock("@/ipc", () => ({
  ipc: {
    calls: { list: async () => [], reject: async () => {} },
    onCallState: (f: (c: CallInfo) => void) => (h.state.add(f), () => h.state.delete(f)),
    onCallEnded: (f: (c: CallInfo) => void) => (h.ended.add(f), () => h.ended.delete(f)),
    audio: { keyTone: async () => {} },
  },
}));
vi.mock("@/stores/history", () => ({ useHistory: () => ({ record() {} }) }));
vi.mock("@/stores/contacts", () => ({ useContacts: () => ({ lookup: () => undefined }) }));
vi.mock("@/stores/settings", () => ({ useSettings: () => ({ dnd: false, dndCode: 486, locale: "en", confirmHangup: false, localDtmf: false }) }));

import { i18n } from "@/i18n";
import { useCalls } from "@/stores/calls";
import CallView from "./CallView.vue";

const out: CallInfo = { id: "c1", account: "a", direction: "out", remote: "300", state: "dialing", muted: false, startedAt: new Date().toISOString() };

describe.each([486, 503])("back to home after a %i", (code) => {
  beforeEach(() => setActivePinia(createPinia()));
  it("leaves the call screen on click", async () => {
    const router = createRouter({ history: createMemoryHistory(), routes: [{ path: "/", component: { template: "<div/>" } }, { path: "/call", component: CallView }] });
    await router.push("/call");
    const calls = useCalls();
    calls.start(true);
    h.state.forEach((f) => f(out));
    h.ended.forEach((f) => f({ ...out, state: "ended", result: "failed", endCode: code, endReason: "x" }));
    const w = mount(CallView, { global: { plugins: [i18n, router] } });
    await flushPromises();
    const btn = w.findAll("button").find((b) => b.text().length && b.attributes("class")?.includes("border-border-strong"));
    expect(btn, "back button rendered").toBeTruthy();
    await btn!.trigger("click");
    await flushPromises();
    expect(router.currentRoute.value.path).toBe("/");
    expect(calls.current).toBeUndefined();
  });
});
