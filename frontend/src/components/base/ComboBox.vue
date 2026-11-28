<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { IconChevron } from "@/icons";

// Type-to-filter select. A native <select> with ~400 zones is unusable, and this
// keeps the same look as SelectField without a dependency.
export interface ComboOption {
  value: string;
  label: string;
}

const props = defineProps<{
  label: string;
  options: ComboOption[];
  placeholder?: string;
  searchPlaceholder?: string;
  empty?: string;
}>();
const model = defineModel<string>({ required: true });

const root = ref<HTMLElement>();
const box = ref<HTMLInputElement>();
const list = ref<HTMLElement>();
const open = ref(false);
const q = ref("");
const active = ref(0);

const selected = computed(() => props.options.find((o) => o.value === model.value));
const filtered = computed(() => {
  const s = q.value.trim().toLowerCase();
  if (!s) return props.options;
  return props.options.filter((o) => o.label.toLowerCase().includes(s) || o.value.toLowerCase().includes(s));
});

function show() {
  open.value = true;
  q.value = "";
  active.value = Math.max(0, filtered.value.findIndex((o) => o.value === model.value));
  void nextTick(() => {
    box.value?.focus();
    scrollToActive();
  });
}
function hide() {
  open.value = false;
  q.value = "";
}
function pick(o: ComboOption) {
  model.value = o.value;
  hide();
}
function move(by: number) {
  const n = filtered.value.length;
  if (n) active.value = (active.value + by + n) % n;
}
function scrollToActive() {
  const el = list.value?.children[active.value] as HTMLElement | undefined;
  el?.scrollIntoView?.({ block: "nearest" }); // jsdom has no scrollIntoView
}
function onKey(e: KeyboardEvent) {
  switch (e.key) {
    case "ArrowDown":
      e.preventDefault();
      move(1);
      break;
    case "ArrowUp":
      e.preventDefault();
      move(-1);
      break;
    case "Enter":
      e.preventDefault();
      if (filtered.value[active.value]) pick(filtered.value[active.value]);
      break;
    case "Escape":
      e.preventDefault();
      e.stopPropagation();
      hide();
      break;
    case "Tab":
      hide();
      break;
  }
}
function onDoc(e: MouseEvent) {
  if (open.value && root.value && !root.value.contains(e.target as Node)) hide();
}

watch(filtered, () => (active.value = 0));
watch(active, scrollToActive, { flush: "post" });
onMounted(() => document.addEventListener("mousedown", onDoc));
onBeforeUnmount(() => document.removeEventListener("mousedown", onDoc));
</script>

<template>
  <div ref="root" class="relative flex flex-col gap-1.5 text-caption font-semibold text-text-2">
    <span>{{ label }}</span>
    <button
      type="button"
      class="flex h-11 w-full items-center justify-between gap-2 rounded-md border border-border-strong bg-surface-subtle px-3.5 text-body font-normal text-text"
      aria-haspopup="listbox"
      :aria-expanded="open"
      :aria-label="label"
      @click="open ? hide() : show()"
    >
      <span class="truncate" :class="selected ? '' : 'text-text-3'" dir="ltr">{{ selected?.label ?? placeholder }}</span>
      <IconChevron class="h-4 w-4 flex-none text-text-3" :class="open ? 'rotate-180' : ''" aria-hidden="true" />
    </button>

    <div v-if="open" class="absolute start-0 end-0 top-full z-30 mt-1 rounded-md border border-border bg-surface p-1 shadow-popover">
      <input
        ref="box"
        v-model="q"
        dir="ltr"
        role="combobox"
        aria-autocomplete="list"
        aria-expanded="true"
        :placeholder="searchPlaceholder"
        class="mb-1 h-9 w-full rounded-sm border border-border-strong bg-surface-subtle px-2.5 text-small font-normal text-text placeholder:text-text-3 focus-visible:outline-0"
        @keydown="onKey"
      />
      <ul ref="list" role="listbox" :aria-label="label" class="max-h-56 overflow-auto">
        <li
          v-for="(o, i) in filtered"
          :key="o.value"
          role="option"
          :aria-selected="o.value === model"
          class="flex h-9 cursor-pointer items-center rounded-sm px-2.5 text-small font-normal"
          :class="i === active ? 'bg-accent-wash text-accent-text' : ''"
          dir="ltr"
          @mousedown.prevent="pick(o)"
          @mousemove="active = i"
        >
          <span class="truncate">{{ o.label }}</span>
        </li>
        <li v-if="!filtered.length" class="px-2.5 py-3 text-small font-normal text-text-3">{{ empty }}</li>
      </ul>
    </div>
  </div>
</template>
