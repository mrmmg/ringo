import { toAsciiDigits } from "./format";

/** Mirror of the Go normalizer (internal/phone): digits to ASCII, strip separators, 00 -> +. */
export function normalizeNumber(s: string): string {
  let out = "";
  for (const ch of toAsciiDigits(s.trim())) {
    if (/[0-9*#]/.test(ch)) out += ch;
    else if (ch === "+" && out === "") out += ch;
  }
  return out.startsWith("00") ? "+" + out.slice(2) : out;
}
