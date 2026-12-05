import {
  findBinding,
  formatChord,
  type KeyBinding,
  matchesChord,
  normalizeChord,
  parseChord,
} from "@frostyard/frostui/keymap";
import { describe, expect, it } from "vitest";

const event = (key: string, init?: KeyboardEventInit) => new KeyboardEvent("keydown", { ...init, key });

describe("keymap", () => {
  it("Mod formats as Cmd on macOS and Ctrl elsewhere", () => {
    expect(formatChord("Mod + K", "macos")).toBe("Cmd + K");
    for (const platform of ["linux", "windows", "other"] as const) {
      expect(formatChord("Mod + K", platform)).toBe("Ctrl + K");
    }
  });

  it("resolves Mod against the corresponding event modifier", () => {
    const cmd = event("k", { metaKey: true });
    const ctrl = event("k", { ctrlKey: true });
    expect(matchesChord(cmd, "Mod+K", "macos")).toBe(true);
    expect(matchesChord(ctrl, "Mod+K", "macos")).toBe(false);
    expect(matchesChord(ctrl, "Mod+K", "linux")).toBe(true);
    expect(matchesChord(cmd, "Mod+K", "linux")).toBe(false);
    expect(matchesChord(ctrl, "Ctrl+K", "macos")).toBe(true);
    expect(matchesChord(cmd, "Cmd+K", "linux")).toBe(true);
    expect(matchesChord(event("k", { ctrlKey: true, metaKey: true }), "Mod+K", "macos")).toBe(false);
  });

  it("parses aliases and normalizes named keys and modifiers", () => {
    expect(parseChord(" Shift + mod + option + esc ")).toEqual({
      key: "Escape",
      modifiers: ["Alt", "Shift", "Mod"],
    });
    expect(normalizeChord("Shift + Control + Mod + left", "linux")).toEqual({
      key: "ArrowLeft",
      modifiers: ["Ctrl", "Shift"],
    });
    expect(normalizeChord({ key: "ARROWLEFT", modifiers: ["Shift", "Mod"] }, "macos")).toEqual({
      key: "ArrowLeft",
      modifiers: ["Shift", "Cmd"],
    });
    expect(matchesChord(event("ArrowLeft", { shiftKey: true }), "Shift+Left", "windows")).toBe(true);
    expect(matchesChord(event(" ", { altKey: true }), "Alt+Space", "linux")).toBe(true);
    expect(matchesChord(event("+", { shiftKey: true }), "Shift+Plus", "linux")).toBe(true);
  });

  it("matches function keys and rejects missing, extra or different modifiers", () => {
    expect(formatChord("control + f24", "windows")).toBe("Ctrl + F24");
    expect(matchesChord(event("F24", { ctrlKey: true }), "Ctrl+f24", "windows")).toBe(true);
    expect(matchesChord(event("F24"), "Ctrl+f24", "windows")).toBe(false);
    expect(matchesChord(event("F24", { ctrlKey: true, shiftKey: true }), "Ctrl+f24", "windows")).toBe(false);
    expect(matchesChord(event("F24", { altKey: true }), "Ctrl+f24", "windows")).toBe(false);
    expect(matchesChord(event("F23", { ctrlKey: true }), "Ctrl+f24", "windows")).toBe(false);
  });

  it.each(["", "Ctrl+", "Ctrl++K", "Ctrl+Control+K", "K+Shift", "mod+f25", "Hyper+K", "Ctrl+Unidentified"])(
    "rejects the malformed chord %j",
    (chord) => {
      expect(parseChord(chord)).toBeNull();
      expect(formatChord(chord, "linux")).toBe("");
    },
  );

  it("matches the emitted question mark with or without Shift", () => {
    const shifted = event("?", { code: "Slash", shiftKey: true });
    expect(matchesChord(shifted, "?", "linux"), "shifted glyph must match its symbol binding").toBe(true);
    expect(matchesChord(event("?", { code: "Minus" }), "?", "linux")).toBe(true);
    expect(matchesChord(event("?", { shiftKey: true, altKey: true }), "?", "linux")).toBe(false);
    expect(matchesChord(event("A", { shiftKey: true }), "A", "linux")).toBe(false);
    expect(matchesChord(event("?", { code: "Slash" }), "Shift+?", "linux")).toBe(false);
  });

  it.each([
    ["Shift+/", "linux", "?", "Slash", { shiftKey: true }, "/", "-"],
    ["Mod+Shift+1", "linux", "!", "Digit1", { shiftKey: true, ctrlKey: true }, "1", "&"],
    ["Mod+Shift+1", "macos", "!", "Digit1", { shiftKey: true, metaKey: true }, "1", "&"],
    ["Alt+K", "macos", "˚", "KeyK", { altKey: true }, "k", "t"],
  ] as const)("matches the layout key for %s on %s", (chord, platform, glyph, code, mods, baseKey, otherKey) => {
    const binding = { id: "command", label: "Run command", group: "App", chord };
    const shortcut = event(glyph, { code, ...mods });
    const layout = new Map([[code, baseKey]]);
    const otherLayout = new Map([[code, otherKey]]);
    expect(
      findBinding(shortcut, [binding], platform, "window", layout),
      "explicit modifier chord must match the active layout's base key",
    ).toBe(binding);
    expect(findBinding(shortcut, [binding], platform, "window", otherLayout)).toBeUndefined();
    expect(findBinding(shortcut, [binding], platform, "window")).toBeUndefined();
    expect(findBinding(shortcut, [binding], platform, "editor", layout)).toBeUndefined();
    expect(matchesChord(event(glyph, { code, ...mods, ctrlKey: !shortcut.ctrlKey }), chord, platform, layout)).toBe(
      false,
    );
    expect(matchesChord(event("Dead", { code, ...mods }), chord, platform, layout)).toBe(false);
  });

  it("does not match Enter at an IME composition boundary", () => {
    const enter = event("Enter", { code: "Enter", isComposing: false });
    const imeEnter = Object.defineProperty(event("Enter", { code: "Enter", isComposing: false }), "keyCode", {
      value: 229,
    });
    expect(matchesChord(imeEnter, "Enter", "linux"), "IME boundary Enter must not match").toBe(false);
    expect(matchesChord(enter, "Enter", "linux")).toBe(true);
  });

  it("no match during composition", () => {
    const chord = "Mod+K";
    const composing = event("k", { ctrlKey: true, isComposing: true });
    expect(matchesChord(composing, chord, "linux"), "composing key must not match").toBe(false);
    expect(matchesChord(event("k", { ctrlKey: true }), chord, "linux")).toBe(true);
  });

  const windowBinding = { id: "window", label: "Find", group: "App", chord: "Mod+F" };
  const editorBinding = {
    ...windowBinding,
    id: "editor",
    label: "Find in editor",
    scope: "editor",
  } satisfies KeyBinding;

  it("an editor scope wins over the window's", () => {
    const shortcut = event("f", { ctrlKey: true });
    expect(findBinding(shortcut, [windowBinding, editorBinding], "linux", "editor")).toBe(editorBinding);
    expect(findBinding(shortcut, [windowBinding], "linux", "editor")).toBeUndefined();
    expect(findBinding(shortcut, [editorBinding, windowBinding], "linux", "window")).toBe(windowBinding);
    expect(findBinding(shortcut, [editorBinding], "linux", "window")).toBeUndefined();
  });
});
