import { defineStore } from "pinia";
import { computed, ref, watch } from "vue";
import { load, save } from "@/lib/storage";
import { ipc } from "@/ipc";

export type Transport = "udp" | "tcp" | "tls";
export type RegState = "registering" | "ok" | "failed" | "disabled";

export interface Account {
  id: string;
  displayName: string;
  username: string;
  authUsername: string;
  domain: string;
  port: number;
  transport: Transport;
  outboundProxy: string;
  regExpiry: number;
  keepalive: number;
  stunServer: string;
  srtp: boolean;
  codecs: string[];
  dtmfMode: "rfc2833" | "info";
  enabled: boolean;
}

export const DEFAULT_CODECS = ["opus", "G722", "PCMU", "PCMA"];

export function blankAccount(): Account {
  return {
    id: "",
    displayName: "",
    username: "",
    authUsername: "",
    domain: "",
    port: 5060,
    transport: "udp",
    outboundProxy: "",
    regExpiry: 300,
    keepalive: 25,
    stunServer: "",
    srtp: false,
    codecs: [...DEFAULT_CODECS],
    dtmfMode: "rfc2833",
    enabled: true,
  };
}

// Passwords are intentionally never stored here; the Go backend keeps them in the OS keyring.
export const useAccounts = defineStore("accounts", () => {
  const items = ref<Account[]>(ipc.inWails ? [] : load<Account[]>("accounts", []));
  const activeId = ref<string>(ipc.inWails ? "" : load<string>("activeAccount", ""));
  const state = ref<Record<string, { s: RegState; reason?: string; at?: string }>>({});
  watch(items, (v) => !ipc.inWails && save("accounts", v), { deep: true });
  watch(activeId, (v) => !ipc.inWails && save("activeAccount", v));

  const active = computed(() => items.value.find((a) => a.id === activeId.value) ?? items.value.find((a) => a.enabled));
  const activeState = computed(() => (active.value ? state.value[active.value.id]?.s ?? "registering" : undefined));

  // Real backend (Wails): accounts live in Go, passwords in the OS keyring.
  // Plain vite / tests: the old in-browser simulator keeps working.
  function simRegister(a: Account, password: string) {
    if (!a.enabled) {
      state.value[a.id] = { s: "disabled" };
      return;
    }
    state.value[a.id] = { s: "registering" };
    setTimeout(() => {
      state.value[a.id] =
        password === "wrong" ? { s: "failed", reason: "403 Forbidden" } : { s: "ok", at: new Date().toISOString() };
    }, 600);
  }

  const lastError = ref("");

  async function create(a: Account, password: string): Promise<Account | undefined> {
    lastError.value = "";
    if (!ipc.inWails) {
      const full = { ...a, id: crypto.randomUUID() };
      items.value.push(full);
      if (!activeId.value) activeId.value = full.id;
      simRegister(full, password);
      return full;
    }
    try {
      const saved = (await ipc.accounts.save({ ...a, id: "" }, password)) as Account;
      await refresh();
      return saved;
    } catch (e) {
      lastError.value = String((e as Error)?.message ?? e);
    }
  }
  async function update(a: Account, password: string) {
    lastError.value = "";
    if (!ipc.inWails) {
      const i = items.value.findIndex((x) => x.id === a.id);
      if (i >= 0) items.value[i] = a;
      simRegister(a, password);
      return;
    }
    try {
      await ipc.accounts.save(a, password);
      await refresh();
    } catch (e) {
      lastError.value = String((e as Error)?.message ?? e);
    }
  }
  async function remove(id: string) {
    if (ipc.inWails) {
      await ipc.accounts.remove(id);
      await refresh();
      return;
    }
    items.value = items.value.filter((a) => a.id !== id);
    delete state.value[id];
    if (activeId.value === id) activeId.value = items.value[0]?.id ?? "";
  }
  async function setActive(id: string) {
    activeId.value = id;
    if (ipc.inWails) await ipc.accounts.setActive(id).catch(() => {});
  }
  async function refresh() {
    items.value = ((await ipc.accounts.list()) as Account[] | null) ?? [];
    activeId.value = (await ipc.accounts.active()) ?? "";
    const st = (await ipc.accounts.statuses()) ?? {};
    for (const [id, v] of Object.entries(st)) state.value[id] = { s: v.state, reason: v.reason, at: v.at };
  }
  async function boot() {
    if (!ipc.inWails) {
      items.value.forEach((a) => simRegister(a, ""));
      return;
    }
    ipc.accounts.onRegistration((r) => {
      state.value[r.account] = { s: r.state, reason: r.reason, at: r.at };
    });
    await refresh();
  }

  return { items, active, activeId, activeState, state, lastError, create, update, remove, setActive, boot };
});
