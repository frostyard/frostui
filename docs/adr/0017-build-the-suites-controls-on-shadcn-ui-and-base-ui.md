# 0017 — Build the suite's controls on shadcn/ui and Base UI

- **Status:** Superseded by [0027](0027-remove-the-retired-suite-kit.md)
- **Date:** 2026-12-03

## Context

- **The suite's apps need many more controls than they share today.** A
  survey of every app on 2026-12-03 (Frostmail, ChairLift, the Firn GUI,
  frostnotes, frostmarks, Porter, lodge's shell, and this repository's 2
  kits) found 22 building blocks that 2 or more apps, or a planned shell,
  need. lodge-ui has 6 React primitives today. Among the 22:
  - form fields;
  - confirm dialogs, toasts and banners;
  - tabs and an autocomplete box;
  - a step list and a wizard frame;
  - shortcut help and cards.
- **Each app wrote its own.** frostmarks, frostnotes and Frostmail each
  hold their own buttons, fields, dialogs, toasts and palettes. 2 command
  palettes exist. No app has automated accessibility tests.
- **[shadcn/ui](https://ui.shadcn.com) is a set of React components that a
  project copies into its own source**, not a package it installs.
  - Its components build on a library of accessible primitives:
    [Base UI](https://base-ui.com), the default for new projects since July
    2026, or Radix UI. Every new shadcn component ships for both.
  - Some build on further libraries: cmdk for Command, TanStack Table for
    data tables, React DayPicker for the calendar, Recharts for charts.
  - Its theme is plain CSS custom properties (`--background`, `--primary`,
    `--border`, `--ring`, `--radius` and others) mapped through Tailwind
    v4's `@theme inline`.
  - It supports Tailwind v4 and React 19, which the suite's apps use.
  - Its CLI can serve a project's own registry of components.
- **The suite's look is its own**
  ([ADR-0016](0016-the-suite-draws-the-web-looks-palette.md)). It uses
  lodge-ui's tokens, at a desktop density: controls 28 pixels high and rows
  32. shadcn's defaults are larger.
- **The apps' pages allow inline style attributes** (`style-src 'unsafe-inline'`
  in Frostmail's Wails pages and in lodge's app policy). Positioned
  popovers need them.

## Decision

1. **The suite kit's controls are shadcn/ui components on Base UI.**
   - **Kept in the kit:** they are copied into `suite/web/src/controls/`,
     restyled onto the suite's tokens and density, and exported from a
     subpath of their own, `./controls`. `./react` stays lodge-ui's API,
     unchanged.
   - **Apps never copy:** an app imports a control from the kit, so every
     app draws the same control from 1 release.
   - **Our own parts:** the kit's own parts are built from these controls
     where they fit. These are the shells, the title bar, the wizard frame,
     the step list, the command center's parts and connection status.
2. **1 theme bridge.** An opt-in stylesheet, `controls.css`, sets the
   copies' variables from suite tokens. It uses a namespace of its own, so
   that no existing utility changes meaning: for example, `--ui-background`
   comes from `--bg-window` and `--ui-primary` from `--accent`. It also
   sets the radius and the control and row heights from the look's tokens.
   No component carries a color or a size of its own. The suite's token
   names stay the contract
   ([lodge ADR-0018](https://github.com/frostyard/lodge/blob/main/docs/adr/0018-a-ui-package-beside-the-client.md)).
3. **The look decides, not shadcn's defaults.** Each restyled control is
   drawn in the gallery in both schemes, and those pictures are the
   suite's reference.
   - When an app replaces its own control with the kit's, the app's pull
     request shows both. It names each difference, and the maintainer's
     merge accepts them.
   - A change of a token's value stays a look change of its own, as
     [ADR-0016](0016-the-suite-draws-the-web-looks-palette.md) decision 4
     holds.
4. **Runtime dependencies.** `./controls` depends on Base UI and on
   shadcn's helpers (the class-name helper and the animation CSS).
   - A control that needs another library brings it in with it: cmdk for
     the palette, react-resizable-panels for split panes, and later
     TanStack Table, React DayPicker or Recharts.
   - cmdk brings Radix's dialog in as its own dependency. The kit never
     uses that dialog, only cmdk's input and list inside its own Base UI
     dialog.
   - Each app installs the package's dependencies, and bundles only what
     it imports.
   - The look's CSS files, `./theme` and `./react` still need none of
     them.
5. **Upstream changes are taken by hand.** At each kit release, the
   maintainer may compare the kit's copies with shadcn's current ones and
   take a change in a pull request of its own. No tool updates them on its
   own.
6. **lodge-ui's primitives give way to shadcn's**, app by app, in each
   app's own work:
   - `Button` replaces `IconButton`.
   - `DropdownMenu` and `ContextMenu` replace `Menu`.
   - `Command` and `Dialog` replace `Prompt`.
   - `Sheet` and `Dialog` replace `Sheet`.
   - `Resizable` replaces `Splitter`.
   - `WindowControls` and its platform helpers stay the kit's own, and
     permanent.

   The other exports of `./react` stay, marked deprecated, until no app's
   `main` imports them. Their removal is a breaking change.
7. **1 command palette.** shadcn's `Command` (cmdk) is the suite's palette.
   It ranks as the MyGo kit's `Match` ranks. It takes its commands from
   sources the app supplies, which may answer later, so the kit holds no
   app's state.
8. **Every control has accessibility tests.** The kit adds a harness:
   axe-core in Vitest, with keyboard and focus-return cases. Each control
   joins the kit with its own tests.

## Consequences

- Most of the 22 controls start from code that exists and is accessible.
  The kit's own work is the restyle, the parts shadcn lacks, and the tests.
- Every app on the kit gains Base UI and the shadcn helpers as
  dependencies. Some gain cmdk and others with the controls they use.
- Frostmail's, frostnotes' and frostmarks' own controls become
  replaceable. Each app moves to the kit's controls in its own work. The
  kit does not wait for them, and their look does not change until they
  do.
- Porter and lodge's shell are plain TypeScript, without React. They take
  the look only.
- A shadcn change reaches the suite only when a maintainer takes it.

## Alternatives considered

- **Write every control ourselves:** no new dependencies, but the suite
  would write and test the hard parts itself, such as focus traps,
  positioned popovers, the autocomplete box and typeahead.
- **Lift the apps' own controls, and take shadcn copies only for new hard
  ones:** less churn in the apps, but 2 families of controls in 1 kit,
  with 2 ways of styling and testing.
- **Radix UI in place of Base UI:** fully supported too, but new shadcn
  components ship for Base UI first, and shadcn's toast now builds on it.
- **Each app runs the shadcn CLI against a registry of the kit's
  components:** each app would hold its own copies, which drift. The kit
  exists to hold one copy that every app imports.

## References

- Shapes: [design/suite.md](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/design/suite.md#controls)
- Builds on: [ADR-0015](0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
  [ADR-0016](0016-the-suite-draws-the-web-looks-palette.md)
- The survey of the apps' controls: the docs pull request that adds this
  ADR
