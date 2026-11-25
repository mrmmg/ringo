import { defineStore } from "pinia";
import { ref } from "vue";
import { ipc } from "@/ipc";
import { previewCsv } from "@/lib/csv";
import { useContacts } from "./contacts";
import { useSettings } from "./settings";

export interface SyncResult {
  added: number;
  skipped: number;
  invalid: number;
}

export const useSync = defineStore("sync", () => {
  const busy = ref<string>("");
  const results = ref<Record<string, SyncResult | { error: string }>>({});

  /** Add-only: new contacts are appended, existing ones are never changed or deleted (T-073). */
  async function run(id: string): Promise<void> {
    if (busy.value) return;
    busy.value = id;
    // Stamp the frontend copy too, otherwise the scheduler keeps seeing the old time and re-syncs every tick.
    const stamp = () => {
      const src = useSettings().syncSources.find((x) => x.id === id);
      if (src) src.lastSynced = new Date().toISOString();
    };
    try {
      const text = await ipc.sync.fetch(id);
      const contacts = useContacts();
      const p = previewCsv(text, contacts.items);
      p.toAdd.forEach((r) => contacts.create(r.contact));
      results.value[id] = { added: p.toAdd.length, skipped: p.duplicates.length, invalid: p.invalid.length };
    } catch (e) {
      results.value[id] = { error: String((e as Error)?.message ?? e) };
    } finally {
      stamp();
      busy.value = "";
    }
  }

  // One-minute tick; each source runs when its interval has elapsed.
  let timer: ReturnType<typeof setInterval> | undefined;
  function startScheduler() {
    if (timer || !ipc.inWails) return;
    timer = setInterval(() => {
      const s = useSettings();
      for (const src of s.syncSources) {
        if (!src.intervalMin) continue;
        const last = src.lastSynced ? Date.parse(src.lastSynced) : 0;
        if (Date.now() - last >= src.intervalMin * 60_000) {
          void run(src.id);
          break; // one source per tick keeps load predictable
        }
      }
    }, 60_000);
  }

  return { busy, results, run, startScheduler };
});
