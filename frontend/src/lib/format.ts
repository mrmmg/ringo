const FA = "۰۱۲۳۴۵۶۷۸۹";
const AR = "٠١٢٣٤٥٦٧٨٩";

export type Locale = "fa" | "en";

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

export function formatTime(d: Date, locale: Locale): string {
  const tag = locale === "fa" ? "fa-IR-u-ca-persian" : "en-US";
  return new Intl.DateTimeFormat(tag, { hour: "2-digit", minute: "2-digit", hour12: false }).format(d);
}

export function formatDate(d: Date, locale: Locale): string {
  const tag = locale === "fa" ? "fa-IR-u-ca-persian" : "en-US-u-ca-gregory";
  return new Intl.DateTimeFormat(tag, { year: "numeric", month: "long", day: "numeric" }).format(d);
}

export function sameDay(a: Date, b: Date): boolean {
  return a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate();
}
