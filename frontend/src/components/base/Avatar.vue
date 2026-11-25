<script setup lang="ts">
import { computed } from "vue";
import PresenceDot from "./PresenceDot.vue";

const props = withDefaults(defineProps<{ name: string; size?: 36 | 38 | 44 | 72 | 84 | 112; presence?: "ready" | "busy" | "offline" }>(), { size: 38 });
const initial = computed(() => Array.from(props.name.trim())[0] ?? "؟");
const font: Record<number, string> = { 36: "text-[14px]", 38: "text-[15px]", 44: "text-[16px]", 72: "text-[28px]", 84: "text-[34px]", 112: "text-[44px]" };
</script>

<template>
  <div
    class="relative flex shrink-0 items-center justify-center rounded-full bg-accent-tint font-semibold text-accent-text"
    :class="font[size]"
    :style="{ width: size + 'px', height: size + 'px' }"
  >
    {{ initial }}
    <PresenceDot v-if="presence" :state="presence" class="absolute bottom-0 start-0 h-3 w-3 border-2 border-surface" />
  </div>
</template>
