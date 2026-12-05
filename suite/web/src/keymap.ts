/** The app supplies the platform, including in a browser or a test. */
export type KeyPlatform = "macos" | "linux" | "windows" | "other";

const modifierOrder = ["Ctrl", "Alt", "Shift", "Cmd", "Mod"] as const;
export type KeyModifier = (typeof modifierOrder)[number];

export interface KeyChord {
  readonly key: string;
  readonly modifiers: readonly KeyModifier[];
}

export type KeyScope = "editor" | "window";

export interface KeyBinding {
  readonly id: string;
  readonly label: string;
  readonly group: string;
  readonly chord: string | KeyChord;
  /** Defaults to window. Window bindings are unavailable in an editor. */
  readonly scope?: KeyScope;
}

type KeyEvent = Pick<KeyboardEvent, "key" | "ctrlKey" | "altKey" | "shiftKey" | "metaKey" | "isComposing">;

const modifierAliases = new Map<string, KeyModifier>([
  ["ctrl", "Ctrl"],
  ["control", "Ctrl"],
  ["alt", "Alt"],
  ["option", "Alt"],
  ["shift", "Shift"],
  ["cmd", "Cmd"],
  ["command", "Cmd"],
  ["meta", "Cmd"],
  ["mod", "Mod"],
]);

const namedKeys = new Map(
  [
    "ArrowDown",
    "ArrowLeft",
    "ArrowRight",
    "ArrowUp",
    "Backspace",
    "CapsLock",
    "ContextMenu",
    "Delete",
    "End",
    "Enter",
    "Escape",
    "Home",
    "Insert",
    "NumLock",
    "PageDown",
    "PageUp",
    "Pause",
    "PrintScreen",
    "ScrollLock",
    "Space",
    "Tab",
  ].map((key) => [key.toLowerCase(), key]),
);
for (const [alias, key] of [
  ["down", "ArrowDown"],
  ["left", "ArrowLeft"],
  ["right", "ArrowRight"],
  ["up", "ArrowUp"],
  ["del", "Delete"],
  ["esc", "Escape"],
  ["return", "Enter"],
  ["spacebar", "Space"],
  ["plus", "+"],
] as const) {
  namedKeys.set(alias, key);
}

function canonicalKey(key: string): string | null {
  if (key === " ") return "Space";
  const lower = key.normalize().toLowerCase();
  const named = namedKeys.get(lower);
  if (named !== undefined) return named;
  if (/^f(?:[1-9]|1[0-9]|2[0-4])$/.test(lower)) return lower.toUpperCase();
  return /^\S$/u.test(lower) ? lower : null;
}

/** Parse one plus-separated chord. Mod is preserved until a platform is supplied. */
export function parseChord(source: string): KeyChord | null {
  const parts = source.split("+").map((part) => part.trim());
  const key = canonicalKey(parts.pop() ?? "");
  if (!key) return null;

  const modifiers = new Set<KeyModifier>();
  for (const part of parts) {
    const modifier = modifierAliases.get(part.toLowerCase());
    if (!modifier || modifiers.has(modifier)) return null;
    modifiers.add(modifier);
  }
  return { key, modifiers: modifierOrder.filter((modifier) => modifiers.has(modifier)) };
}

/** Resolve Mod and put the distinct modifiers in display and match order. */
export function normalizeChord(source: string | KeyChord, platform: KeyPlatform): KeyChord | null {
  const chord = typeof source === "string" ? parseChord(source) : source;
  if (!chord) return null;
  const key = canonicalKey(chord.key);
  if (!key) return null;
  const mod = platform === "macos" ? "Cmd" : "Ctrl";
  const modifiers = new Set<KeyModifier>(chord.modifiers.map((modifier) => (modifier === "Mod" ? mod : modifier)));
  return { key, modifiers: modifierOrder.filter((modifier) => modifiers.has(modifier)) };
}

/** Return one display label per keycap, or an empty array for an invalid chord. */
export function chordKeycaps(source: string | KeyChord, platform: KeyPlatform): string[] {
  const chord = normalizeChord(source, platform);
  if (!chord) return [];
  const key = [...chord.key].length === 1 ? chord.key.toUpperCase() : chord.key;
  return [...chord.modifiers, key];
}

/** Format a chord for display, or return an empty string if invalid. */
export function formatChord(source: string | KeyChord, platform: KeyPlatform): string {
  return chordKeycaps(source, platform).join(" + ");
}

/** Match KeyboardEvent.key and the exact modifier flags for this platform. */
export function matchesChord(event: KeyEvent, source: string | KeyChord, platform: KeyPlatform): boolean {
  if (event.isComposing) return false;
  const chord = normalizeChord(source, platform);
  if (!chord || canonicalKey(event.key) !== chord.key) return false;
  return (
    event.ctrlKey === chord.modifiers.includes("Ctrl") &&
    event.altKey === chord.modifiers.includes("Alt") &&
    event.shiftKey === chord.modifiers.includes("Shift") &&
    event.metaKey === chord.modifiers.includes("Cmd")
  );
}

/** Return the first matching binding in the active scope, without dispatching it. */
export function findBinding<T extends KeyBinding>(
  event: KeyEvent,
  bindings: readonly T[],
  platform: KeyPlatform,
  scope: KeyScope,
): T | undefined {
  return bindings.find(
    (binding) => (binding.scope ?? "window") === scope && matchesChord(event, binding.chord, platform),
  );
}
