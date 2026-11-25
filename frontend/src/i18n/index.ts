import { createI18n } from "vue-i18n";
import fa from "./fa";
import en from "./en";

type Widen<T> = T extends string ? string : { [K in keyof T]: Widen<T[K]> };
/** Shape of the locale files, derived from fa. A missing key in en fails typecheck. */
export type Messages = Widen<typeof fa>;

export const i18n = createI18n({
  legacy: false,
  locale: "fa",
  fallbackLocale: "en",
  messages: { fa, en },
});
