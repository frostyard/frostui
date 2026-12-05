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
