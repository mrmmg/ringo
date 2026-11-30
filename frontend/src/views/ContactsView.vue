<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useContacts, type Contact, type NumberKind } from "@/stores/contacts";
import { useCalls } from "@/stores/calls";
import { useSettings } from "@/stores/settings";
import { digits } from "@/lib/format";
import { normalizeNumber } from "@/lib/phone";
import { CsvError, SAMPLE_CSV, SAMPLE_CSV_NAME, previewCsv, type Preview } from "@/lib/csv";
import SearchField from "@/components/base/SearchField.vue";
import Avatar from "@/components/base/Avatar.vue";
import BaseButton from "@/components/base/BaseButton.vue";
import IconButton from "@/components/base/IconButton.vue";
import { IconEdit, IconPhone, IconStar, IconTrash } from "@/icons";
import TextField from "@/components/base/TextField.vue";
import SelectField from "@/components/base/SelectField.vue";
import StatusBanner from "@/components/base/StatusBanner.vue";

const { t } = useI18n();
const router = useRouter();
const route = useRoute();
const store = useContacts();
const calls = useCalls();
const settings = useSettings();

const q = ref("");
const selectedId = ref<string>();
const editing = ref<(Omit<Contact, "id"> & { id?: string }) | null>(null);
const errors = reactive({ name: "", numbers: "" });
const preview = ref<Preview | null>(null);
const importError = ref("");
const summary = ref("");

const list = computed(() => store.search(q.value));
const selected = computed(() => store.items.find((c) => c.id === selectedId.value));
const kinds = computed(() => (["extension", "mobile", "office", "other"] as NumberKind[]).map((k) => ({ value: k, label: t(`contacts.kind.${k}`) })));

async function dial(n: string) {
  if (await calls.placeCall(n)) router.push("/call");
}
function startNew() {
  editing.value = { name: "", email: "", notes: "", favorite: false, numbers: [{ kind: "extension", value: "" }] };
}
// "Add as contact" from Recents: open the form pre-filled; nothing is saved until the user confirms.
onMounted(() => {
  const n = String(route.query.add ?? "");
  if (!n) return;
  selectedId.value = undefined;
  editing.value = { name: String(route.query.name ?? ""), email: "", notes: "", favorite: false, numbers: [{ kind: /^\+?\d{7,}$/.test(n) ? "mobile" : "extension", value: n }] };
  void router.replace({ path: "/contacts" });
});
function startEdit(c: Contact) {
  editing.value = JSON.parse(JSON.stringify(c));
}
function save() {
  const e = editing.value!;
  errors.name = e.name.trim() ? "" : t("contacts.nameRequired");
  e.numbers = e.numbers.filter((n) => normalizeNumber(n.value));
  errors.numbers = e.numbers.length ? "" : t("contacts.numberRequired");
  if (errors.name || errors.numbers) {
    if (!e.numbers.length) e.numbers.push({ kind: "extension", value: "" });
    return;
  }
  if (e.id) store.update(e as Contact);
  else selectedId.value = store.create(e).id;
  editing.value = null;
}
function remove() {
  if (selected.value) store.remove(selected.value.id);
  selectedId.value = undefined;
}

async function pickFile(ev: Event) {
  importError.value = "";
  summary.value = "";
  const f = (ev.target as HTMLInputElement).files?.[0];
  if (!f) return;
  try {
    if (f.size > 5 * 1024 * 1024) throw new CsvError("tooBig");
    preview.value = previewCsv(await f.text(), store.items);
  } catch (e) {
    preview.value = null;
    importError.value = e instanceof CsvError && e.code === "tooBig" ? t("csv.tooBig") : t("csv.noHeader");
  }
}
/** Hands the user a file in the exact shape the importer accepts. */
function downloadSample() {
  const a = document.createElement("a");
  a.href = URL.createObjectURL(new Blob([SAMPLE_CSV], { type: "text/csv;charset=utf-8" }));
  a.download = SAMPLE_CSV_NAME;
  a.click();
  URL.revokeObjectURL(a.href);
}
function commit() {
  const p = preview.value!;
  p.toAdd.forEach((r) => store.create(r.contact));
  summary.value = t("csv.summary", { added: digits(p.toAdd.length, settings.locale), skipped: digits(p.duplicates.length, settings.locale), invalid: digits(p.invalid.length, settings.locale) });
  preview.value = null;
}
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col gap-3 overflow-auto px-4 py-3">
    <section class="flex min-h-0 max-h-[55%] w-full flex-none flex-col gap-3">
      <SearchField v-model="q" :placeholder="t('contacts.search')" />
      <div class="min-h-0 flex-1 overflow-auto rounded-lg border border-border bg-surface">
        <p v-if="!list.length" class="p-6 text-center text-small text-text-3">{{ t("contacts.empty") }}<br />{{ t("contacts.emptyHint") }}</p>
        <button
          v-for="c in list"
          :key="c.id"
          type="button"
          class="flex h-[58px] w-full items-center gap-3 border-b border-divider px-3.5 text-start last:border-b-0"
          :class="c.id === selectedId ? 'bg-accent-wash' : ''"
          @click="selectedId = c.id; editing = null"
        >
          <Avatar :name="c.name" :size="36" />
          <span class="min-w-0 flex-1">
            <span class="block truncate text-[14px] font-semibold">{{ c.name }}</span>
            <span dir="ltr" class="block text-[12px] text-text-3 text-start">{{ digits(c.numbers[0]?.value ?? "", settings.locale) }}</span>
          </span>
        </button>
      </div>
      <div class="flex gap-2">
        <BaseButton class="flex-1" @click="startNew">{{ t("contacts.new") }}</BaseButton>
        <label class="inline-flex h-11 flex-1 cursor-pointer items-center justify-center rounded-md border border-border-strong bg-surface text-body font-semibold has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-accent">
          {{ t("contacts.importCsv") }}
          <input type="file" accept=".csv,text/csv" class="sr-only" @change="pickFile" />
        </label>
      </div>
      <button type="button" class="self-start text-caption font-semibold text-accent-text underline" @click="downloadSample">
        {{ t("csv.download") }}
      </button>
      <p class="text-caption text-text-3">{{ t("csv.hint") }}</p>
    </section>

    <section class="flex min-w-0 flex-none flex-col gap-4 rounded-xl border border-border bg-surface px-4 py-4">
      <StatusBanner v-if="importError" kind="error" :title="t('banner.syncFailed')" :body="importError" />
      <StatusBanner v-if="summary" kind="ok" :title="summary" />

      <div v-if="preview" class="flex flex-col gap-3">
        <h2 class="text-subtitle font-bold">{{ t("csv.title") }}</h2>
        <p>{{ t("csv.toAdd", { n: digits(preview.toAdd.length, settings.locale) }) }}</p>
        <p>{{ t("csv.duplicates", { n: digits(preview.duplicates.length, settings.locale) }) }}</p>
        <p>{{ t("csv.invalid", { n: digits(preview.invalid.length, settings.locale) }) }}</p>
        <ul class="text-caption text-danger-text">
          <li v-for="i in preview.invalid.slice(0, 10)" :key="i.line">{{ t("csv.line", { n: digits(i.line, settings.locale) }) }}: {{ i.reason }}</li>
        </ul>
        <div class="flex gap-2">
          <BaseButton :disabled="!preview.toAdd.length" @click="commit">{{ t("csv.confirm") }}</BaseButton>
          <BaseButton variant="secondary" @click="preview = null">{{ t("contacts.cancel") }}</BaseButton>
        </div>
      </div>

      <form v-else-if="editing" class="flex flex-col gap-4" @submit.prevent="save">
        <TextField v-model="editing.name" :label="t('contacts.name')" :error="errors.name" />
        <div class="flex flex-col gap-2">
          <div class="text-caption font-semibold text-text-2">{{ t("contacts.numbers") }}</div>
          <div v-for="(n, i) in editing.numbers" :key="i" class="flex items-end gap-2">
            <div class="w-28"><SelectField v-model="n.kind" :label="t('contacts.numbers')" :options="kinds" /></div>
            <div class="flex-1"><TextField v-model="n.value" :label="t('contacts.numbers')" ltr /></div>
          </div>
          <span v-if="errors.numbers" class="text-caption text-danger-text">{{ errors.numbers }}</span>
          <BaseButton variant="tonal" class="self-start" @click="editing.numbers.push({ kind: 'mobile', value: '' })">{{ t("contacts.addNumber") }}</BaseButton>
        </div>
        <TextField v-model="editing.email" :label="t('contacts.email')" ltr />
        <TextField v-model="editing.notes" :label="t('contacts.notes')" />
        <div class="flex gap-2">
          <BaseButton type="submit">{{ t("contacts.save") }}</BaseButton>
          <BaseButton variant="secondary" @click="editing = null">{{ t("contacts.cancel") }}</BaseButton>
        </div>
      </form>

      <p v-else-if="!selected" class="my-auto text-center text-text-3">{{ t("contacts.select") }}</p>

      <template v-else>
        <div class="flex items-center gap-5">
          <Avatar :name="selected.name" :size="72" />
          <div class="min-w-0 flex-1 truncate text-[24px] font-bold">{{ selected.name }}</div>
          <div class="flex gap-2">
            <IconButton :icon="IconEdit" variant="outline" :label="t('contacts.edit')" @click="startEdit(selected)" />
            <IconButton :icon="IconStar" variant="outline" :label="selected.favorite ? t('contacts.unfavorite') : t('contacts.favorite')" :pressed="selected.favorite" @click="store.toggleFavorite(selected.id)" />
            <IconButton :icon="IconTrash" variant="outline" :label="t('contacts.delete')" @click="remove" />
          </div>
        </div>
        <div class="rounded-lg border border-border px-[18px] py-0.5">
          <div v-for="(n, i) in selected.numbers" :key="i" class="flex h-[58px] items-center gap-3.5 border-b border-divider">
            <span class="w-16 text-small text-text-3">{{ t(`contacts.kind.${n.kind}`) }}</span>
            <span dir="ltr" class="flex-1 text-start text-[16px] font-medium">{{ digits(n.value, settings.locale) }}</span>
            <IconButton :icon="IconPhone" :label="t('contacts.callKind', { kind: t(`contacts.kind.${n.kind}`) })" @click="dial(n.value)" />
          </div>
          <div v-if="selected.email" class="flex h-[58px] items-center gap-3.5">
            <span class="w-16 text-small text-text-3">{{ t("contacts.email") }}</span>
            <span dir="ltr" class="flex-1 text-start text-[15px]">{{ selected.email }}</span>
          </div>
        </div>
      </template>
    </section>
  </div>
</template>
