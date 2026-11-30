<script setup lang="ts">
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useHistory, type HistoryEntry } from "@/stores/history";
import { useCalls } from "@/stores/calls";
import { useSettings } from "@/stores/settings";
import { dayKey, digits, formatDate, formatDuration, formatTime } from "@/lib/format";
import { entriesFor, statsOf } from "@/lib/callStats";
import { useContacts } from "@/stores/contacts";
import { normalizeNumber } from "@/lib/phone";
import { useCallNames } from "@/lib/useCallNames";
import SearchField from "@/components/base/SearchField.vue";
import FilterChip from "@/components/base/FilterChip.vue";
import CallRow from "@/components/base/CallRow.vue";
import BaseButton from "@/components/base/BaseButton.vue";
import { IconForward, IconPhone, IconTrash, IconUserAdd } from "@/icons";

const { t } = useI18n();
const router = useRouter();
const history = useHistory();
const calls = useCalls();
const settings = useSettings();
const contacts = useContacts();
const { nameFor } = useCallNames();

const q = ref("");
const filter = ref<"all" | "missed" | "in" | "out">("all");
const selectedId = ref<string>();

const filtered = computed(() =>
  history.items.filter((e) => {
    if (filter.value === "missed" && e.result !== "missed") return false;
    if (filter.value === "in" && e.direction !== "in") return false;
    if (filter.value === "out" && e.direction !== "out") return false;
    const s = q.value.trim().toLowerCase();
    if (!s) return true;
    const n = normalizeNumber(s);
    return nameFor(e.remote, e.remoteName).toLowerCase().includes(s) || (n !== "" && e.remote.includes(n));
  }),
);
const count = (f: typeof filter.value) =>
  digits(history.items.filter((e) => (f === "all" ? true : f === "missed" ? e.result === "missed" : e.direction === f)).length, settings.locale);

// Group by calendar day (in the chosen time zone): Today, Yesterday, then the full date.
const groups = computed(() => {
  const zone = settings.timeZone;
  const now = Date.now();
  const todayKey = dayKey(new Date(now), zone);
  const yesterdayKey = dayKey(new Date(now - 864e5), zone);
  const out: { key: string; title: string; list: HistoryEntry[] }[] = [];
  for (const e of filtered.value) {
    const d = new Date(e.startedAt);
    const key = dayKey(d, zone);
    let g = out.find((x) => x.key === key);
    if (!g) {
      const title = key === todayKey ? t("recents.today") : key === yesterdayKey ? t("recents.yesterday") : formatDate(d, settings.locale, zone);
      g = { key, title, list: [] };
      out.push(g);
    }
    g.list.push(e);
  }
  return out;
});
const selected = computed(() => history.items.find((e) => e.id === selectedId.value));
const stats = computed(() => statsOf(selected.value ? entriesFor(history.items, selected.value.remote) : []));
// Clicking the open row again collapses it.
const toggle = (id: string) => (selectedId.value = selectedId.value === id ? undefined : id);

const time = (e: HistoryEntry) => formatTime(new Date(e.startedAt), settings.locale, settings.timeZone);
const query = (e: HistoryEntry) => ({ n: e.remote, name: e.remoteName ?? "" });
const addContact = (e: HistoryEntry) => router.push({ path: "/contacts", query: { add: e.remote, name: e.remoteName ?? "" } });
const details = (e: HistoryEntry) => router.push({ path: "/recents/details", query: query(e) });
async function dial(n: string) {
  if (await calls.placeCall(n)) router.push("/call");
}
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col gap-3 overflow-auto px-4 pt-3 pb-2">
    <section class="flex min-w-0 flex-1 flex-col gap-3.5">
      <div class="flex flex-col gap-2">
        <div class="flex-1"><SearchField v-model="q" :placeholder="t('recents.search')" /></div>
        <div class="flex flex-wrap gap-1.5">
          <FilterChip :active="filter === 'all'" :count="count('all')" @click="filter = 'all'">{{ t("recents.all") }}</FilterChip>
          <FilterChip :active="filter === 'missed'" :count="count('missed')" @click="filter = 'missed'">{{ t("recents.missed") }}</FilterChip>
          <FilterChip :active="filter === 'in'" :count="count('in')" @click="filter = 'in'">{{ t("recents.incoming") }}</FilterChip>
          <FilterChip :active="filter === 'out'" :count="count('out')" @click="filter = 'out'">{{ t("recents.outgoing") }}</FilterChip>
        </div>
      </div>
      <div class="flex min-h-0 flex-1 flex-col gap-1.5 pb-2">
        <p v-if="!filtered.length" class="p-8 text-center text-text-3">{{ t("recents.empty") }}</p>
        <template v-for="g in groups" :key="g.key">
          <template v-if="g.list.length">
            <div class="px-1 pt-2 text-caption font-bold text-text-3">{{ g.title }}</div>
            <div class="overflow-hidden rounded-lg border border-border bg-surface">
              <div v-for="e in g.list" :key="e.id" class="border-b border-divider last:border-b-0">
                <CallRow
                  :name="nameFor(e.remote, e.remoteName)"
                  :number="e.remote"
                  :direction="e.direction"
                  :missed="e.result === 'missed'"
                  :time="time(e)"
                  :selected="e.id === selectedId"
                  @select="toggle(e.id)"
                  @call="dial(e.remote)"
                />
                <div v-if="e.id === selectedId" class="flex flex-col gap-3 bg-accent-wash px-4 pb-4 pt-2">
                  <div class="flex gap-2">
                    <BaseButton class="flex-1" @click="dial(e.remote)"><IconPhone class="h-5 w-5" aria-hidden="true" />{{ t("home.call") }}</BaseButton>
                    <BaseButton variant="secondary" class="flex-1" @click="history.remove(e.id); selectedId = undefined"><IconTrash class="h-5 w-5" aria-hidden="true" />{{ t("recents.delete") }}</BaseButton>
                  </div>
                  <div class="flex justify-around rounded-md border border-divider bg-surface py-2.5 text-center">
                    <div><div class="text-[16px] font-bold">{{ digits(stats.count, settings.locale) }}</div><div class="text-[12px] text-text-3">{{ t("recents.calls") }}</div></div>
                    <div><div class="text-[16px] font-bold">{{ formatDuration(stats.average, settings.locale) }}</div><div class="text-[12px] text-text-3">{{ t("recents.average") }}</div></div>
                  </div>
                  <div class="flex gap-2">
                    <BaseButton v-if="!contacts.lookup(e.remote)" variant="tonal" class="flex-1" @click="addContact(e)"><IconUserAdd class="h-5 w-5" aria-hidden="true" />{{ t("recents.addContact") }}</BaseButton>
                    <BaseButton variant="tonal" class="flex-1" @click="details(e)">{{ t("recents.moreDetails") }}<IconForward class="h-5 w-5 rtl:rotate-180" aria-hidden="true" /></BaseButton>
                  </div>
                </div>
              </div>
            </div>
          </template>
        </template>
        <BaseButton v-if="history.items.length" variant="secondary" class="mt-2 self-start" @click="history.clear()">{{ t("recents.clear") }}</BaseButton>
      </div>
    </section>

  </div>
</template>
