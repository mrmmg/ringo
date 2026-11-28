import { defineStore } from "pinia";
import { ref, watch } from "vue";
import { load, save } from "@/lib/storage";
import { ipc } from "@/ipc";
import type { CallInfo, CallResult } from "@/ipc";

export interface HistoryEntry {
  id: string;
  direction: "in" | "out";
  remote: string;
  /** Caller name from the provider/PBX (contacts take precedence over it). */
  remoteName?: string;
  startedAt: string;
  durationS: number;
  result: CallResult;
}

export const useHistory = defineStore("history", () => {
  const items = ref<HistoryEntry[]>(ipc.inWails ? [] : load<HistoryEntry[]>("history", []));
  let ready = !ipc.inWails;
  let timer: ReturnType<typeof setTimeout> | undefined;
  watch(
    items,
    (v) => {
      const keep = v.slice(0, 500);
      if (!ipc.inWails) return save("history", keep);
      if (!ready) return;
      clearTimeout(timer);
      timer = setTimeout(() => void ipc.store.save("history", keep).catch(() => {}), 300);
    },
    { deep: true },
  );
  async function boot() {
    if (!ipc.inWails) return;
    try {
      const saved = (await ipc.store.load<HistoryEntry>("history")) ?? [];
      // calls that ended while loading are already in items: keep them in front
      items.value = [...items.value, ...saved];
    } finally {
      ready = true;
    }
  }

  function record(c: CallInfo) {
    const start = new Date(c.startedAt).getTime();
    const answered = c.answeredAt ? new Date(c.answeredAt).getTime() : 0;
    items.value.unshift({
      id: c.id + "-" + start,
      direction: c.direction,
      remote: c.remote,
      remoteName: c.remoteName,
      startedAt: c.startedAt,
      durationS: answered ? Math.round((Date.now() - answered) / 1000) : 0,
      result: c.result ?? "failed",
    });
  }
  function remove(id: string) {
    items.value = items.value.filter((e) => e.id !== id);
  }
  function clear() {
    items.value = [];
  }
  return { boot, items, record, remove, clear };
});
