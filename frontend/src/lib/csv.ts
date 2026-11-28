import { normalizeNumber } from "./phone";
import type { Contact, NumberKind } from "@/stores/contacts";

export const MAX_BYTES = 5 * 1024 * 1024;
export const MAX_ROWS = 50000;

/**
 * The exact shape this importer accepts, offered as a downloadable file.
 * Header names are matched case-insensitively; `name` is required. The BOM is
 * what makes Excel open it as UTF-8 instead of mojibake.
 */
export const SAMPLE_CSV =
  "\uFEFFname,extension,mobile,office,email,notes\n" +
  "Ali Rezaei,101,+989121234567,02188776655,ali@example.com,Support line\n" +
  "Sara Ahmadi,102,+989351234567,,sara@example.com,\n";

/** File name used for the downloaded sample. */
export const SAMPLE_CSV_NAME = "contacts-sample.csv";

export class CsvError extends Error {
  constructor(public code: "tooBig" | "noHeader" | "tooManyRows") {
    super(code);
  }
}

function detectDelimiter(head: string): string {
  const line = head.split(/\r?\n/)[0] ?? "";
  const counts = [",", ";", "\t"].map((d) => [d, line.split(d).length] as const);
  return counts.sort((a, b) => b[1] - a[1])[0][0];
}

/** RFC 4180-style parser: quotes, escaped quotes, embedded newlines. */
export function parseCsv(text: string): string[][] {
  if (text.charCodeAt(0) === 0xfeff) text = text.slice(1);
  const d = detectDelimiter(text);
  const rows: string[][] = [];
  let row: string[] = [];
  let cell = "";
  let q = false;
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (q) {
      if (c === '"' && text[i + 1] === '"') {
        cell += '"';
        i++;
      } else if (c === '"') q = false;
      else cell += c;
    } else if (c === '"') q = true;
    else if (c === d) {
      row.push(cell);
      cell = "";
    } else if (c === "\n" || c === "\r") {
      if (c === "\r" && text[i + 1] === "\n") i++;
      row.push(cell);
      cell = "";
      rows.push(row);
      row = [];
    } else cell += c;
  }
  if (cell !== "" || row.length) {
    row.push(cell);
    rows.push(row);
  }
  return rows.filter((r) => r.some((x) => x.trim() !== ""));
}

export interface PreviewRow {
  line: number;
  contact: Omit<Contact, "id">;
}
export interface Preview {
  toAdd: PreviewRow[];
  duplicates: { line: number; name: string }[];
  invalid: { line: number; reason: string }[];
}

const KINDS: [string, NumberKind][] = [
  ["extension", "extension"],
  ["mobile", "mobile"],
  ["number", "mobile"],
  ["office", "office"],
];

/** Add-only import preview: existing contacts are never modified (T-072). */
export function previewCsv(text: string, existing: Contact[]): Preview {
  if (new Blob([text]).size > MAX_BYTES) throw new CsvError("tooBig");
  const rows = parseCsv(text);
  if (!rows.length) throw new CsvError("noHeader");
  const header = rows[0].map((h) => h.trim().toLowerCase());
  if (!header.includes("name")) throw new CsvError("noHeader");
  if (rows.length - 1 > MAX_ROWS) throw new CsvError("tooManyRows");
  const col = (n: string) => header.indexOf(n);

  const seen = new Set<string>();
  existing.forEach((c) => c.numbers.forEach((n) => seen.add(normalizeNumber(n.value))));

  const out: Preview = { toAdd: [], duplicates: [], invalid: [] };
  rows.slice(1).forEach((r, i) => {
    const line = i + 2;
    const get = (n: string) => (col(n) >= 0 ? (r[col(n)] ?? "").trim() : "");
    const name = get("name");
    const numbers = KINDS.map(([h, kind]) => ({ kind, value: get(h) }))
      .filter((n) => n.value && normalizeNumber(n.value))
      .map((n) => ({ ...n, value: normalizeNumber(n.value) }));
    if (!name) return void out.invalid.push({ line, reason: "name" });
    if (!numbers.length) return void out.invalid.push({ line, reason: "number" });
    if (numbers.some((n) => seen.has(n.value))) return void out.duplicates.push({ line, name });
    numbers.forEach((n) => seen.add(n.value));
    out.toAdd.push({ line, contact: { name, email: get("email"), notes: get("notes"), favorite: false, numbers } });
  });
  return out;
}
