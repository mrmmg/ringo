import { describe, expect, it } from "vitest";
import { digits, formatDuration, formatTime, sameDay, toAsciiDigits } from "./format";

describe("format", () => {
  it("converts digits to ASCII", () => {
    expect(toAsciiDigits("۱۰۴ ٠٩")).toBe("104 09");
  });
  it("shows Persian digits only in fa", () => {
    expect(digits("102", "fa")).toBe("۱۰۲");
    expect(digits("۱۰۲", "en")).toBe("102");
  });
  it("renders times in the configured zone", () => {
    const d = new Date("2026-01-01T21:45:00Z");
    expect(formatTime(d, "en", "UTC")).toBe("21:45");
    expect(formatTime(d, "en", "Asia/Tehran")).toBe("01:15");
  });
  it("groups days by the configured zone", () => {
    const late = new Date("2026-01-01T20:30:00Z"); // 00:00 Jan 2 in Tehran
    const morning = new Date("2026-01-02T05:00:00Z"); // 08:30 Jan 2 in Tehran
    expect(sameDay(late, morning, "UTC")).toBe(false);
    expect(sameDay(late, morning, "Asia/Tehran")).toBe(true);
  });
  it("formats durations", () => {
    expect(formatDuration(134, "en")).toBe("02:14");
    expect(formatDuration(134, "fa")).toBe("۰۲:۱۴");
  });
});
