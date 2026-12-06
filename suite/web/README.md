# @frostyard/frostui

The look that frostyard's apps share: the design tokens as CSS custom
properties, the Tailwind v4 theme over them, the base layer, and the React
primitives the apps use
([ui-package.md](https://github.com/frostyard/lodge/blob/main/docs/specs/ui-package.md)). Its rationale is
[ADR-0018](https://github.com/frostyard/lodge/blob/main/docs/adr/0018-a-ui-package-beside-the-client.md).

Version 0.1.0 carries frostmail's values unchanged, so that an app that
moves to it looks the same. A change to a value is a look change, and ships
as a release of its own. [CHANGELOG.md](CHANGELOG.md) lists every version.

It is ESM source with no build step, and each app's bundler compiles it. The
CSS and `./theme` import no React, icon library or Base UI code.
`./react` uses React and Lucide.

The framework-free `./desktop` entry point gives pages a browser adapter
for window chrome, menu fallback, confirmation, and close-policy fixtures.
React apps can read the adapter with `DesktopProvider`, `useDesktop` and
`useChrome` from `./controls` and pass the ref of an app-owned
`ConfirmDialog` to the provider. See the
[desktop contract](../../docs/specs/suite-web.md#desktop).

`TitleBar` from `./controls` wraps a title or toolbar inside
`DesktopProvider`. It follows the desktop's button layout and window
gestures. Import `@frostyard/frostui/controls.css` for the title bar's
styles and drag region. In a browser, the title bar shows the app's content
without caption buttons. See the
[TitleBar contract](../../docs/specs/suite-web.md#titlebar).

`PaneWorkspace` uses the title bar as the app toolbar. It shows a resizable
sidebar and panes in wide windows, and named sheet buttons in narrow ones.
See the [PaneWorkspace contract](../../docs/specs/suite-web.md#paneworkspace).

`CommandCenter` combines a title bar, command palette, page rail and
status bar with an optional resizable `ConsoleView` for app-supplied
output. See the [CommandCenter contract](../../docs/specs/suite-web.md#commandcenter)
and the [ConsoleView contract](../../docs/specs/suite-web.md#consoleview).

## How an app takes it

Pin it to a suite release, a frostui tag `suite/vX.Y.Z`, as a pnpm git
dependency in this subdirectory:

```json
"@frostyard/frostui": "github:frostyard/frostui#suite/vX.Y.Z&path:suite/web"
```

Take the newest `suite/v*` tag: the first line of
`git ls-remote --tags --refs --sort=-v:refname https://github.com/frostyard/frostui 'refs/tags/suite/v*'`,
or GitHub > frostyard/frostui > Tags. An older tag can lack what this page
describes: [CHANGELOG.md](CHANGELOG.md) says what each version added.

Between releases an app may pin a pushed frostui commit instead
(`#<commit>&path:suite/web`). Lodge's shell takes the package from its
checkout, with `link:../ui`, as it does for `client/`.

React, Lucide and React DOM are optional peers of this package. Package
managers may still install React and React DOM to satisfy Base UI's peers.
An app that imports only CSS or `./theme` bundles no React or Base UI code
through those imports. `Menu`, `Prompt` and `Sheet` with `portal` use React DOM
to render into the document body.

### CSS

Import the files in this order, after Tailwind's own layers:

```css
@import "tailwindcss"; /* or Tailwind's layers one by one, as frostnotes does */
@import "@frostyard/frostui/tokens.css";
@import "@frostyard/frostui/accents.css"; /* optional: flags, quotes, avatars */
@import "@frostyard/frostui/theme.css";
@import "@frostyard/frostui/base.css"; /* optional: the page's base layer */
@import "@frostyard/frostui/fonts.css"; /* optional: Inter, bundled */
```

- `tokens.css` is the colours, light and dark, and the density tokens
  (`--control-h`, `--row-h`, `--pad-x`, larger under a coarse pointer). Each
  text token reaches 4.5:1 on every surface
  ([ADR-0021](https://github.com/frostyard/lodge/blob/main/docs/adr/0021-the-text-tokens-reach-4-5-to-1-on-every-surface.md));
  `test/contrast.test.ts` checks it.
- `accents.css` is the domain tokens: `--flag-1` to `--flag-7`, `--quote-1`
  to `--quote-3`, `--avatar-0` to `--avatar-7`. An app that does not use
  them does not import the file.
- `theme.css` maps the tokens and the shared type roles to Tailwind
  utilities: `bg-window`, `text-secondary`, `border-separator`,
  `text-sidebar-row`, `text-reader-body`, `shadow-popover`, and the
  `narrow:` variant at `max-width: 599px`.
- `base.css` fills the page, sets 13px on 18px Inter, a focus ring, and no
  text selection.
- `fonts.css` imports `@fontsource-variable/inter`, which this package
  depends on, so the app needs no font dependency of its own.

**An app adds this line to its Tailwind entry**, because Tailwind v4 does
not scan `node_modules`:

```css
@source "../node_modules/@frostyard/frostui/src";
```

Without it, a utility that only the package's components use (`size-7`,
`bg-backdrop`) is missing from the app's CSS.

### React

```tsx
import { IconButton, Sheet, Splitter, cx, useNarrow } from "@frostyard/frostui/react";
// Also: Menu, Prompt, highlight, WindowControls, windowPlatform.
```

`Menu` is a menu at a point, or a narrow window's sheet; its rows are an
item with an icon, a check mark, keys and a disabled state, a separator, or
a submenu:

```tsx
<Menu
  label="Message"
  x={x}
  y={y}
  onSelect={(id) => run(id)}
  onClose={close}
  items={[
    { kind: "item", id: "open", label: "Open", keys: "Ctrl + O" },
    { kind: "item", id: "unread", label: "Mark as Unread", checked: unread },
    { kind: "separator" },
    { kind: "submenu", label: "Move to", items: [{ kind: "item", id: "inbox", label: "Inbox" }] },
  ]}
/>
```

A row is named by its label alone: the keys at its right are drawn for the
eye, and `aria-keyshortcuts` carries them in ARIA's form
(`Control+Shift+K`) when every part has a name there.

`IconButton` takes a label, the keys it answers to, and a lucide icon.
`Splitter` is a focusable separator that drags and moves 16px per arrow key.
`Sheet` is a modal frame: an overlay over `--backdrop`, `role="dialog"`,
Escape, and focus moved in and given back. Its defaults are a 480px frame,
a close button, an overlay that closes it and focus on the frame; an app
can change any of them:

```tsx
<Sheet
  title="Time"
  width={360}                       // a number of pixels, or a CSS length
  className="rounded-[10px]"        // classes for the frame
  titleClassName="text-[13px] font-semibold"
  showClose={false}
  closeOnOverlay={false}            // a form: only Escape or its buttons close it
  initialFocus="first"              // the first field, else the first control
  onClose={close}
>
  <input aria-label="Date" />
</Sheet>
```

A sheet that draws no heading takes `ariaLabel` instead of `title` (the type
requires one of the two); `role="alertdialog"` is for a confirmation; and
`portal` renders the sheet onto `document.body`, for a frame drawn inside a
scroll or overflow container. A portal needs react-dom, an optional peer.

```tsx
<IconButton label="Search" keys="Ctrl + F" icon={Search} onClick={openSearch} />
<Sheet title="Add a feed" description="The feed's address." onClose={close}>
  <input aria-label="Feed address" />
</Sheet>
```

`WindowControls` is the window's three buttons for an app that draws its own
title bar on the desktop. `onWindow` takes the apps' own commands, so an
app's handler can be passed as it is; `platform` is `"linux"` (the apps'
`IconButton`s, the default) or `"windows"` (flat caption buttons, 46px wide,
Close red on hover), and `windowPlatform()` reads it from the navigator:

```tsx
<WindowControls
  maximized={maximized}
  platform={windowPlatform()}
  onWindow={(command) => run(command)} // { kind: "minimize" | "toggleMaximize" | "close" }
/>
```

`Prompt` is the frame of a quick switcher, a command palette or a chooser:
a focused query field, a list that the arrows and the pointer choose from,
and a footer of keys. The app keeps its own commands, data and ranking, and
draws a row with `renderItem` (`highlight` marks the matched text):

```tsx
<Prompt<Note>
  label="Quick switcher"
  placeholder="Find or create a note…"
  query={query}
  onQuery={setQuery}
  items={results}
  itemKey={(note) => note.id}
  renderItem={(note) => <span>{highlight(note.title, note.ranges)}</span>}
  onEnter={(note, mods) => open(note, mods.ctrl)} // note is undefined for an empty list
  onClose={close}
  instructions={[
    { keys: "↵", text: "to open" },
    { keys: "esc", text: "to dismiss" },
  ]}
  emptyText="No notes found."
/>
```

### Command palette and autocomplete

Use these controls inside a `ControlsProvider`. Keep source definitions
stable across renders and give every command and option a stable ID.

```tsx
import { Button, Combobox, CommandPalette } from "@frostyard/frostui/controls";

<CommandPalette
  trigger={<Button>Open command palette</Button>}
  commands={[{ id: "export", title: "Export report", group: "File", run: exportReport }]}
  sources={searchSources}
/>

<Combobox
  label="Destination city"
  options={cityOptions}
  value={city}
  onValueChange={setCity}
/>
```

A source can call `request.reply(items)` synchronously or after its work
finishes. Use `request.signal` to cancel the work when the palette closes
or a newer query takes over, and call `request.fail(message)` for a
visible source error. The kit ranks results across sources. Focus returns
to the palette opener or the caller’s `fallbackFocus` when it is gone.

### Keyboard shortcuts

Import the framework-free key map from `@frostyard/frostui/keymap` and
the help dialog from `@frostyard/frostui/controls`. The app supplies the
platform, its bindings, the active scope and the handler.

```tsx
import { Button, ControlsProvider, ShortcutHelp } from "@frostyard/frostui/controls";
import { findBinding, type KeyBinding, type KeyPlatform } from "@frostyard/frostui/keymap";
import { useState } from "react";

const bindings = [
  { id: "help", group: "Window", label: "Show shortcuts", chord: "Mod+Shift+K" },
] satisfies readonly KeyBinding[];

function AppShortcuts({ platform }: { platform: KeyPlatform }) {
  const [open, setOpen] = useState(false);

  return (
    <ControlsProvider>
      <div onKeyDown={(event) => {
        const scope = (event.target as HTMLElement).closest("[data-editor]") ? "editor" : "window";
        if (open || event.defaultPrevented) return;
        const binding = findBinding(event.nativeEvent, bindings, platform, scope);
        if (binding?.id === "help") {
          event.preventDefault();
          setOpen(true);
        }
      }}>
        <ShortcutHelp
          title="Keyboard shortcuts"
          platform={platform}
          bindings={bindings}
          open={open}
          onOpenChange={setOpen}
          trigger={<Button>Show shortcuts</Button>}
        />
        <textarea data-editor aria-label="Editor" />
      </div>
    </ControlsProvider>
  );
}
```

Include `controls.css` after `theme.css`.
`Mod` displays and matches Cmd on macOS and Ctrl elsewhere.
When focus is in an editor, only bindings explicitly scoped to that editor
are eligible. The app can omit editor bindings so its editor handles the
keys. Composition events produce no match. See the
[web contract](../../docs/specs/suite-web.md#key-map-and-shortcuthelp)
for the chord grammar and dialog behavior.

For a runnable example, install both `suite/web` and `suite/gallery/web`
with `corepack pnpm install --frozen-lockfile`. In `suite/gallery/web`,
run `corepack pnpm exec vite` and open its local URL with
`?example=shortcut-help`. Try F8 on the trigger and in the editor to see
which scope handles it.

### The scheme and the narrow window

`@frostyard/frostui/theme` is framework-free, so the shell and Porter use
it too:

```ts
import { applyScheme, followLodge, isNarrow, onNarrowChange } from "@frostyard/frostui/theme";

const stop = followLodge(lodge); // the shell's scheme, and every change of it
applyScheme(document.documentElement, null); // back to the system's scheme
```

## Rules

1. **The CSS custom properties are the contract.** Their names are
   frostmail's, and the Tailwind utilities are the same names the apps
   already use.
2. **No preflight, and no import of `tailwindcss`.** The app owns its
   preflight (frostnotes ADR-0025), and this package never imports
   Tailwind. `test/rules.test.ts` checks it.
3. **No React in the CSS or in `./theme`.** The shell and Porter are
   vanilla TypeScript, and `test/rules.test.ts` checks it.
4. **A token change is a release.** Before 1.0, a value change is a minor
   and says so in the changelog; a new token is a minor; a removed or
   renamed token is a major.
5. **The accent is frostyard's cold blue**
   ([ADR-0019](https://github.com/frostyard/lodge/blob/main/docs/adr/0019-the-accent-is-frostyards-cold-blue.md)):
   `#2c6380` in the light and `#47b8ef` in the dark, with
   `--accent-contrast` and `--focus-ring` moving with it. A change of an
   accent value is a minor release before 1.0 and says so in the changelog.
6. **Runtime dependencies are `@fontsource-variable/inter`, Base UI and
   react-resizable-panels.**
   Only `./controls` imports the exact pins `@base-ui/react@1.9.0` and
   `react-resizable-panels@4.27.0`. React, lucide-react and react-dom are
   optional peers of this package.
7. **Every app bundles its own copy.** lodge serves each app's web build
   from disk, and no daemon serves a shared stylesheet
   ([ADR-0007](https://github.com/frostyard/lodge/blob/main/docs/adr/0007-lodge-serves-every-apps-web-build-from-disk.md)).

## Building and testing

`make suite-web-check` installs the frozen lockfile and runs Biome, the
type check and the tests. In `suite/web`, `pnpm run check` runs the same
three, and `pnpm run fmt` formats.
