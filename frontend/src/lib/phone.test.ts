import { expect, it } from "vitest";
import { normalizeNumber } from "./phone";

it("normalizes like the Go side", () => {
  expect(normalizeNumber("۱۰۴")).toBe("104");
  expect(normalizeNumber("0912 345-6789")).toBe("09123456789");
  expect(normalizeNumber("0098 21")).toBe("+9821");
  expect(normalizeNumber("+98 (21)")).toBe("+9821");
});
