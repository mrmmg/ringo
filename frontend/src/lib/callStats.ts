import type { HistoryEntry } from "@/stores/history";
import { normalizeNumber } from "./phone";

/** All history entries for one remote number (matched on the normalized number). */
export function entriesFor(items: HistoryEntry[], remote: string): HistoryEntry[] {
  const n = normalizeNumber(remote);
  return items.filter((e) => (n ? normalizeNumber(e.remote) === n : e.remote === remote));
}

/** Count, answered count, average and total talk time (seconds) for a set of entries. */
export function statsOf(list: HistoryEntry[]) {
  const talked = list.filter((e) => e.durationS > 0);
  const total = talked.reduce((a, e) => a + e.durationS, 0);
  return { count: list.length, answered: talked.length, total, average: talked.length ? Math.round(total / talked.length) : 0 };
}

/** i18n key suffix under `call.` describing how an entry ended. */
export function entryKind(e: HistoryEntry): string {
  if (e.result === "missed") return "missed";
  if (e.result === "rejected") return "rejected";
  if (e.result === "failed") return "failed";
  return e.direction;
}
