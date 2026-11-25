<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { useSettings } from "@/stores/settings";
import { digits } from "@/lib/format";
import { IconPhone } from "@/icons";
import Avatar from "./Avatar.vue";
import IconButton from "./IconButton.vue";

defineProps<{ name: string; number: string; more?: number }>();
const emit = defineEmits<{ call: []; open: [] }>();
const { t } = useI18n();
const settings = useSettings();
</script>

<template>
  <div class="flex items-center gap-3 rounded-lg border border-border bg-surface p-3.5">
    <button type="button" class="flex min-w-0 flex-1 items-center gap-3 text-start" @click="emit('open')">
      <Avatar :name="name" :size="44" />
      <span class="min-w-0 flex-1">
        <span class="block truncate text-body font-semibold">{{ name }}</span>
        <span class="mt-[3px] flex items-center gap-2">
          <span dir="ltr" class="text-caption text-text-3">{{ digits(number, settings.locale) }}</span>
          <span v-if="more" class="rounded-full bg-accent-tint px-2 text-caption font-semibold text-accent-text">{{ t("home.more", { n: digits(more, settings.locale) }) }}</span>
        </span>
      </span>
    </button>
    <IconButton :icon="IconPhone" :label="more ? t('home.chooseNumber', { name }) : t('call.callTo', { name })" @click="emit('call')" />
  </div>
</template>
