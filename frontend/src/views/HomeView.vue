<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useCalls } from "@/stores/calls";
import { useContacts, type Contact } from "@/stores/contacts";
import { useAccounts } from "@/stores/accounts";
import { normalizeNumber } from "@/lib/phone";
import { dialKeyOf, isCtrl, keyOf } from "@/lib/shortcuts";
import { IconBackspace, IconPhone } from "@/icons";
import CommandField from "@/components/base/CommandField.vue";
import Keypad from "@/components/base/Keypad.vue";
import NumberPicker from "@/components/base/NumberPicker.vue";
import QuickDialTile from "@/components/base/QuickDialTile.vue";
import ContactCard from "@/components/base/ContactCard.vue";
import BaseButton from "@/components/base/BaseButton.vue";
import IconButton from "@/components/base/IconButton.vue";

const { t } = useI18n();
const router = useRouter();
const calls = useCalls();
const contacts = useContacts();
const accounts = useAccounts();

const query = ref("");
const field = ref<InstanceType<typeof CommandField>>();
const picking = ref<Contact | null>(null);

const matches = computed(() => (query.value.trim() ? contacts.search(query.value).slice(0, 4) : []));

/** When the user typed digits, the number that matched them is the one they mean. */
function matchedNumber(c: Contact): string | undefined {
  const q = normalizeNumber(query.value);
  if (!q) return undefined;
  return c.numbers.find((n) => normalizeNumber(n.value).includes(q))?.value;
}
const shownNumber = (c: Contact) => matchedNumber(c) ?? c.numbers[0]?.value ?? "";
const moreCount = (c: Contact) => (matchedNumber(c) ? 0 : Math.max(0, c.numbers.length - 1));

async function place(target: string) {
  if (!normalizeNumber(target)) return;
  picking.value = null;
  if (await calls.placeCall(target)) {
    query.value = "";
    void router.push("/call");
  }
}

/** One number (or a digit match) calls straight away; several numbers ask which one. */
function callContact(c: Contact) {
  if (!c.numbers.length) return;
  const direct = matchedNumber(c) ?? (c.numbers.length === 1 ? c.numbers[0].value : undefined);
  if (direct) void place(direct);
  else picking.value = c;
}

function submit() {
  const q = query.value.trim();
  if (!q) return;
  if (normalizeNumber(q)) return void place(q); // digits dial as typed
  const first = matches.value[0];
  if (first) callContact(first);
}

const press = (k: string) => (query.value += k);
const backspace = () => (query.value = query.value.slice(0, -1));

const isEditable = (el: EventTarget | null) =>
  el instanceof HTMLElement && (el.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(el.tagName));
const isInteractive = (el: EventTarget | null) => el instanceof HTMLElement && !!el.closest("button, a, [role=button], [role=radio], [role=switch]");

/** Typing digits means "I'm dialing": a focused nav button (e.g. Home) must not swallow the later Enter. */
function releaseFocus() {
  const a = document.activeElement;
  if (a instanceof HTMLElement && isInteractive(a)) a.blur();
}

function onKey(e: KeyboardEvent) {
  if (isCtrl(e) && keyOf(e) === "k") {
    e.preventDefault();
    field.value?.focus();
    return;
  }
  if (picking.value || e.ctrlKey || e.metaKey || e.altKey) return;
  if (isEditable(e.target)) return; // typing in a field already works natively
  // Typing anywhere on Home dials: digits, numpad, * # +  (physical keys, so any layout works).
  const k = dialKeyOf(e);
  if (k) {
    e.preventDefault();
    releaseFocus();
    press(k);
  } else if (e.key === "Backspace") {
    e.preventDefault();
    releaseFocus();
    backspace();
  } else if (e.key === "Escape") query.value = "";
  else if (e.key === "Enter" && !isInteractive(e.target)) {
    e.preventDefault();
    submit();
  }
}
onMounted(() => window.addEventListener("keydown", onKey));
onUnmounted(() => window.removeEventListener("keydown", onKey));
</script>

<template>
  <div class="relative flex min-h-0 flex-1 flex-col gap-4 overflow-auto px-4 pt-4">
    <div v-if="!accounts.items.length" class="flex flex-1 flex-col items-center justify-center gap-3 text-center">
      <h2 class="text-title font-bold">{{ t("empty.noAccount") }}</h2>
      <p class="text-text-3">{{ t("empty.noAccountBody") }}</p>
      <BaseButton @click="router.push('/settings/accounts')">{{ t("empty.addAccount") }}</BaseButton>
    </div>
    <template v-else>
      <CommandField ref="field" v-model="query" :label="t('home.placeholder')" :placeholder="t('home.placeholder')" @submit="submit" />

      <!-- Fixed-height slot: suggestions scroll inside it, so the keypad never moves or gets covered. -->
      <div class="h-[132px] flex-none overflow-y-auto" :aria-label="t('home.matches')">
        <div v-if="matches.length" class="grid grid-cols-1 gap-2">
          <ContactCard v-for="c in matches" :key="c.id" :name="c.name" :number="shownNumber(c)" :more="moreCount(c)" @call="callContact(c)" />
        </div>
      </div>

      <div class="flex min-h-0 flex-col gap-5 pb-4">
        <section class="w-full flex-none" :aria-label="t('home.keypad')">
          <div class="rounded-xl border border-border bg-surface p-4">
            <Keypad large @press="press" />
            <div class="mt-3 flex items-center gap-2">
              <BaseButton class="flex-1 !h-14 !rounded-[14px]" :disabled="!query.trim()" @click="submit">
                <IconPhone class="h-6 w-6" aria-hidden="true" />{{ t("home.call") }}
              </BaseButton>
              <IconButton :icon="IconBackspace" variant="outline" class="!h-14 !w-14" :label="t('home.clear')" @click="backspace" />
            </div>
          </div>
          <p class="mt-2.5 text-center text-caption text-text-3">{{ t("home.typeHint") }}</p>
        </section>

        <section class="min-w-0 flex-1">
          <h2 class="mb-2.5 text-[14px] font-bold text-text-2">{{ t("home.quick") }}</h2>
          <p v-if="!contacts.favorites.length" class="text-small text-text-3">{{ t("home.noQuick") }}</p>
          <div class="grid grid-cols-2 gap-3">
            <QuickDialTile
              v-for="f in contacts.favorites"
              :key="f.id"
              :name="f.name"
              :number="f.numbers[0]?.value ?? ''"
              :kind="f.numbers[0] ? t(`contacts.kind.${f.numbers[0].kind}`) : ''"
              :more="Math.max(0, f.numbers.length - 1)"
              @click="callContact(f)"
            />
          </div>
        </section>
      </div>

      <NumberPicker v-if="picking" :name="picking.name" :numbers="picking.numbers" @pick="place" @close="picking = null" />
    </template>
  </div>
</template>
