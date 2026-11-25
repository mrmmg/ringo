import { describe, expect, it } from "vitest";
import { digits, formatDuration, toAsciiDigits } from "./format";

describe("format", () => {
  it("converts digits to ASCII", () => {
    expect(toAsciiDigits("۱۰۴ ٠٩")).toBe("104 09");
  });
  it("shows Persian digits only in fa", () => {
    expect(digits("102", "fa")).toBe("۱۰۲");
    expect(digits("۱۰۲", "en")).toBe("102");
  });
  it("formats durations", () => {
    expect(formatDuration(134, "en")).toBe("02:14");
    expect(formatDuration(134, "fa")).toBe("۰۲:۱۴");
  });
});
