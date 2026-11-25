// Keyboard helpers that keep shortcuts working on any keyboard layout.
// On a Persian (or other non-Latin) layout `e.key` is a Persian letter, so
// Ctrl+K would never match "k". `e.code` names the physical key and does not change.

/** The Latin letter a shortcut should treat this key as ("k" for Ctrl+K), or e.key itself. */
export function keyOf(e: KeyboardEvent): string {
  const k = e.key.length === 1 ? e.key.toLowerCase() : e.key;
  if (/^[a-z]$/.test(k)) return k; // Latin layout (incl. Dvorak): trust the character typed
  const m = /^Key([A-Z])$/.exec(e.code); // non-Latin layout: fall back to the physical key
  return m ? m[1].toLowerCase() : k;
}

/** Ctrl (or Cmd on macOS) without Alt, so AltGr combinations are left alone. */
export const isCtrl = (e: KeyboardEvent) => (e.ctrlKey || e.metaKey) && !e.altKey;

/**
 * The phone key a physical key stands for: top-row digits, the numpad, and * # +.
 * Uses e.code, so Persian digits, NumLock state and layout do not matter.
 */
export function dialKeyOf(e: KeyboardEvent): string | null {
  const m = /^(Digit|Numpad)([0-9])$/.exec(e.code);
  if (m) {
    if (m[1] === "Digit" && e.shiftKey) return m[2] === "3" ? "#" : m[2] === "8" ? "*" : null;
    return m[2];
  }
  if (e.code === "NumpadMultiply") return "*";
  if (e.code === "NumpadAdd") return "+";
  if (e.code === "Equal" && e.shiftKey) return "+";
  return null;
}
