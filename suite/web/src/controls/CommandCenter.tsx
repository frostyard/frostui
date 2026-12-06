import { type ReactNode, useEffect, useId, useLayoutEffect, useRef, useState } from "react";
import { chordKeycaps, formatChord, type KeyChord, type KeyLayout, type KeyPlatform, matchesChord } from "../keymap.js";
import { Button } from "./Button.js";
import { CommandPalette, type CommandPaletteProps } from "./CommandPalette.js";
import { ConsoleView, type ConsoleViewProps } from "./ConsoleView.js";
import { useChrome } from "./DesktopProvider.js";
import { classes } from "./form-classes.js";
import { DropdownMenu, type DropdownMenuProps } from "./Menus.js";
import { Resizable } from "./Resizable.js";
import { SourceList, type SourceListProps } from "./SourceList.js";
import { StatusBar, type StatusBarProps } from "./StatusBar.js";
import { TitleBar } from "./TitleBar.js";
import { Toolbar, type ToolbarProps } from "./Toolbar.js";
import { Tooltip } from "./Tooltip.js";

export interface CommandCenterProps {
  brand: ReactNode;
  palette: Omit<CommandPaletteProps, "open" | "defaultOpen" | "onOpenChange" | "trigger" | "fallbackFocus">;
  paletteLabel?: string;
  actions?: ToolbarProps;
  menu: Pick<DropdownMenuProps, "label" | "items" | "onSelect">;
  rail: SourceListProps;
  railFooter?: ReactNode;
  children: ReactNode;
  console?: Omit<ConsoleViewProps, "onClose">;
  consoleResizeLabel?: string;
  status: StatusBarProps;
  shortcuts?: {
    palette?: string | KeyChord;
    console?: string | KeyChord;
    platform?: KeyPlatform;
    layout?: KeyLayout;
  };
  className?: string;
}

const editorOrModal =
  'input, textarea, select, [contenteditable]:not([contenteditable="false"]), [role="textbox"], [data-shortcut-editor], [aria-modal="true"]';

function shortcutHint(label: string, chord: string | KeyChord, platform: KeyPlatform) {
  const keys = formatChord(chord, platform);
  return keys ? `${label} (${keys})` : label;
}

function shortcutAttribute(chord: string | KeyChord, platform: KeyPlatform) {
  const names: Record<string, string> = { Ctrl: "Control", Cmd: "Meta", "+": "Plus" };
  return (
    chordKeycaps(chord, platform)
      .map((key) => names[key] ?? key)
      .join("+") || undefined
  );
}

/** The shared command-center window frame. The app supplies its pages and actions. */
export function CommandCenter({
  brand,
  palette,
  paletteLabel = "Search or run a command",
  actions,
  menu,
  rail,
  railFooter,
  children,
  console: consoleProps,
  consoleResizeLabel = "Resize console",
  status,
  shortcuts,
  className,
}: CommandCenterProps) {
  const chrome = useChrome();
  const platform = shortcuts?.platform ?? (chrome.platform === "browser" ? "other" : chrome.platform);
  const paletteChord = shortcuts?.palette ?? "Ctrl+K";
  const consoleChord = shortcuts?.console ?? "Ctrl+J";
  const layout = shortcuts?.layout;
  const hasConsole = Boolean(consoleProps);
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [consoleOpen, setConsoleOpen] = useState(false);
  const [consoleSize, setConsoleSize] = useState(30);
  const [compact, setCompact] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const paletteSlot = useRef<HTMLDivElement>(null);
  const trailing = useRef<HTMLDivElement>(null);
  const paletteTrigger = useRef<HTMLButtonElement>(null);
  const consoleButton = useRef<HTMLButtonElement>(null);
  const consolePane = useRef<HTMLDivElement>(null);
  const consoleId = useId();
  const showConsole = hasConsole && consoleOpen;
  const consoleLabel = consoleProps?.title ?? "Console";

  useLayoutEffect(() => {
    const slot = paletteSlot.current;
    const actions = trailing.current;
    const bar = slot?.parentElement;
    if (!slot || !actions || !bar) return;
    const measureRoom = () => {
      const paletteBox = slot.getBoundingClientRect();
      const actionsBox = actions.getBoundingClientRect();
      // Keep the trigger compact when the trailing controls have wrapped.
      const wrapped = actionsBox.height > 0 && actionsBox.top >= paletteBox.bottom;
      setCompact(wrapped || paletteBox.width < 180);
    };
    measureRoom();
    const observer = new ResizeObserver(measureRoom);
    observer.observe(slot);
    observer.observe(actions);
    observer.observe(bar);
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    const doc = root.current?.ownerDocument;
    const win = doc?.defaultView;
    if (!win) return;
    function onKeyDown(event: KeyboardEvent) {
      if (paletteOpen || event.defaultPrevented || event.repeat) return;
      if (event.composedPath().some((target) => target instanceof Element && target.matches(editorOrModal))) return;
      if (matchesChord(event, paletteChord, platform, layout)) {
        event.preventDefault();
        setPaletteOpen(true);
      } else if (hasConsole && matchesChord(event, consoleChord, platform, layout)) {
        event.preventDefault();
        if (consolePane.current?.contains(doc?.activeElement ?? null)) consoleButton.current?.focus();
        setConsoleOpen((open) => !open);
      }
    }
    win.addEventListener("keydown", onKeyDown);
    return () => win.removeEventListener("keydown", onKeyDown);
  }, [paletteOpen, paletteChord, platform, layout, hasConsole, consoleChord]);

  const paletteShortcut = formatChord(paletteChord, platform);
  const paletteButton = (
    <Button
      {...(compact ? { variant: "icon" as const } : { variant: "default" as const })}
      ref={paletteTrigger}
      aria-label={paletteLabel}
      aria-haspopup="dialog"
      aria-expanded={paletteOpen}
      onClick={() => setPaletteOpen(true)}
      aria-keyshortcuts={shortcutAttribute(paletteChord, platform)}
      className={compact ? undefined : "frostui-command-center-field"}
      data-palette-trigger={compact ? "compact" : "field"}
    >
      <svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true">
        <circle cx="7" cy="7" r="4" fill="none" stroke="currentColor" />
        <path d="m10 10 3 3" fill="none" stroke="currentColor" />
      </svg>
      {!compact && <span className="frostui-command-center-field-label">{paletteLabel}</span>}
      {!compact && paletteShortcut && <kbd>{paletteShortcut}</kbd>}
    </Button>
  );

  return (
    <div ref={root} className={classes("frostui-command-center", className)} data-slot="command-center">
      <TitleBar>
        <div className="frostui-command-center-top">
          <div className="frostui-command-center-brand">{brand}</div>
          <div ref={paletteSlot} className="frostui-command-center-palette">
            <Tooltip
              trigger={paletteButton}
              content={shortcutHint(palette.title ?? "Command palette", paletteChord, platform)}
            />
            <CommandPalette
              {...palette}
              fallbackFocus={paletteTrigger}
              open={paletteOpen}
              onOpenChange={(open, details) => {
                if (!details.isCanceled) setPaletteOpen(open);
              }}
            />
          </div>
          <div ref={trailing} className="frostui-command-center-actions">
            {actions && <Toolbar {...actions} />}
            {hasConsole && (
              <Tooltip
                content={shortcutHint(consoleLabel, consoleChord, platform)}
                trigger={
                  <Button
                    variant="icon"
                    ref={consoleButton}
                    aria-label={consoleLabel}
                    aria-keyshortcuts={shortcutAttribute(consoleChord, platform)}
                    aria-expanded={showConsole}
                    aria-controls={showConsole ? consoleId : undefined}
                    onClick={() => setConsoleOpen((open) => !open)}
                  >
                    <svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true">
                      <path d="M2 3h12v10H2z M4 5l2 2-2 2m4 0h3" fill="none" stroke="currentColor" />
                    </svg>
                  </Button>
                }
              />
            )}
            <DropdownMenu
              {...menu}
              trigger={
                <Button variant="icon" aria-label={menu.label} title={menu.label}>
                  <svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true">
                    <path d="M3 4h10M3 8h10M3 12h10" fill="none" stroke="currentColor" />
                  </svg>
                </Button>
              }
            />
          </div>
        </div>
      </TitleBar>
      <div className="frostui-command-center-body">
        <div className="frostui-command-center-rail">
          <SourceList {...rail} />
          {railFooter && <div className="frostui-command-center-rail-footer">{railFooter}</div>}
        </div>
        <Resizable
          className="frostui-command-center-split"
          orientation="vertical"
          onSizesChange={(sizes) => {
            if (sizes.console !== undefined) setConsoleSize(sizes.console);
          }}
          panes={[
            {
              id: "page",
              size: showConsole ? 100 - consoleSize : 100,
              minSize: 20,
              resizeLabel: consoleResizeLabel,
              children: <main className="frostui-command-center-page">{children}</main>,
            },
            ...(consoleProps && showConsole
              ? [
                  {
                    id: "console",
                    size: consoleSize,
                    minSize: 15,
                    resizeLabel: consoleResizeLabel,
                    children: (
                      <div ref={consolePane} id={consoleId} className="frostui-command-center-console">
                        <ConsoleView
                          {...consoleProps}
                          onClose={() => {
                            consoleButton.current?.focus();
                            setConsoleOpen(false);
                          }}
                        />
                      </div>
                    ),
                  },
                ]
              : []),
          ]}
        />
      </div>
      <StatusBar {...status} />
    </div>
  );
}
