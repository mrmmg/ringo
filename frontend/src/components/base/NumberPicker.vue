<script setup lang="ts">
import { onMounted, onUnmounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useSettings } from "@/stores/settings";
import { digits } from "@/lib/format";
import { dialKeyOf } from "@/lib/shortcuts";
import { IconPhone } from "@/icons";
import Avatar from "./Avatar.vue";

// Asks which of a contact's numbers to call. Keyboard: arrows/Tab move, Enter picks,
// 1-9 pick directly, Esc closes. Focus returns to whatever opened it.
const props = defineProps<{ name: string; numbers: { kind: string; value: string }[] }>();
const emit = defineEmits<{ pick: [value: string]; close: [] }>();
const { t } = useI18n();
const settings = useSettings();
const list = ref<HTMLElement>();
let opener: Element | null = null;

const items = () => Array.from(list.value?.querySelectorAll<HTMLButtonElement>("button[data-item]") ?? []);

function onKey(e: KeyboardEvent) {
  if (e.key === "Escape") {
    e.preventDefault();
    e.stopPropagation(); // do not also trigger "Esc declines the ringing call"
    emit("close");
    return;
  }
  const btns = items();
  const i = btns.indexOf(document.activeElement as HTMLButtonElement);
  const move = (d: number) => {
    e.preventDefault();
    btns[(i + d + btns.length) % btns.length]?.focus();
  };
  if (e.key === "ArrowDown") move(1);
  else if (e.key === "ArrowUp") move(-1);
  else if (e.key === "Tab") move(e.shiftKey ? -1 : 1); // keep focus inside the dialog
  else {
    const n = Number(dialKeyOf(e));
    if (n >= 1 && n <= props.numbers.length) {
      e.preventDefault();
      emit("pick", props.numbers[n - 1].value);
    }
  }
}
onMounted(() => {
  opener = document.activeElement;
  items()[0]?.focus();
  window.addEventListener("keydown", onKey, true);
});
onUnmounted(() => {
  window.removeEventListener("keydown", onKey, true);
  (opener as HTMLElement | null)?.focus?.();
});
</script>

<template>
  <div class="fixed inset-0 z-30 flex items-center justify-center bg-black/40 p-6" @click.self="emit('close')">
    <div role="dialog" aria-modal="true" :aria-label="t('home.pickTitle')" class="w-[360px] max-w-[calc(100vw-24px)] rounded-xl border border-border-strong bg-surface p-4 shadow-popover">
      <div class="mb-3 flex items-center gap-3">
        <Avatar :name="name" :size="44" />
        <div class="min-w-0">
          <div class="truncate text-body font-bold">{{ name }}</div>
          <div class="text-caption text-text-3">{{ t("home.pickTitle") }}</div>
        </div>
      </div>
      <div ref="list" class="flex flex-col gap-1.5">
        <button
          v-for="(n, i) in numbers"
          :key="i"
          data-item
          type="button"
          class="flex h-14 items-center gap-3 rounded-md border border-border bg-surface px-3.5 text-start hover:bg-accent-wash"
          @click="emit('pick', n.value)"
        >
          <span class="flex h-6 w-6 flex-none items-center justify-center rounded-sm bg-surface-muted text-caption font-bold text-text-2">{{ digits(i + 1, settings.locale) }}</span>
          <span class="min-w-0 flex-1">
            <span class="block text-small font-semibold">{{ t(`contacts.kind.${n.kind}`) }}</span>
            <span dir="ltr" class="block text-start text-body">{{ digits(n.value, settings.locale) }}</span>
          </span>
          <IconPhone class="h-5 w-5 flex-none text-accent" aria-hidden="true" />
        </button>
        <button data-item type="button" class="mt-1 h-11 rounded-md text-small font-semibold text-text-2 hover:bg-surface-muted" @click="emit('close')">{{ t("contacts.cancel") }}</button>
      </div>
    </div>
  </div>
</template>
