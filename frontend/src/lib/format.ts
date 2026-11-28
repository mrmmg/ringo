const FA = "۰۱۲۳۴۵۶۷۸۹";
const AR = "٠١٢٣٤٥٦٧٨٩";

export type Locale = "fa" | "en";
/** IANA zone for date/time rendering. Empty follows the operating system. */
export type Zone = string;

/** Convert Persian/Arabic-Indic digits to ASCII. */
export function toAsciiDigits(s: string): string {
  return s.replace(/[۰-۹٠-٩]/g, (c) => {
    const i = FA.indexOf(c);
    return String(i >= 0 ? i : AR.indexOf(c));
  });
}

/** Display digits for the locale: Persian digits in fa, ASCII in en. */
export function digits(s: string | number, locale: Locale): string {
  const a = toAsciiDigits(String(s));
  return locale === "fa" ? a.replace(/[0-9]/g, (d) => FA[Number(d)]) : a;
}

export function formatDuration(totalSeconds: number, locale: Locale): string {
  const s = Math.max(0, Math.floor(totalSeconds));
  const mm = String(Math.floor(s / 60)).padStart(2, "0");
  const ss = String(s % 60).padStart(2, "0");
  return digits(`${mm}:${ss}`, locale);
}

export function formatTime(d: Date, locale: Locale, zone: Zone = ""): string {
  const tag = locale === "fa" ? "fa-IR-u-ca-persian" : "en-US";
  const timeZone = zone ? { timeZone: zone } : {};
  return new Intl.DateTimeFormat(tag, { hour: "2-digit", minute: "2-digit", hour12: false, ...timeZone }).format(d);
}

export function formatDate(d: Date, locale: Locale, zone: Zone = ""): string {
  const tag = locale === "fa" ? "fa-IR-u-ca-persian" : "en-US-u-ca-gregory";
  const timeZone = zone ? { timeZone: zone } : {};
  return new Intl.DateTimeFormat(tag, { year: "numeric", month: "long", day: "numeric", ...timeZone }).format(d);
}

/** Calendar day in `zone`, so "today" follows the setting, not the OS clock. */
export function dayKey(d: Date, zone: Zone = ""): string {
  const timeZone = zone ? { timeZone: zone } : {};
  return new Intl.DateTimeFormat("en-CA", { year: "numeric", month: "2-digit", day: "2-digit", ...timeZone }).format(d);
}

export function sameDay(a: Date, b: Date, zone: Zone = ""): boolean {
  return dayKey(a, zone) === dayKey(b, zone);
}

/** IANA zones for the picker; empty where Intl.supportedValuesOf is missing. */
export function zones(): string[] {
  const f = (Intl as unknown as { supportedValuesOf?: (k: string) => string[] }).supportedValuesOf;
  return f ? f("timeZone") : [];
}
