// The only module that talks to the Wails runtime (decision D10).
// Outside Wails (plain `vite`, tests) it falls back to a tiny in-browser simulator.
import { Browser, Events, Window } from "@wailsio/runtime";
import * as Calls from "../../bindings/github.com/example/softphone/callservice";
import * as Accts from "../../bindings/github.com/example/softphone/accountservice";
import * as SettingsSvc from "../../bindings/github.com/example/softphone/settingsservice";
import * as AudioSvc from "../../bindings/github.com/example/softphone/audioservice";
import * as SyncSvc from "../../bindings/github.com/example/softphone/syncservice";
import * as StoreSvc from "../../bindings/github.com/example/softphone/storeservice";
import * as AppSvc from "../../bindings/github.com/example/softphone/appservice";
import * as UpdateSvc from "../../bindings/github.com/example/softphone/updateservice";
import type { CallInfo } from "./types";

export type { CallInfo, CallState, CallResult } from "./types";

const inWails = typeof window !== "undefined" && "_wails" in window;

type Handler = (c: CallInfo) => void;
const local = { state: new Set<Handler>(), ended: new Set<Handler>(), calls: new Map<string, CallInfo>(), seq: 0 };

function emitLocal(set: Set<Handler>, c: CallInfo) {
  set.forEach((h) => h({ ...c }));
}

function setLocal(c: CallInfo) {
  local.calls.set(c.id, c);
  emitLocal(local.state, c);
}

function endLocal(id: string, result: CallInfo["result"], code: number) {
  const c = local.calls.get(id);
  if (!c) return;
  c.state = "ended";
  c.result = result;
  c.endCode = code;
  local.calls.delete(id);
  emitLocal(local.ended, c);
}

const sim = {
  async dial(target: string): Promise<CallInfo> {
    const id = `sim-${++local.seq}`;
    const c: CallInfo = { id, account: "acc-1", direction: "out", remote: target, state: "dialing", muted: false, startedAt: new Date().toISOString() };
    setLocal(c);
    setTimeout(() => local.calls.has(id) && setLocal({ ...c, state: "ringing_out" }), 400);
    setTimeout(() => {
      const cur = local.calls.get(id);
      if (cur) setLocal({ ...cur, state: "active", answeredAt: new Date().toISOString() });
    }, 1600);
    return c;
  },
  async answer(id: string) {
    const c = local.calls.get(id);
    if (!c) return;
    local.calls.forEach((o) => o.state === "active" && o.id !== id && setLocal({ ...o, state: "held" }));
    setLocal({ ...c, state: "active", answeredAt: new Date().toISOString() });
  },
  async reject(id: string, code: number) {
    endLocal(id, "rejected", code);
  },
  async hangup(id: string) {
    const c = local.calls.get(id);
    endLocal(id, c?.answeredAt ? "answered" : c?.direction === "in" ? "missed" : "failed", 200);
  },
  async hold(id: string, on: boolean) {
    const c = local.calls.get(id);
    if (c) setLocal({ ...c, state: on ? "held" : "active" });
  },
  async mute(id: string, on: boolean) {
    const c = local.calls.get(id);
    if (c) setLocal({ ...c, muted: on });
  },
  async incoming(from: string) {
    const id = `sim-${++local.seq}`;
    setLocal({ id, account: "acc-1", direction: "in", remote: from, state: "ringing_in", muted: false, startedAt: new Date().toISOString() });
  },
};

export interface RegStatus {
  account: string;
  state: "registering" | "ok" | "failed" | "disabled";
  reason?: string;
  at?: string;
}

export interface SyncSource {
  id: string;
  url: string;
  intervalMin: number;
  auth: "none" | "bearer" | "basic";
  secret: string;
  lastSynced: string;
  lastStatus: string;
}
export interface BackendSettings {
  inputDevice: string;
  timeZone: string;
  noiseSuppression: boolean;
  agc: boolean;
  outputDevice: string;
  ringDevice: string;
  ringtoneId: string;
  ringVolume: number;
  dnd: boolean;
  dndCode: number;
  closeToTray: boolean;
  missedNotify: boolean;
  autostart: boolean;
  startMinimized: boolean;
  callWaiting: boolean;
  autoAnswer: number;
  confirmHangup: boolean;
  localDtmf: boolean;
  popup: boolean;
  forwarding: { mode: "off" | "always" | "busy" | "no_answer"; target: string; seconds: number };
  network: { sipPort: number; rtpMin: number; rtpMax: number; stun: string; keepalive: number; dscp: number };
  checkUpdates: boolean;
  logLevel: "debug" | "info" | "warn" | "error";
  syncSources: SyncSource[];
}
export interface AudioDevice {
  id: string;
  name: string;
  isDefault: boolean;
  input: boolean;
}
export interface Ringtone {
  id: string;
  name: string;
  builtin: boolean;
}
export interface UpdateInfo {
  current: string;
  latest: string;
  available: boolean;
  url: string;
  downloadUrl: string;
  error: string;
}
export interface AboutInfo {
  version: string;
  go: string;
  os: string;
  libraries: string[];
}

// Outside Wails (plain vite, tests) these use small in-memory fakes so the screens stay usable.
const fake = {
  devices: [
    { id: "in-1", name: "Built-in microphone", isDefault: true, input: true },
    { id: "out-1", name: "Built-in speaker", isDefault: true, input: false },
  ] as AudioDevice[],
  tones: [
    { id: "classic", name: "Classic", builtin: true },
    { id: "digital", name: "Digital", builtin: true },
    { id: "soft", name: "Soft", builtin: true },
    { id: "pulse", name: "Pulse", builtin: true },
    { id: "chime", name: "Chime", builtin: true },
  ] as Ringtone[],
};

export const ipc = {
  inWails,
  app: {
    showMain: async () => {
      if (inWails) await AppSvc.ShowMain();
    },
    clearMissed: async () => {
      if (inWails) await AppSvc.ClearMissed();
    },
    /** Closes the window this code runs in (the incoming popup). */
    closeSelf: () => {
      if (inWails) void Window.Close();
    },
  },
  update: {
    check: async (): Promise<UpdateInfo> =>
      inWails ? ((await UpdateSvc.Check()) as unknown as UpdateInfo) : { current: "dev", latest: "dev", available: false, url: "", downloadUrl: "", error: "development build" },
    open: async (url: string) => {
      if (inWails) await Browser.OpenURL(url);
      else window.open(url, "_blank", "noopener");
    },
  },
  onSettingsChanged(h: (dnd: boolean) => void): () => void {
    if (!inWails) return () => {};
    return Events.On("settings:changed", (e) => h(!!e.data));
  },
  settings: {
    get: async (): Promise<BackendSettings | null> => (inWails ? ((await SettingsSvc.Get()) as unknown as BackendSettings) : null),
    save: async (s: BackendSettings): Promise<BackendSettings | null> => (inWails ? ((await SettingsSvc.Save(s as never)) as unknown as BackendSettings) : s),
    reset: async (): Promise<BackendSettings | null> => (inWails ? ((await SettingsSvc.Reset()) as unknown as BackendSettings) : null),
    about: async (): Promise<AboutInfo> =>
      inWails ? ((await SettingsSvc.About()) as unknown as AboutInfo) : { version: "dev", go: "-", os: "browser", libraries: ["Vue, Pinia, Tailwind CSS (MIT)"] },
    openLogs: async () => {
      if (inWails) await SettingsSvc.OpenLogs();
    },
    exportDiagnostics: async (): Promise<string> => (inWails ? await SettingsSvc.ExportDiagnostics() : ""),
  },
  audio: {
    devices: async (): Promise<AudioDevice[]> => (inWails ? (((await AudioSvc.Devices()) as unknown as AudioDevice[]) ?? []) : fake.devices),
    micLevel: async (id: string): Promise<number> => (inWails ? await AudioSvc.MicLevel(id) : 40),
    ringtones: async (): Promise<Ringtone[]> => (inWails ? (((await AudioSvc.Ringtones()) as unknown as Ringtone[]) ?? []) : fake.tones),
    preview: async (id: string) => {
      if (inWails) await AudioSvc.Preview(id);
    },
    stopRinging: async () => {
      if (inWails) await AudioSvc.StopRinging();
    },
    keyTone: async (digit: string) => {
      if (inWails) await AudioSvc.KeyTone(digit).catch(() => {});
    },
    stopPreview: async () => {
      if (inWails) await AudioSvc.StopPreview();
    },
    addRingtone: async (name: string, b64: string): Promise<Ringtone | null> => (inWails ? ((await AudioSvc.AddRingtone(name, b64)) as unknown as Ringtone) : null),
    removeRingtone: async (id: string) => {
      if (inWails) await AudioSvc.RemoveRingtone(id);
    },
  },
  /** Contacts/history persistence. Outside Wails the stores keep using localStorage. */
  store: {
    load: async <T>(name: "contacts" | "history"): Promise<T[] | null> =>
      inWails ? (JSON.parse(await StoreSvc.Load(name)) as T[]) : null,
    save: async (name: "contacts" | "history", data: unknown[]) => {
      if (inWails) await StoreSvc.Save(name, JSON.stringify(data));
    },
  },
  sync: {
    fetch: async (id: string): Promise<string> => (inWails ? await SyncSvc.Fetch(id) : ""),
  },
  /** "sip" = real engine, "mock" = simulator (SOFTPHONE_MOCK=1 or plain vite). */
  mode: async (): Promise<"sip" | "mock"> => (inWails ? ((await Calls.Mode()) as "sip" | "mock") : "mock"),
  accounts: {
    list: async (): Promise<unknown[]> => (inWails ? ((await Accts.List()) as unknown[]) : []),
    active: async (): Promise<string> => (inWails ? await Accts.Active() : ""),
    statuses: async (): Promise<Record<string, RegStatus>> => (inWails ? ((await Accts.Statuses()) as Record<string, RegStatus>) : {}),
    save: async (a: unknown, password: string): Promise<unknown> => (inWails ? Accts.Save(a as never, password) : a),
    remove: async (id: string) => {
      if (inWails) await Accts.Delete(id);
    },
    setActive: async (id: string) => {
      if (inWails) await Accts.SetActive(id);
    },
    onRegistration(h: (s: RegStatus) => void): () => void {
      if (!inWails) return () => {};
      return Events.On("sip:registration", (e) => h(e.data as unknown as RegStatus));
    },
  },
  calls: {
    list: async (): Promise<CallInfo[]> => (inWails ? ((await Calls.List()) as unknown as CallInfo[]) : [...local.calls.values()]),
    dial: async (target: string): Promise<CallInfo> => (inWails ? ((await Calls.Dial(target)) as unknown as CallInfo) : sim.dial(target)),
    answer: (id: string) => (inWails ? Calls.Answer(id) : sim.answer(id)),
    reject: (id: string, code = 603) => (inWails ? Calls.Reject(id, code) : sim.reject(id, code)),
    hangup: (id: string) => (inWails ? Calls.Hangup(id) : sim.hangup(id)),
    hold: (id: string, on: boolean) => (inWails ? Calls.Hold(id, on) : sim.hold(id, on)),
    mute: (id: string, on: boolean) => (inWails ? Calls.Mute(id, on) : sim.mute(id, on)),
    dtmf: async (id: string, digit: string) => {
      if (inWails) await Calls.DTMF(id, digit);
    },
    transferBlind: async (id: string, target: string) => {
      if (inWails) await Calls.TransferBlind(id, target);
      else await sim.hangup(id);
    },
    simulateIncoming: async (from: string) => (inWails ? Calls.SimulateIncoming(from) : sim.incoming(from)),
  },
  onCallState(h: Handler): () => void {
    if (!inWails) {
      local.state.add(h);
      return () => local.state.delete(h);
    }
    return Events.On("call:state", (e) => h(e.data as unknown as CallInfo));
  },
  onCallEnded(h: Handler): () => void {
    if (!inWails) {
      local.ended.add(h);
      return () => local.ended.delete(h);
    }
    return Events.On("call:ended", (e) => h(e.data as unknown as CallInfo));
  },
};
