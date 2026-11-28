import { beforeEach, describe, expect, it } from "vitest";
import { flushPromises, mount } from "@vue/test-utils";
import { createPinia, setActivePinia } from "pinia";
import { createMemoryHistory, createRouter } from "vue-router";
import { i18n } from "@/i18n";
import { blankAccount, useAccounts } from "@/stores/accounts";
import AccountSwitcher from "./AccountSwitcher.vue";

// jsdom has no matchMedia; the settings store reads it for the theme.
if (!window.matchMedia) {
  window.matchMedia = ((q: string) => ({ matches: false, media: q, addEventListener() {}, removeEventListener() {}, addListener() {}, removeListener() {}, onchange: null, dispatchEvent: () => false })) as never;
}

async function setup(count: number) {
  const pinia = createPinia();
  setActivePinia(pinia);
  const accounts = useAccounts();
  accounts.items.push({ ...blankAccount(), id: "a1", username: "300", displayName: "Support", domain: "pbx" });
  if (count > 1) accounts.items.push({ ...blankAccount(), id: "a2", username: "301", displayName: "Sales", domain: "pbx" });
  accounts.activeId = "a1";
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: "/", component: { template: "<div/>" } }, { path: "/settings/accounts", component: { template: "<div/>" } }],
  });
  await router.push("/");
  await router.isReady();
  const w = mount(AccountSwitcher, { global: { plugins: [pinia, router, i18n] }, attachTo: document.body });
  await flushPromises();
  return { w, accounts };
}

describe("AccountSwitcher", () => {
  beforeEach(() => {
    document.body.innerHTML = "";
    localStorage.clear();
  });

  it("a single account links to settings instead of offering a picker", async () => {
    const { w } = await setup(1);
    expect(w.find("button[aria-haspopup='listbox']").exists()).toBe(false);
    expect(w.find("a[href='/settings/accounts']").exists()).toBe(true);
    w.unmount();
  });

  it("shows the extension in ASCII even in the Persian locale", async () => {
    const { w } = await setup(2);
    expect(w.text()).toContain("300");
    expect(w.text()).not.toContain("۳۰۰");
    w.unmount();
  });

  it("lists every account and switches the active one", async () => {
    const { w, accounts } = await setup(2);
    await w.find("button[aria-haspopup='listbox']").trigger("click");
    const options = w.findAll("[role=option]");
    expect(options).toHaveLength(2);
    expect(options[0].attributes("aria-selected")).toBe("true");
    await options[1].trigger("click");
    await flushPromises();
    expect(accounts.activeId).toBe("a2");
    expect(w.find("[role=listbox]").exists()).toBe(false); // closes after picking
    w.unmount();
  });

  it("closes the picker on Escape", async () => {
    const { w } = await setup(2);
    await w.find("button[aria-haspopup='listbox']").trigger("click");
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" }));
    await flushPromises();
    expect(w.find("[role=listbox]").exists()).toBe(false);
    w.unmount();
  });
});
