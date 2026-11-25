import { onUnmounted, ref } from "vue";

/** Reactive clock for timers, ticking once per second. */
export function useNow() {
  const now = ref(Date.now());
  const id = setInterval(() => (now.value = Date.now()), 1000);
  onUnmounted(() => clearInterval(id));
  return now;
}
