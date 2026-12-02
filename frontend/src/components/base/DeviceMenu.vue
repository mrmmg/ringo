<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue";
import { IconCheck, IconChevron } from "@/icons";
import type { Component } from "vue";

const props = defineProps<{
  icon: Component;
  label: string;
  on?: boolean;
  options: { value: string; label: string }[];
  selected: string;
  menuLabel: string;
}>();
const emit = defineEmits<{ toggle: []; pick: [value: string]; open: [] }>();

const open = ref(false);
const root = ref<HTMLElement>();
const anchor = ref<HTMLElement>();
const pos = ref({ top: 0, left: 0 });

// Fixed-position menu clamped to the viewport: the buttons sit near the window edge,
// so a menu centred on them would be cut off.
function place() {
  const r = anchor.value?.getBoundingClientRect();
  if (!r) return;
  const w = Math.min(256, window.innerWidth - 16);
  const left = Math.min(Math.max(8, r.left + r.width / 2 - w / 2), window.innerWidth - w - 8);
  pos.value = { top: r.bottom + 28, left };
}
function toggleMenu() {
  open.value = !open.value;
  if (open.value) {
    place();
    emit("open");
  }
}
function pick(v: string) {
  open.value = false;
  if (v !== props.selected) emit("pick", v);
}
function outside(e: MouseEvent) {
  if (open.value && root.value && !root.value.contains(e.target as Node)) open.value = false;
}
function onKey(e: KeyboardEvent) {
  if (e.key === "Escape" && open.value) {
    e.stopPropagation();
    open.value = false;
  }
}
onMounted(() => {
  document.addEventListener("mousedown", outside);
  document.addEventListener("keydown", onKey, true);
});
onBeforeUnmount(() => {
  document.removeEventListener("mousedown", outside);
  document.removeEventListener("keydown", onKey, true);
});
</script>

<template>
  <div ref="root" class="relative flex w-[72px] flex-col items-center gap-2">
    <div ref="anchor" class="relative">
      <button
        type="button"
        :aria-label="label"
        :aria-pressed="on"
        class="flex h-16 w-16 items-center justify-center rounded-full transition-colors"
        :class="on ? 'bg-accent text-on-accent' : 'bg-surface-muted text-text'"
        @click="emit('toggle')"
      >
        <component :is="icon" class="h-7 w-7" aria-hidden="true" />
      </button>
      <button
        type="button"
        :aria-label="menuLabel"
        :aria-expanded="open"
        aria-haspopup="listbox"
        class="absolute -bottom-1 -end-1 flex h-6 w-6 items-center justify-center rounded-full border border-border bg-surface text-text-2 shadow-sm hover:bg-surface-muted"
        @click.stop="toggleMenu"
      >
        <IconChevron class="h-3.5 w-3.5 transition-transform" :class="open ? 'rotate-180' : ''" aria-hidden="true" />
      </button>
    </div>
    <span class="text-caption font-medium text-text-2">{{ label }}</span>

    <ul
      v-if="open"
      role="listbox"
      :aria-label="menuLabel"
      :style="{ top: `${pos.top}px`, left: `${pos.left}px`, width: '256px', maxWidth: 'calc(100vw - 16px)' }"
      class="fixed z-30 max-h-56 overflow-auto rounded-xl border border-border bg-surface p-1 shadow-lg"
    >
      <li v-for="o in options" :key="o.value" role="option" :aria-selected="o.value === selected">
        <button type="button" class="flex w-full items-center gap-2 rounded-lg px-3 py-2 text-start text-small hover:bg-surface-muted" @click="pick(o.value)">
          <span class="min-w-0 flex-1 truncate">{{ o.label }}</span>
          <IconCheck v-if="o.value === selected" class="h-4 w-4 flex-none text-accent" aria-hidden="true" />
        </button>
      </li>
    </ul>
  </div>
</template>
