import { describe, expect, it } from "vitest";
import fa from "./fa";
import en from "./en";

function keys(o: object, p = ""): string[] {
  return Object.entries(o).flatMap(([k, v]) => (typeof v === "object" ? keys(v, `${p}${k}.`) : [`${p}${k}`]));
}

describe("locales", () => {
  it("fa and en have identical keys", () => {
    expect(keys(en).sort()).toEqual(keys(fa).sort());
  });
});
