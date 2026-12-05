# Changelog

Every release of `@frostyard/frostui`, newest first. Before 1.0, a token
value change is a minor and is named here; a new token is a minor; a removed
or renamed token is a major ([the spec](https://github.com/frostyard/lodge/blob/main/docs/specs/ui-package.md#rules)).
Dates are the commits' dates. From 0.8.0 a release is a suite tag
`suite/vX.Y.Z`; before it, a lodge tag `ui/vX.Y.Z`.

## Unreleased

### Added

- `./controls` adds Resizable with app-supplied pane percentages, named
  keyboard handles and resize requests, and SourceList with labeled
  sections, item counts and app-owned selection. Resizable uses the exact
  MIT-licensed react-resizable-panels 4.27.0 pin. The package ships its
  license in `LICENSES/react-resizable-panels.txt`.

## 0.9.0 (2026-12-04)

### Added

- Opt-in `./controls.css` bridge and `./controls` entry point for Base UI.
  The bridge maps control styles to suite tokens, and the provider keeps
  portals in the app theme. Base UI stays outside the CSS and `./theme`
  import graph. Installing the package adds `@base-ui/react` 1.9.0. The
  package manager may resolve Base UI's required React and React DOM
  peers even for look-only use. The package ships the Base UI and shadcn
  MIT notices in `LICENSES/base-ui.txt` and `LICENSES/shadcn-ui.txt`.
  ([#132](https://github.com/frostyard/frostui/pull/132))
- Accessibility tests run axe-core over rendered controls and their
  portals. A production bundle test checks that look-only imports exclude
  React, Base UI and Wails.
  ([#134](https://github.com/frostyard/frostui/pull/134))
- `--danger`, `--warning` and `--success`, each with a `-contrast`
  foreground for text on that color.
- `--accent-contrast-muted` for secondary and tertiary text on the
  suite accent, and `--radius-control` for the existing default control
  radius. Released token values are unchanged.
  ([#137](https://github.com/frostyard/frostui/pull/137))
- Shared Base UI `Button` with default, primary, quiet, danger and icon
  variants, native form semantics and visible keyboard focus.
  ([#139](https://github.com/frostyard/frostui/pull/139))
- Linux Wails gallery with light and dark real-window captures and
  WebKitGTK content-policy checks for Frostmail and Lodge.
  ([#140](https://github.com/frostyard/frostui/pull/140))
- Hosted Windows and macOS jobs vet and test the suite modules and build
  the production Wails gallery and Vite frontend. Real-window verification
  covers WebKitGTK on Linux. WebView2 and WKWebView runtime verification
  is outside the native build checks.
  ([#144](https://github.com/frostyard/frostui/pull/144))

## 0.8.0 (2026-12-03)

- Moved from lodge: the package is `@frostyard/frostui` in frostui's
  `suite/web`, released with the suite as `suite/v0.8.0`. The look, every
  export path, the React API and the token values are 0.7.0's, unchanged;
  an app changes only the dependency's name and source. Lodge's MIT
  `LICENSE` and the Inter OFL-1.1 `NOTICE` now ship with the package.

## 0.7.0 (2026-11-10)

- The text tokens reach a contrast of 4.5:1 on each of the four surfaces,
  in the light and in the dark, as WCAG 2.x asks of body text
  ([ADR-0021](https://github.com/frostyard/lodge/blob/main/docs/adr/0021-the-text-tokens-reach-4-5-to-1-on-every-surface.md)).
  `--text-secondary` is `#5b5b60` in the light (was `#6e6e73`) and
  `#aaaaaf` in the dark (was `#a1a1a6`); `--text-tertiary` is `#6c6c71` in
  the light (was `#a1a1a6`) and `#95959a` in the dark (was `#6e6e73`). The
  lowest of the new ratios is 4.67:1. `--text-primary` keeps its value: its
  lowest ratio is 12.80:1.
- `--text-secondary` moves with `--text-tertiary`, because the old
  secondary was 4.54:1 on the light sidebar, so a tertiary at 4.5:1 or more
  had no room below it. Both schemes now keep a step of about 1.29:1
  between secondary and tertiary, and primary > secondary > tertiary holds
  on every surface.
- `test/contrast.test.ts` computes each ratio and fails under 4.5:1, naming
  the scheme, the token, the surface and the ratio.
- A token value change only; no class name and no component changed. Before
  1.0 such a change is a minor. `--badge-text` keeps its value and its old
  contrast.

## 0.6.1 (2026-11-08)

- `Menu` is bounded to the window: the popup and each submenu get a maximum
  height of the window's height less 4px at each edge, and scroll, so a long
  menu no longer runs out of the window. The arrow keys scroll the
  highlighted row into view, which needs no focus. An app can drop its own
  workaround for a menu taller than the window.

## 0.6.0 (2026-10-22)

- `WindowControls`: the window's 3 buttons, Minimize, Maximize or Restore,
  and Close, which frostmail and frostnotes drew each their own way. The
  default platform, `"linux"`, draws what they drew (a `flex shrink-0
  items-center gap-1` row of 28px `IconButton`s), so an app that moves to it
  looks the same. `platform="windows"` draws flat caption buttons, 46px wide
  and the row's height, with Windows' own red (`#c42b1c`) for Close on hover.
  `WindowCommand`, `WindowPlatform` and `windowPlatform()` come with it.
- `Prompt`, from frostnotes: the shared modal frame of a quick switcher, a
  command palette and a chooser, with `highlight`, `PromptMods`,
  `PromptInstruction` and `PromptRange`. The footer's size is written out
  (`text-[11px]/[14px]`) because `text-status` is frostnotes' type role, not
  the package's. It portals onto the body, so it needs react-dom.

## 0.5.0 (2026-10-21)

- The accent is frostyard's cold blue
  ([ADR-0019](https://github.com/frostyard/lodge/blob/main/docs/adr/0019-the-accent-is-frostyards-cold-blue.md)): a
  value change of `--accent`, `--accent-contrast` and `--focus-ring`, light
  and dark. `--flag-5` keeps its own value. Tokens only; no class or
  component changed.

## 0.4.0 (2026-10-21)

- `Sheet` takes `ariaLabel` to be named without a heading (the type requires
  a `title` or an `ariaLabel`), `role` (`"dialog"` or `"alertdialog"`) and
  `portal` (render onto the body, for a frame inside a scroll or overflow
  container). Every default is 0.3.0's behaviour.
- A `Menu` row is named by its label alone; `aria-keyshortcuts` carries its
  keys in ARIA's form when each part has a name there.

## 0.3.0 (2026-10-21)

- `Menu`: frostmail's context menu and frostnotes' menu merged into one. It
  has items (with an icon, a check mark, keys and a disabled state),
  separators and submenus, the keyboard, an outside press that closes it,
  focus that goes in and returns, and the narrow window's sheet form. It
  portals onto the body, so react-dom is an optional peer.

## 0.2.0 (2026-10-21)

- `Sheet` options: `width`, `className`, `showClose`, `closeOnOverlay`,
  `initialFocus` and `titleClassName`. Every default is 0.1.0's behaviour.

## 0.1.0 (2026-10-21)

- The first release: the design tokens (frostmail's values, unchanged), the
  Tailwind v4 theme over them, the base layer, Inter, `./theme`, and the
  React primitives `IconButton`, `Splitter`, `Sheet`, `useNarrow` and `cx`.
