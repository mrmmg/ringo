<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useAccounts, type RegState } from "@/stores/accounts";
import { IconCheck, IconChevron } from "@/icons";

// Quick account switch: picking a line here is the same call as Settings →
// Accounts → "Make active account", without leaving the current screen.
const { t } = useI18n();
const accounts = useAccounts();
const open = ref(false);
const root = ref<HTMLElement>();

const active = computed(() => accounts.active);
const multiple = computed(() => accounts.items.length > 1);

function stateOf(id?: string): RegState {
  return (id && accounts.state[id]?.s) || "registering";
}
function dotClass(s: RegState) {
  return s === "ok" ? "bg-ok" : s === "failed" ? "bg-danger-solid" : s === "disabled" ? "bg-offline" : "bg-busy";
}
const statusText = computed(() => {
  if (!active.value) return t("status.noAccount");
  const s = stateOf(active.value.id);
  return s === "ok" ? t("status.registered") : s === "failed" ? t("status.failed") : s === "disabled" ? t("status.disabled") : t("status.registering");
});

async function choose(id: string) {
  open.value = false;
  if (id !== active.value?.id) await accounts.setActive(id);
}
function onDoc(e: MouseEvent) {
  if (open.value && root.value && !root.value.contains(e.target as Node)) open.value = false;
}
function onKey(e: KeyboardEvent) {
  if (e.key === "Escape") open.value = false;
}
onMounted(() => {
  document.addEventListener("mousedown", onDoc);
  window.addEventListener("keydown", onKey);
});
onBeforeUnmount(() => {
  document.removeEventListener("mousedown", onDoc);
  window.removeEventListener("keydown", onKey);
});
</script>

<template>
  <div ref="root" class="relative">
    <button
      v-if="multiple"
      type="button"
      class="flex h-9 items-center gap-2 rounded-md px-2 text-small text-text-2 hover:bg-surface-muted"
      aria-haspopup="listbox"
      :aria-expanded="open"
      :aria-label="t('accounts.switch')"
      @click="open = !open"
    >
      <span class="h-2 w-2 rounded-full" :class="dotClass(stateOf(active?.id))" />
      <span v-if="active">{{ t("ext", { n: active.username }) }} · {{ statusText }}</span>
      <span v-else>{{ statusText }}</span>
      <IconChevron class="h-4 w-4" aria-hidden="true" />
    </button>
    <RouterLink
      v-else
      to="/settings/accounts"
      class="flex h-9 items-center gap-2 rounded-md px-2 text-small text-text-2 no-underline hover:bg-surface-muted"
    >
      <span class="h-2 w-2 rounded-full" :class="dotClass(stateOf(active?.id))" />
      <span v-if="active">{{ t("ext", { n: active.username }) }} · {{ statusText }}</span>
      <span v-else>{{ statusText }}</span>
    </RouterLink>

    <ul
      v-if="open"
      role="listbox"
      :aria-label="t('accounts.switch')"
      class="absolute end-0 top-full z-30 mt-2 w-[min(290px,calc(100vw-24px))] rounded-lg border border-border bg-surface p-1 shadow-window"
    >
      <li v-for="a in accounts.items" :key="a.id">
        <button
          type="button"
          role="option"
          :aria-selected="a.id === active?.id"
          :disabled="!a.enabled"
          class="flex w-full items-center gap-2.5 rounded-md px-2.5 py-2 text-start disabled:opacity-50"
          :class="a.id === active?.id ? 'bg-accent-wash' : 'hover:bg-surface-muted'"
          @click="choose(a.id)"
        >
          <span class="h-2 w-2 flex-none rounded-full" :class="dotClass(stateOf(a.id))" />
          <span class="min-w-0 flex-1">
            <span class="block truncate text-[14px] font-semibold">{{ a.displayName || a.username }}</span>
            <span dir="ltr" class="block text-caption text-text-3 text-start">{{ t("ext", { n: a.username }) }} · {{ a.domain }}</span>
          </span>
          <IconCheck v-if="a.id === active?.id" class="h-4 w-4 flex-none text-accent-text" aria-hidden="true" />
        </button>
      </li>
      <li v-if="!accounts.items.length" class="px-3 py-2 text-caption text-text-3">{{ t("settings.accounts.empty") }}</li>
      <li class="mt-1 border-t border-divider pt-1">
        <RouterLink to="/settings/accounts" class="flex h-9 items-center rounded-md px-2.5 text-small font-semibold text-text-2 no-underline hover:bg-surface-muted" @click="open = false">
          {{ t("accounts.manage") }}
        </RouterLink>
      </li>
    </ul>
  </div>
</template>
