import { describe, expect, it } from "vitest";
import { dialKeyOf, isCtrl, keyOf } from "./shortcuts";

const ev = (init: KeyboardEventInit) => new KeyboardEvent("keydown", init);

describe("keyOf", () => {
  it("Ctrl+K still resolves to k on a Persian layout", () => {
    expect(keyOf(ev({ key: "ل", code: "KeyK", ctrlKey: true }))).toBe("k");
  });
  it("trusts the typed character on a Latin layout", () => {
    expect(keyOf(ev({ key: "k", code: "KeyK" }))).toBe("k");
    expect(keyOf(ev({ key: "K", code: "KeyK", shiftKey: true }))).toBe("k");
    expect(keyOf(ev({ key: "t", code: "KeyK" }))).toBe("t"); // Dvorak: that physical key is T
  });
  it("passes named keys through", () => {
    expect(keyOf(ev({ key: "Enter", code: "Enter" }))).toBe("Enter");
  });
});

describe("dialKeyOf", () => {
  it("reads top-row and numpad digits by physical key", () => {
    expect(dialKeyOf(ev({ key: "۵", code: "Digit5" }))).toBe("5"); // Persian digit typed
    expect(dialKeyOf(ev({ key: "7", code: "Numpad7" }))).toBe("7");
    expect(dialKeyOf(ev({ key: "Home", code: "Numpad7" }))).toBe("7"); // NumLock off
  });
  it("maps * # +", () => {
    expect(dialKeyOf(ev({ key: "#", code: "Digit3", shiftKey: true }))).toBe("#");
    expect(dialKeyOf(ev({ key: "*", code: "Digit8", shiftKey: true }))).toBe("*");
    expect(dialKeyOf(ev({ key: "*", code: "NumpadMultiply" }))).toBe("*");
    expect(dialKeyOf(ev({ key: "+", code: "NumpadAdd" }))).toBe("+");
    expect(dialKeyOf(ev({ key: "+", code: "Equal", shiftKey: true }))).toBe("+");
  });
  it("ignores everything else", () => {
    expect(dialKeyOf(ev({ key: "a", code: "KeyA" }))).toBeNull();
    expect(dialKeyOf(ev({ key: "!", code: "Digit1", shiftKey: true }))).toBeNull();
    expect(dialKeyOf(ev({ key: "Enter", code: "Enter" }))).toBeNull();
  });
});

describe("isCtrl", () => {
  it("accepts Ctrl or Cmd but not AltGr", () => {
    expect(isCtrl(ev({ ctrlKey: true }))).toBe(true);
    expect(isCtrl(ev({ metaKey: true }))).toBe(true);
    expect(isCtrl(ev({ ctrlKey: true, altKey: true }))).toBe(false);
    expect(isCtrl(ev({}))).toBe(false);
  });
});
