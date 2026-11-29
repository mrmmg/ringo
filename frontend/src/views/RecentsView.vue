<script setup lang="ts">
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useHistory, type HistoryEntry } from "@/stores/history";
import { useCalls } from "@/stores/calls";
import { useSettings } from "@/stores/settings";
import { dayKey, digits, formatDate, formatTime } from "@/lib/format";
import { normalizeNumber } from "@/lib/phone";
import { useCallNames } from "@/lib/useCallNames";
import SearchField from "@/components/base/SearchField.vue";
import FilterChip from "@/components/base/FilterChip.vue";
import CallRow from "@/components/base/CallRow.vue";
import Avatar from "@/components/base/Avatar.vue";
import BaseButton from "@/components/base/BaseButton.vue";
import { IconPhone, IconTrash } from "@/icons";

const { t } = useI18n();
const router = useRouter();
const history = useHistory();
const calls = useCalls();
const settings = useSettings();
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
const forSelected = computed(() => (selected.value ? history.items.filter((e) => e.remote === selected.value!.remote) : []));
const avg = computed(() => {
  const answered = forSelected.value.filter((e) => e.durationS > 0);
  if (!answered.length) return "0:00";
  const s = Math.round(answered.reduce((a, e) => a + e.durationS, 0) / answered.length);
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
});

const time = (e: HistoryEntry) => formatTime(new Date(e.startedAt), settings.locale, settings.timeZone);
async function dial(n: string) {
  if (await calls.placeCall(n)) router.push("/call");
}
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col gap-3 overflow-auto px-4 pt-3">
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
              <CallRow
                v-for="e in g.list"
                :key="e.id"
                :name="nameFor(e.remote, e.remoteName)"
                :number="e.remote"
                :direction="e.direction"
                :missed="e.result === 'missed'"
                :time="time(e)"
                :selected="e.id === selectedId"
                @select="selectedId = e.id"
                @call="dial(e.remote)"
              />
            </div>
          </template>
        </template>
        <BaseButton v-if="history.items.length" variant="secondary" class="mt-2 self-start" @click="history.clear()">{{ t("recents.clear") }}</BaseButton>
      </div>
    </section>

    <aside class="mb-4 flex w-full flex-none flex-col items-center gap-3.5 rounded-xl border border-border bg-surface p-6">
      <p v-if="!selected" class="my-auto text-small text-text-3">{{ t("recents.select") }}</p>
      <template v-else>
        <Avatar :name="nameFor(selected.remote, selected.remoteName)" :size="72" />
        <div class="text-center">
          <div class="text-title font-bold">{{ nameFor(selected.remote, selected.remoteName) }}</div>
          <div dir="ltr" class="mt-1 text-small text-text-3">{{ digits(selected.remote, settings.locale) }}</div>
        </div>
        <div class="flex w-full gap-2.5">
          <BaseButton class="flex-1" @click="dial(selected.remote)"><IconPhone class="h-5 w-5" aria-hidden="true" />{{ t("home.call") }}</BaseButton>
          <BaseButton variant="secondary" class="flex-1" @click="history.remove(selected.id); selectedId = undefined"><IconTrash class="h-5 w-5" aria-hidden="true" />{{ t("recents.delete") }}</BaseButton>
        </div>
        <div class="flex w-full justify-around border-y border-divider py-3 text-center">
          <div><div class="text-[18px] font-bold">{{ digits(forSelected.length, settings.locale) }}</div><div class="text-[12px] text-text-3">{{ t("recents.calls") }}</div></div>
          <div><div class="text-[18px] font-bold">{{ digits(avg, settings.locale) }}</div><div class="text-[12px] text-text-3">{{ t("recents.average") }}</div></div>
        </div>
        <div class="w-full">
          <div class="mb-1.5 text-caption font-bold text-text-3">{{ t("recents.last") }}</div>
          <div v-for="e in forSelected.slice(0, 4)" :key="e.id" class="flex h-[34px] items-center justify-between text-small">
            <span class="font-semibold" :class="e.result === 'missed' ? 'text-danger-text' : ''">{{ t(`call.${e.result === "missed" ? "missed" : e.direction}`) }}</span>
            <span class="text-text-3">{{ time(e) }}</span>
          </div>
        </div>
      </template>
    </aside>
  </div>
</template>
