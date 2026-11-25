import { defineStore } from "pinia";
import { computed, ref, watch } from "vue";
import { load, save } from "@/lib/storage";
import { ipc } from "@/ipc";
import { normalizeNumber } from "@/lib/phone";

export type NumberKind = "extension" | "mobile" | "office" | "other";
export interface ContactNumber {
  kind: NumberKind;
  value: string;
}
export interface Contact {
  id: string;
  name: string;
  email: string;
  notes: string;
  favorite: boolean;
  numbers: ContactNumber[];
}

export const useContacts = defineStore("contacts", () => {
  const items = ref<Contact[]>(ipc.inWails ? [] : load<Contact[]>("contacts", []));
  let ready = !ipc.inWails; // never write back before the saved list was read
  let timer: ReturnType<typeof setTimeout> | undefined;
  watch(
    items,
    (v) => {
      if (!ipc.inWails) return save("contacts", v);
      if (!ready) return;
      clearTimeout(timer);
      timer = setTimeout(() => void ipc.store.save("contacts", v).catch(() => {}), 300);
    },
    { deep: true },
  );
  async function boot(readOnly = false) {
    if (!ipc.inWails) return;
    try {
      items.value = (await ipc.store.load<Contact>("contacts")) ?? [];
    } finally {
      ready = !readOnly; // the popup never writes the list back
    }
  }

  const favorites = computed(() => items.value.filter((c) => c.favorite));

  function search(q: string): Contact[] {
    const text = q.trim().toLowerCase();
    const num = normalizeNumber(q);
    if (!text) return items.value;
    return items.value.filter(
      (c) =>
        c.name.toLowerCase().includes(text) ||
        (num.length > 0 && c.numbers.some((n) => normalizeNumber(n.value).includes(num))),
    );
  }

  /** Shared lookup (T-055): match a remote number to a contact by normalized number. */
  function lookup(remote: string): Contact | undefined {
    const n = normalizeNumber(remote);
    if (!n) return undefined;
    return items.value.find((c) => c.numbers.some((x) => normalizeNumber(x.value) === n));
  }

  function create(c: Omit<Contact, "id">): Contact {
    const full = { ...c, id: crypto.randomUUID() };
    items.value.push(full);
    return full;
  }
  function update(c: Contact) {
    const i = items.value.findIndex((x) => x.id === c.id);
    if (i >= 0) items.value[i] = c;
  }
  function remove(id: string) {
    items.value = items.value.filter((c) => c.id !== id);
  }
  function toggleFavorite(id: string) {
    const c = items.value.find((x) => x.id === id);
    if (c) c.favorite = !c.favorite;
  }

  return { boot, items, favorites, search, lookup, create, update, remove, toggleFavorite };
});
