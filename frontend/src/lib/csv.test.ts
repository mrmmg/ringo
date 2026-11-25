import { describe, expect, it } from "vitest";
import { parseCsv, previewCsv } from "./csv";
import type { Contact } from "@/stores/contacts";

const existing: Contact[] = [{ id: "1", name: "A", email: "", notes: "", favorite: false, numbers: [{ kind: "extension", value: "104" }] }];

describe("csv", () => {
  it("handles BOM, quotes, newlines and ; delimiter", () => {
    const r = parseCsv('﻿name;notes\n"A; B";"line1\nline2"\n');
    expect(r).toEqual([["name", "notes"], ["A; B", "line1\nline2"]]);
  });
  it("skips duplicates incl. Persian digits and repeats in file", () => {
    const p = previewCsv("name,mobile\nX,۱۰۴\nY,0912\nZ,0912\n,555\nW,\n", existing);
    expect(p.toAdd.map((x) => x.contact.name)).toEqual(["Y"]);
    expect(p.duplicates.map((d) => d.line)).toEqual([2, 4]);
    expect(p.invalid.map((d) => d.line)).toEqual([5, 6]);
  });
  it("rejects a missing header", () => {
    expect(() => previewCsv("foo,bar\n1,2", [])).toThrow();
  });
  it("accepts number as alias of mobile", () => {
    expect(previewCsv("name,number\nQ,0935", []).toAdd[0].contact.numbers[0].kind).toBe("mobile");
  });
});
