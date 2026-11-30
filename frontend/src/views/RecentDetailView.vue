<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useHistory } from "@/stores/history";
import { useContacts } from "@/stores/contacts";
import { useCalls } from "@/stores/calls";
import { useSettings } from "@/stores/settings";
import { digits, formatDate, formatDuration, formatTime } from "@/lib/format";
import { entriesFor, entryKind, statsOf } from "@/lib/callStats";
import { useCallNames } from "@/lib/useCallNames";
import Avatar from "@/components/base/Avatar.vue";
import BaseButton from "@/components/base/BaseButton.vue";
import { IconPhone, IconTrash, IconUserAdd } from "@/icons";

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const history = useHistory();
const contacts = useContacts();
const calls = useCalls();
const settings = useSettings();
const { nameFor } = useCallNames();

const remote = computed(() => String(route.query.n ?? ""));
const list = computed(() => entriesFor(history.items, remote.value));
const providerName = computed(() => list.value.find((e) => e.remoteName)?.remoteName ?? String(route.query.name ?? ""));
const name = computed(() => nameFor(remote.value, providerName.value));
const stats = computed(() => statsOf(list.value));
const isContact = computed(() => !!contacts.lookup(remote.value));

const when = (iso: string) => {
  const d = new Date(iso);
  return `${formatDate(d, settings.locale, settings.timeZone)} · ${formatTime(d, settings.locale, settings.timeZone)}`;
};
async function dial() {
  if (await calls.placeCall(remote.value)) router.push("/call");
}
const addContact = () => router.push({ path: "/contacts", query: { add: remote.value, name: providerName.value } });
function clearAll() {
  list.value.forEach((e) => history.remove(e.id));
  router.back();
}
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col gap-4 overflow-auto px-4 py-4">
    <button type="button" class="self-start text-small font-semibold text-accent-text underline" @click="router.back()">{{ t("recents.back") }}</button>

    <section class="flex flex-col items-center gap-3.5 rounded-xl border border-border bg-surface p-6">
      <Avatar :name="name" :size="72" />
      <div class="text-center">
        <div class="text-title font-bold">{{ name }}</div>
        <div dir="ltr" class="mt-1 text-small text-text-3">{{ digits(remote, settings.locale) }}</div>
      </div>
      <div class="flex w-full flex-wrap gap-2.5">
        <BaseButton class="flex-1" @click="dial"><IconPhone class="h-5 w-5" aria-hidden="true" />{{ t("home.call") }}</BaseButton>
        <BaseButton v-if="!isContact" variant="tonal" class="flex-1" @click="addContact"><IconUserAdd class="h-5 w-5" aria-hidden="true" />{{ t("recents.addContact") }}</BaseButton>
      </div>
      <div class="grid w-full grid-cols-3 border-y border-divider py-3 text-center">
        <div><div class="text-[18px] font-bold">{{ digits(stats.count, settings.locale) }}</div><div class="text-[12px] text-text-3">{{ t("recents.calls") }}</div></div>
        <div><div class="text-[18px] font-bold">{{ formatDuration(stats.average, settings.locale) }}</div><div class="text-[12px] text-text-3">{{ t("recents.average") }}</div></div>
        <div><div class="text-[18px] font-bold">{{ formatDuration(stats.total, settings.locale) }}</div><div class="text-[12px] text-text-3">{{ t("recents.totalTalk") }}</div></div>
      </div>
    </section>

    <section class="flex flex-col gap-1.5">
      <div class="px-1 text-caption font-bold text-text-3">{{ t("recents.history") }}</div>
      <p v-if="!list.length" class="p-6 text-center text-small text-text-3">{{ t("recents.noHistory") }}</p>
      <div v-else class="overflow-hidden rounded-lg border border-border bg-surface">
        <div v-for="e in list" :key="e.id" class="flex min-h-[52px] items-center gap-3 border-b border-divider px-4 py-2 last:border-b-0">
          <div class="min-w-0 flex-1">
            <div class="text-small font-semibold" :class="e.result === 'missed' ? 'text-danger-text' : ''">{{ t(`call.${entryKind(e)}`) }}</div>
            <div class="text-caption text-text-3">{{ when(e.startedAt) }}</div>
          </div>
          <span v-if="e.durationS > 0" class="text-small text-text-2">{{ formatDuration(e.durationS, settings.locale) }}</span>
          <button type="button" class="text-text-3 hover:text-danger-text" :aria-label="t('recents.delete')" :title="t('recents.delete')" @click="history.remove(e.id)"><IconTrash class="h-5 w-5" aria-hidden="true" /></button>
        </div>
      </div>
      <BaseButton v-if="list.length" variant="secondary" class="mt-2 self-start" @click="clearAll">{{ t("recents.deleteAll") }}</BaseButton>
    </section>
  </div>
</template>
