<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { useSettings } from "@/stores/settings";
import { digits } from "@/lib/format";
import { IconCallIn, IconCallMissed, IconCallOut, IconPhone } from "@/icons";
import Avatar from "./Avatar.vue";
import IconButton from "./IconButton.vue";

const props = defineProps<{
  name: string;
  number: string;
  direction: "in" | "out";
  missed?: boolean;
  detail?: string;
  time: string;
  selected?: boolean;
  callable?: boolean;
}>();
const emit = defineEmits<{ call: []; select: [] }>();
const { t } = useI18n();
const settings = useSettings();
const kind = computed(() => (props.missed ? "missed" : props.direction));
const icon = computed(() => ({ in: IconCallIn, out: IconCallOut, missed: IconCallMissed })[kind.value]);
const label = computed(() => t(`call.${kind.value}`) + (props.detail ? ` · ${digits(props.detail, settings.locale)}` : ""));
</script>

<template>
  <div class="flex h-[62px] items-center gap-3.5 border-b border-divider px-4 last:border-b-0" :class="selected ? 'bg-accent-wash' : 'bg-surface'" @click="emit('select')">
    <Avatar :name="name" :size="38" />
    <div class="min-w-0 flex-1">
      <div class="truncate text-body font-semibold" :class="missed ? 'text-danger-text' : 'text-text'">{{ name }}</div>
      <div class="mt-0.5 flex items-center gap-1.5 text-caption text-text-3">
        <component :is="icon" class="h-4 w-4" :class="missed ? 'text-danger-text' : ''" aria-hidden="true" />
        <span>{{ label }}</span>
        <span aria-hidden="true">·</span>
        <span dir="ltr">{{ digits(number, settings.locale) }}</span>
      </div>
    </div>
    <div class="text-caption text-text-3">{{ time }}</div>
    <IconButton v-if="callable !== false" :icon="IconPhone" :label="t('call.callTo', { name })" @click.stop="emit('call')" />
  </div>
</template>
