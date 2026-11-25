import { beforeEach, describe, expect, it, vi } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import { createPinia, setActivePinia } from "pinia";
import { createRouter, createMemoryHistory } from "vue-router";
import { i18n } from "@/i18n";
import { ipc } from "@/ipc";
import { useAccounts, blankAccount } from "@/stores/accounts";
import { useContacts } from "@/stores/contacts";
import HomeView from "./HomeView.vue";

// jsdom has no matchMedia; the settings store reads it for the theme.
if (!window.matchMedia) {
  window.matchMedia = ((q: string) => ({ matches: false, media: q, addEventListener() {}, removeEventListener() {}, addListener() {}, removeListener() {}, onchange: null, dispatchEvent: () => false })) as never;
}

const key = (code: string, extra: KeyboardEventInit = {}) =>
  window.dispatchEvent(new KeyboardEvent("keydown", { code, key: extra.key ?? "", bubbles: true, ...extra }));

async function setup() {
  const pinia = createPinia();
  setActivePinia(pinia);
  const accounts = useAccounts();
  accounts.items.push({ ...blankAccount(), id: "a1", username: "300", domain: "pbx" });
  const contacts = useContacts();
  contacts.items.push({
    id: "c1", name: "Ali", email: "", notes: "", favorite: true,
    numbers: [{ kind: "extension", value: "201" }, { kind: "mobile", value: "09121234567" }],
  });
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: "/", component: HomeView }, { path: "/call", component: { template: "<div/>" } }] });
  await router.push("/");
  await router.isReady();
  const dial = vi.spyOn(ipc.calls, "dial").mockResolvedValue({} as never);
  const w = mount(HomeView, { global: { plugins: [pinia, router, i18n] }, attachTo: document.body });
  await flushPromises();
  return { w, dial, router };
}

describe("Home keyboard dialing", () => {
  beforeEach(() => {
    document.body.innerHTML = "";
    localStorage.clear();
  });

  it("collects digits from the top row and numpad, then Enter dials", async () => {
    const { w, dial } = await setup();
    key("Digit1", { key: "۱" }); // Persian digit typed on a Persian layout
    key("Numpad2", { key: "2" });
    key("Digit3", { key: "#", shiftKey: true });
    await w.vm.$nextTick();
    expect((w.find("input").element as HTMLInputElement).value).toBe("12#");
    key("Enter", { key: "Enter" });
    await flushPromises();
    expect(dial).toHaveBeenCalledWith("12#");
    w.unmount();
  });

  it("ignores letters and Backspace removes the last key", async () => {
    const { w } = await setup();
    key("KeyA", { key: "a" });
    key("Digit4", { key: "4" });
    key("Digit5", { key: "5" });
    key("Backspace", { key: "Backspace" });
    await w.vm.$nextTick();
    expect((w.find("input").element as HTMLInputElement).value).toBe("4");
    w.unmount();
  });

  it("Ctrl+K focuses the field even with a Persian layout", async () => {
    const { w } = await setup();
    key("KeyK", { key: "ل", ctrlKey: true });
    expect(document.activeElement).toBe(w.find("input").element);
    w.unmount();
  });

  it("a contact with several numbers asks which one; a digit key picks it", async () => {
    const { w, dial } = await setup();
    await w.find("button[aria-label*='Ali']").trigger("click");
    expect(document.querySelector("[role=dialog]")).not.toBeNull();
    key("Digit2", { key: "2" }); // second number = the mobile
    await flushPromises();
    expect(dial).toHaveBeenCalledWith("09121234567");
    expect(document.querySelector("[role=dialog]")).toBeNull();
    w.unmount();
  });

  it("Esc closes the picker without dialing", async () => {
    const { w, dial } = await setup();
    await w.find("button[aria-label*='Ali']").trigger("click");
    key("Escape", { key: "Escape" });
    await flushPromises();
    expect(document.querySelector("[role=dialog]")).toBeNull();
    expect(dial).not.toHaveBeenCalled();
    w.unmount();
  });
});
