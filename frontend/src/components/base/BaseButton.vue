<script setup lang="ts">
import { computed } from "vue";

type Variant = "primary" | "secondary" | "tonal" | "decline" | "accept" | "end-call";
const props = withDefaults(defineProps<{ variant?: Variant; type?: "button" | "submit"; disabled?: boolean; block?: boolean }>(), {
  variant: "primary",
  type: "button",
});

const cls = computed(() => {
  const base = "inline-flex items-center justify-center gap-2 font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed";
  const v: Record<Variant, string> = {
    primary: "h-11 px-5 rounded-md bg-accent text-on-accent text-body hover:brightness-110",
    secondary: "h-11 px-5 rounded-md border border-border-strong bg-surface text-text text-body hover:bg-surface-muted",
    tonal: "h-11 px-5 rounded-md bg-accent-tint text-accent-text text-body hover:brightness-95",
    decline: "h-14 px-8 rounded-lg bg-danger-bg text-danger-text text-subtitle hover:brightness-95",
    accept: "h-14 px-8 rounded-lg bg-accept text-white text-subtitle hover:brightness-110",
    "end-call": "h-14 px-9 rounded-[18px] bg-danger-solid text-white text-[16px] hover:brightness-110",
  };
  return [base, v[props.variant], props.block ? "w-full" : ""];
});
</script>

<template>
  <button :type="type" :disabled="disabled" :class="cls"><slot /></button>
</template>
