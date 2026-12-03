# Plan: The suite kit for apps on Wails

This plan builds the suite kit in `suite/`
([design](../design/suite.md),
[ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
[ADR-0016](../adr/0016-the-suite-draws-the-web-looks-palette.md),
[ADR-0017](../adr/0017-build-the-suites-controls-on-shadcn-ui-and-base-ui.md)).
It serves the org's priority of moving the GUI apps to one toolkit, now
Wails v3.

It runs in this order:
1. it moves lodge's UI package here, and lodge, frostnotes, frostmarks,
   Porter and Frostmail re-pin to it
   ([lodge ADR-0027](https://github.com/frostyard/lodge/blob/main/docs/adr/0027-the-ui-package-moves-to-frostui.md));
2. it builds the controls on shadcn/ui and Base UI, and then the 3 shells;
3. it builds Linux's desktop integration, and Frostmail's Wails client
   moves onto it;
4. it adds Windows and macOS.

Porting ChairLift and the Firn GUI, and each app's move from its own
controls to the kit's, are plans and work of their own.

Each phase ends with a tag that the maintainer cuts. No step tags.

## Phase 1 — The look moves here (medium)

- `suite/web` is lodge-ui 0.7.0 with its history, as
  `@frostyard/frostui`. The Go module starts with its guards and no API
  ([design: the look](../design/suite.md#the-look),
  [versions and gates](../design/suite.md#versions-and-gates)).
- The 5 users re-pin. Each shows that its built CSS is unchanged.
  lodge's `ui/` ends with a pointer release, and then leaves lodge.
- **Done when:** `git ls-remote` shows `suite/v0.8.0`, and in each of
  lodge, frostnotes, frostmarks, Porter and Frostmail, the lockfile
  resolves `@frostyard/frostui` at that tag. Each re-pin's PR shows a CSS
  diff that is empty. lodge's `main` has no `ui/`, and its required checks
  no longer name `ui-check`.

| Step | Repo | Work | Stop condition | Size | Depends on |
| --- | --- | --- | --- | --- | --- |
| P1-S1 | frostyard/frostui | Import lodge `ui/` into `suite/web/`.<br>**History:** `git filter-repo --subdirectory-filter ui --to-subdirectory-filter suite/web` on lodge `main` at a named commit (recorded in the PR body), merged as unrelated history. lodge is not changed.<br>**Package:** renamed to `@frostyard/frostui`, version `0.8.0`, with lodge-ui's exports, files and peers unchanged. Its CHANGELOG continues with a 0.8.0 entry ("moved from lodge; no change"). LICENSE and NOTICE come along.<br>**Spec:** move lodge's `docs/specs/ui-package.md` to `docs/specs/suite-web.md`, with its rules unchanged and its links rewritten.<br>**Gate:** add `make suite-web-check` (Biome, tsc, Vitest, in `suite/web`, with mise's Node) and a CI job of its own, SHA-pinned with `permissions: {}`.<br>**Status:** set ADR-0015, ADR-0016 and ADR-0017 to Accepted, dated the merge of this plan's PR.<br>**Must not change:** the root module's gates, or any token value. | `make suite-web-check` green: lodge-ui's tests, the contrast test included. `TestExportsMatchLodgeUI070` compares the package's shipped files, its export map and `./react`'s exported names with lodge `ui/v0.7.0`'s, and they are equal. The development tools may differ: lodge's `main` has newer ones. The PR body names the lodge commit imported. | M | – |
| P1-S2 | frostyard/frostui | **The Go module `suite/`** (`github.com/frostyard/frostui/suite`): `go.mod` and a `doc.go`. `suite/imports_test.go` holds the import rule of ADR-0015 decision 7, with fixtures.<br>**Make:** a `SUITE_MODULES` list with its own tidy, vet, lint and test loop, inside `make verify` and `make ci`. The root's `CGO_ENABLED=0`, js/wasm and cross loops and `TestCrossTargetsAreListedEverywhere` keep the legacy modules.<br>**Tags:** `make bump-suite` (VERSION required for the first tag; after it, `svu next` over `suite/v*` with the commits under `suite/`). `.svu.yml` and `make bump` stay `v*`-only. `TestSuiteVersionParity` checks that `suite/web/package.json`'s version equals the top heading of `suite/web/CHANGELOG.md`.<br>**Repository files:**<br>- `.github/dependabot.yml`: `/suite` in the gomod entry, and an npm entry with `/suite/web`;<br>- `.github/risk-paths.json`: `suite/go.mod`, `suite/go.sum`, `suite/imports_test.go`, `suite/web/package.json` and its lock at L2 (`governance:`);<br>- AGENTS.md's scope clauses for 3 kits, and SECURITY.md's supported series. | `make ci` green with `suite/` in it, and the legacy loops unchanged (the diff shows no module added to them). `TestSuiteVersionParity` fails on a mismatched fixture. `make bump-suite` without VERSION refuses while no `suite/v*` tag exists. | M | P1-S1 |
| P1-S3 | frostyard/frostui | Ask Brian to tag `suite/v0.8.0` (`make bump-suite VERSION=suite/v0.8.0`) on the merge commit of P1-S2. | Tag observed. In a clean temporary directory, these resolve that tag's commit: `go list -m github.com/frostyard/frostui/suite@v0.8.0`, and `pnpm add github:frostyard/frostui#suite/v0.8.0&path:suite/web`. | S | P1-S2 |
| P1-S4 | frostyard/lodge | **lodge's shell re-pins:** `shell/package.json` takes `github:frostyard/frostui#suite/v0.8.0&path:suite/web` in place of `link:../ui`, and its imports are renamed. Drop `../ui` from `shell/vite.config.ts`'s file-system allow in this step. `ui/`, `make ui-check` and its CI job stay. | `make shell-check` green, with the raw-token theme-color test passing against the pinned package. `make shell-build`'s CSS is byte-equal to `main`'s, after content-hash names are removed (the diff is in the PR body). The snapshot `.deb` builds. | S | P1-S3 |
| P1-S5 | frostyard/frostnotes | **`app/` re-pins:** the package, its lock and its imports, with `@source` paths renamed where used. | The app's checks green. The built CSS is byte-equal to `main`'s, after content-hash names are removed (the diff is in the PR body). | S | P1-S3 |
| P1-S6 | frostyard/frostmarks | **`web/` re-pins**, as P1-S5. | The same evidence as P1-S5, plus `make ci` green. | S | P1-S3 |
| P1-S7 | frostyard/porter | **`web/` re-pins** (CSS only), as P1-S5. | The same evidence as P1-S5. | S | P1-S3 |
| P1-S8 | frostyard/frostmail | **`cmd/frostmail-wails/frontend` re-pins**: the package, its frozen lock, its imports and its `@source` paths only. No shell code moves. If the Flatpak already holds the Wails client (plan 0020 Phase 4 is done), the UI artifact path of frostmail ADR-0067 runs again: `frontend/dist` from the frozen lock outside the sandbox, then the network-disabled Flatpak build that embeds it. | `make wails-ui-check` green. `make wails-ui`'s CSS is byte-equal to `main`'s, after content-hash names are removed, with the same toolchain. If Phase 4 is done, the Flatpak workflow's offline build passes on the PR. | S | P1-S3 |
| P1-S9 | frostyard/lodge | **The pointer release:** `ui/README.md`, `ui/CHANGELOG.md` (a 0.7.1 entry) and `ui/package.json`'s version, naming the new home. Nothing else in `ui/` changes. Then ask Brian to tag `ui/v0.7.1`. | `make ui-check` green. The diff touches only those 3 files. Tag `ui/v0.7.1` observed. | S | P1-S3 |
| P1-S10 | frostyard/lodge | **Remove `ui/`.** This takes out:<br>- `make ui-check` and its CI job;<br>- `/ui` from Dependabot's npm entry;<br>- `ui/`'s lines in AGENTS.md (the 4 series become 3), the PR template and the Makefile.<br>`docs/specs/ui-package.md` becomes an indexed page that points to frostui's `docs/specs/suite-web.md`. It keeps every heading that a lodge doc links to (`#tokens`, `#rules` and the others), each pointing to its section there. Links to removed `ui/` files are rewritten. ADR-0018's status names ADR-0027 for its home and tags.<br>**Order:**<br>1. The PR is opened with the `lodge-ui (make ui-check)` job still in place and green.<br>2. Brian removes that context from both rulesets of `main` and reads them back.<br>3. A commit then drops the job, and the PR merges. | `make ci` green. `internal/repocheck` passes: every relative link and fragment resolves. Each of lodge, frostnotes, frostmarks, Porter and Frostmail has no `@frostyard/lodge-ui` in its manifests, lockfiles or imports, checked in a checkout of its default branch at a recorded commit (the table is in the PR body). Brian's ruleset read-back is in the PR before the job's removal merges. | M | P1-S4, P1-S5, P1-S6, P1-S7, P1-S8, P1-S9 |

## Phase 2 — The ground for the controls (medium)

- `controls.css`, the theme bridge, and the `./controls` subpath on Base
  UI. The test harness. The 2 look releases that the controls need. The
  gallery as a Wails app
  ([design: controls](../design/suite.md#controls)).
- **Done when:** `make suite-live` opens the gallery in a real GTK 4 window
  under Xvfb, showing `Button` in each variant, in both schemes, with
  pictures kept. A look-only fixture app's production bundle holds no
  React, Base UI or Wails code. Tag `suite/v0.9.0` is observed.

| Step | Repo | Work | Stop condition | Size | Depends on |
| --- | --- | --- | --- | --- | --- |
| P2-S1 | frostyard/frostui | **The bridge and the harness.**<br>**Bridge:** `suite/web/src/controls.css`, the `--ui-*` namespace and the `@theme inline` map ([design](../design/suite.md#controls)). It never redefines an existing utility.<br>**Subpath:** `./controls`. Base UI is pinned, and its CSP provider is set to inject no style element. A portal container carries `data-theme`.<br>**Provenance:** `src/controls/UPSTREAM.md` (shadcn's style, revision and component IDs) and `LICENSES/` (shadcn MIT, Base UI MIT).<br>**First control:** `Button` (default, primary, quiet, danger, icon), copied from shadcn's Base UI registry and rewritten to the namespace.<br>**Harness:** Vitest on happy-dom, axe-core (a development dependency), fake timers and reduced motion.<br>**Fixture:** `fixtures/look-only`, an app that imports only the CSS and `./theme`. | `make suite-web-check` green, with these tests:<br>- `bridge: every --ui variable used by a copy is defined`, which fails on a fixture copy that uses an unmapped variable;<br>- `bridge: copies hold no raw color or size`;<br>- `bridge: existing utilities keep their meaning` (`--color-primary` and `--accent` unchanged);<br>- `harness: axe catches a known violation`;<br>- `Button: keyboard and focus`;<br>- `look-only bundle has no react, base-ui or wails code`. | M | P1-S3 |
| P2-S2 | frostyard/frostui | **The look releases** that the controls need. The tokens:<br>- `--danger`, `--warning` and `--success`, with their `-contrast` pairs;<br>- `--radius-control`, at the value that today's controls draw;<br>- `--text-tertiary` brought to 4.5:1 on `--accent`, in both schemes.<br>CHANGELOG entries as look changes. | The contrast test covers each new pair, and the tertiary-on-accent pair, at 4.5:1 or above in both schemes. The PR body shows a before-and-after picture of Frostmail's message row on the accent. | S | P2-S1 |
| P2-S3 | frostyard/frostui | **The gallery**, `suite/gallery`: a Wails v3 app and a module of its own, never tagged, with `replace ../` and its web part linked to `../web`. It shows each `./controls` export in both schemes and in its states, with deterministic fonts, scale and input.<br>**Targets:** `make suite-live` (Xvfb, a D-Bus session, `GDK_BACKEND=x11`) and its pictures in `suite/gallery/pictures/linux`.<br>**CI:** a Linux job with cgo, GTK 4 and WebKitGTK 6.0, plus Windows and macOS jobs that build the gallery and run the tests.<br>**Repository files:** `/suite/gallery` joins Dependabot's gomod and npm entries, and the gallery's manifests become L2. | `make suite-live` green in CI's Linux job, with its pictures committed. The gallery runs under Frostmail's Wails page policy and, in a second run, lodge's app policy, with no violation in WebKitGTK's console. The Windows and macOS jobs build. | M | P2-S1 |
| P2-S4 | frostyard/frostui | Ask Brian to tag `suite/v0.9.0`. | Tag observed. | S | P2-S2, P2-S3 |

## Phase 3 — The controls (large)

- Every row of the [controls table](../design/suite.md#controls) except the
  wizard frame, which comes in Phase 4. Each is copied from shadcn's Base
  UI registry where the table names one, rewritten to the namespace,
  recorded in `UPSTREAM.md`, and drawn in the gallery.
- Each control's tests cover axe, its keyboard path (open, move, choose,
  dismiss) and the focus's return, also when the trigger is gone. Any
  real-window case of its own runs in `make suite-live`.
- **Done when:** the gallery's pictures show every control of the table in
  both schemes and their states, under Xvfb. Tag `suite/v0.10.0` is
  observed.

| Step | Repo | Work | Stop condition | Size | Depends on |
| --- | --- | --- | --- | --- | --- |
| P3-S1 | frostyard/frostui | **Forms:** Input, TextArea, Select, Checkbox, Switch, RadioGroup, and Field (label, description, error, invalid). | Each control's axe, keyboard and focus tests. `Field: error is announced and linked by aria-describedby`. Gallery pictures. | M | P2-S4 |
| P3-S2 | frostyard/frostui | **Overlays:** Dialog, Sheet, Drawer, Tooltip, and DropdownMenu and ContextMenu (browser).<br>**ConfirmDialog**, on Alert Dialog, with:<br>- a busy state, during which a second request waits in a queue;<br>- an error kept in the dialog;<br>- cancel as the default.<br>Portals mount in the kit container. | `ConfirmDialog: a second request waits while the first is busy`, `ConfirmDialog: an error stays and the dialog stays open`, `Dialog: focus returns when the trigger unmounts`, and a nested dialog with Escape. `make suite-live`: a dialog traps focus and makes the page inert in WebKitGTK. | M | P2-S4 |
| P3-S3 | frostyard/frostui | **Feedback:**<br>- Toast, with an action, a countdown that pauses on hover and focus, and an announcement;<br>- Alert as a banner and an inline error with Retry;<br>- Empty, Loading and Problem states;<br>- Spinner, Progress, Badge, Avatar;<br>- CodeBlock (text and Copy, no highlighter). | `Toast: countdown pauses on hover and focus`, `Toast: action runs once`, `Toast: is announced politely`, `Progress: determinate has aria-valuenow`. Gallery pictures. | M | P2-S4 |
| P3-S4 | frostyard/frostui | **Navigation:**<br>- Tabs and ToggleGroup;<br>- SearchField, an Input Group with clear;<br>- Resizable, with react-resizable-panels pinned; sizes come from the app and changes go back to it;<br>- SourceList, on Sidebar: sections, items and counts, controlled. | `Tabs: arrow keys move and activate`, `Resizable: keyboard resize and min sizes from props`, `SourceList: selection is controlled`. Gallery pictures, narrow included. | M | P2-S4 |
| P3-S5 | frostyard/frostui | **The palette and the autocomplete.**<br>`CommandPalette`: cmdk's input and list (pinned) inside the kit's Base UI dialog. Ranking is `match.ts`, a port of the MyGo kit's `Match` and `Filter`, with `shouldFilter={false}` so that cmdk never re-sorts. Sources follow `PaletteSource` (stable IDs, a query ID, an answer now or later), with loading, error and empty states.<br>`Combobox`: shadcn's Base UI Combobox. | `match: golden fixtures equal the MyGo kit's` (fixtures shared with `palette_rank_test.go`), `palette: a stale answer is dropped`, `palette: Enter runs the highlighted command`, and `Combobox: typeahead and keyboard choose`. `cmdk's Dialog is not imported` (an import check). | M | P2-S4 |
| P3-S6 | frostyard/frostui | **Content:**<br>- Card, PageHeader, SectionHeader, KeyValues, SwitchRow, CommandRow, Collapsible;<br>- SettingsLayout, with a page list and search over titles, subtitles, keywords and values: whole words, as the MyGo kit's;<br>- Toolbar, which fits its width (from Frostmail's `fit.ts`). | `SettingsLayout: a search finds a setting on another page`, `Toolbar: actions overflow into a menu as the width shrinks`, `SwitchRow: role switch and label`. Gallery pictures. | M | P3-S1, P3-S2 |
| P3-S7 | frostyard/frostui | **The key map**, `keymap.ts`:<br>- a pure API that parses, normalizes, formats and matches chords;<br>- `Mod` is Cmd on macOS and Ctrl elsewhere;<br>- named keys and function keys;<br>- scopes, where an editor scope and an input method's composition never fire;<br>- a `ShortcutHelp` dialog over Kbd.<br>Apps install their own handlers. | `keymap: Mod formats as Cmd on macOS and Ctrl elsewhere`, `keymap: no match during composition`, `keymap: an editor scope wins over the window's`, and `ShortcutHelp: lists the app's bindings by group`. | M | P3-S2 |
| P3-S8 | frostyard/frostui | **Status:**<br>- StepList, with steps waiting, running, done, failed and skipped, and timers;<br>- ConnectionStatus and a connecting screen;<br>- StatusBar items. | `StepList: a running step shows its elapsed time` (fake clock), and `ConnectionStatus: offline and reconnecting are announced`. Gallery pictures. | M | P3-S3 |
| P3-S9 | frostyard/frostui | Ask Brian to tag `suite/v0.10.0`. | Tag observed. | S | P3-S1, P3-S2, P3-S3, P3-S4, P3-S5, P3-S6, P3-S7, P3-S8 |

## Phase 4 — The shells (medium)

- The title bar, the pane workspace, the command center with its Go job
  queue, and the wizard frame
  ([design: shells](../design/suite.md#shells),
  [jobs](../design/suite.md#jobs)). In the gallery they run with
  `./desktop`'s browser defaults until Phase 5.
- **Done when:** the gallery shows a pane workspace, a command center with
  a pretend job running in its console and status bar, and a 4-page
  wizard, each in both schemes, under Xvfb. Tag `suite/v0.11.0` is
  observed.

| Step | Repo | Work | Stop condition | Size | Depends on |
| --- | --- | --- | --- | --- | --- |
| P4-S1 | frostyard/frostui | **`TitleBar`**: the window buttons by `chrome`'s layout, a double click, a drag region except over controls, and no buttons outside a Wails window.<br>**`PaneWorkspace`**: the title bar is the toolbar, with a sidebar and panes on Resizable, which turn into sheets when narrow. | `TitleBar: buttons follow the chrome layout` (fixtures: GNOME's close-only, `:minimize,maximize,close`, left-side), and `PaneWorkspace: narrow turns panes into sheets`. Gallery pictures. | M | P3-S9 |
| P4-S2 | frostyard/frostui | **`CommandCenter`**, after the MyGo kit's shell: a top bar (brand, palette field, actions, main menu), a rail with counts and a footer, the page area, a console split, and a status bar. Ctrl+K and Ctrl+J are defaults the app can change. The palette field gives way when narrow (ADR-0009). Includes `ConsoleView`: filters by level and text, follow, copy, clear. | `CommandCenter: Ctrl+K opens the palette and the app can rebind it`, `CommandCenter: narrow turns the palette field compact`, and `ConsoleView: filters by level and text`. Gallery pictures. | M | P3-S9 |
| P4-S3 | frostyard/frostui | **`suite/jobs`** (Go) and its page side.<br>Go: a serial queue with the MyGo kit's semantics: batches, `CancelAll` sparing an unstoppable job, a recovered panic, and console lines with levels.<br>Events: a snapshot when a page opens, then events with sequence numbers; a gap asks for a snapshot. `JobCard` shows them. | Go: `TestJobsRunInOrder`, `TestCancelAllSparesUnstoppable`, `TestPanicIsTheJobsError`, `TestSnapshotThenSequencedEvents` and `TestGapAsksForSnapshot`, run with `-race`. Web: `JobCard shows a running job's progress`. | M | P3-S9 |
| P4-S4 | frostyard/frostui | **`Wizard`**: a step rail, a page header, a footer with Back and Next, step dots and a hero. The app validates each page (`canAdvance`, with the reason shown). A running step blocks Back and Next. | `Wizard: Next waits for validation and shows its reason`, `Wizard: Back keeps entered values`, `Wizard: a running step disables Back and Next`, and `Wizard: keyboard moves through the footer`. Gallery pictures of 4 pages. | M | P3-S9 |
| P4-S5 | frostyard/frostui | **The gallery's tours** of the 3 shells: a pretend job in the command center, run with `suite/jobs`; a 4-page wizard; and a pane workspace. | `make suite-live` green with the tours' pictures. | S | P4-S1, P4-S2, P4-S3, P4-S4 |
| P4-S6 | frostyard/frostui | Ask Brian to tag `suite/v0.11.0`. | Tag observed. | S | P4-S5 |

## Phase 5 — Linux's desktop, and Frostmail on it (large)

- `suite/desktop`, `suite/bridge` and `./desktop`, from Frostmail's Wails
  client ([design: desktop integration](../design/suite.md#desktop-integration),
  [the bridge](../design/suite.md#the-bridge)). Then Frostmail's client
  imports them.
- This phase starts after Frostmail's Flatpak holds its Wails client
  ([frostmail plan 0020](https://github.com/frostyard/frostmail/blob/main/docs/plans/0020-the-wails-client.md),
  Phase 4, done).
- **Done when:** Frostmail's Wails client, built on the phase's tag, shows
  plan 0020 Phase 1's observations again in the development machine under
  Xvfb:
  - fixture mail in the reader;
  - a compose window opened as a window with Ctrl+N;
  - a GTK popover menu whose choice acts;
  - a double click on the title bar that maximizes;
  - `TestHostileMailInTheFrame` passing.

  The gallery also shows a window that refuses to close, with its reason,
  under Xvfb.

| Step | Repo | Work | Stop condition | Size | Depends on |
| --- | --- | --- | --- | --- | --- |
| P5-S1 | frostyard/frostui | **`suite/desktop` core.**<br>`desktop.New(Options)`. The options are the ID, labels, CSD on or off, the development URL, WebKit workarounds, the window-state path, roles, quit participants and timeout, and tray and notification callbacks. The kit reads no environment.<br>**Windows by role:** URL, size, one or many, and `closesWith`.<br>**Single instance**, with a second launch's arguments handed to the first.<br>**Kept size:** `windowState{width, height, maximized}`, as Frostmail's `window.json`.<br>**Page policy:** the CSP from app sources, navigation on the app's origin, and app routes mounted with their own policy.<br>**Opener:** `http`, `https` and `mailto` plus the app's list, after a press.<br>Ported from Frostmail's `main.go`, `windows.go`, `windowstate.go` and `assets.go`, with their tests. | `TestRoleWindowsOpenOnceOrMany`, `TestClosesWith`, `TestSecondLaunchArgs`, `TestWindowStateReadsFrostmailsFile`, `TestPolicyAddsNeverRemoves`, `TestAppRouteKeepsItsPolicy` and `TestOpenerRefusesUnlistedSchemes`. `make ci` green. | M | P4-S6, and frostmail plan 0020 Phase 4 done |
| P5-S2 | frostyard/frostui | **Linux's native side**, cgo in `*_linux.go`. This covers:<br>- the client-side frame, and the decoration layout and double-click setting;<br>- the compositor's window menu, and GTK popover menus with their choice and their close;<br>- the settings portal's accent and scheme (godbus);<br>- WebKitGTK's spelling languages and its navigation-policy hook.<br>It comes from Frostmail's `native_linux.go` and `chrome.go`, with a `native_other.go` fallback. A platform file exports nothing.<br>Risk paths: the cgo files at L2, with the same category as the root's `*_linux.go` entries. | Unit: `TestButtonsFromLayout`, `TestDoubleClickSetting` and `TestAccentHex`. `make suite-live`: in the gallery, a GTK popover menu's choice reaches the page, and a double click maximizes (`xprop` shows both `_NET_WM_STATE_MAXIMIZED` atoms). | M | P5-S1 |
| P5-S3 | frostyard/frostui | **The `Desktop` service and `./desktop`.**<br>Methods called by name, with `TestDesktopMethodNames` holding the Go and TS lists together. The calls:<br>- window commands, `chrome` and its changes, `popupMenu`;<br>- open and save dialogs;<br>- `ask` and `warn`, typed affirm or cancel, cancel by default. Outside Wails, the app's ConfirmDialog answers.<br>`./desktop` loads `@wailsio/runtime` only in a Wails window and uses no state library. `useChrome` goes in `./controls`. | `TestDesktopMethodNames`, `ask: cancel is the default and Escape cancels`, `ask: outside Wails it uses the app's dialog and never affirms itself`, `./desktop does not load @wailsio/runtime in a browser` (bundle check), and `accent: picks the contrast color at 4.5:1 or keeps the kit's accent`. | M | P5-S2 |
| P5-S4 | frostyard/frostui | **The rest of the service:**<br>- the tray and close-to-tray, with the menu, count and click as callbacks;<br>- notifications, with app IDs and click;<br>- file drop, opt-in per role, as a typed event to that window only;<br>- launch by desktop ID from the app's allow-list (Linux);<br>- the scheme override: kept by the app, applied to every window, reset to the desktop's, with lodge's setting winning in its frame. | `TestFileDropOnlyToOptedInRole`, `TestLaunchRefusesUnlistedID`, `TestSchemeOverrideReachesEveryWindow`, `TestNoTrayHostMeansCloseQuits`, and `TestNotificationClickCarriesAppID`. | M | P5-S3 |
| P5-S5 | frostyard/frostui | **Quit and close, and the bridge.**<br>Close: refusal is gated by role. Requests carry an ID and their kind (title bar, compositor, dependent, app quit, system quit). A quit closes none until all have agreed. A timeout is a refusal, a gone window has agreed, and hiding to the tray asks nothing.<br>`suite/bridge`: the app's dialer per window, line framing with a maximum, both directions, teardown on close, and no reconnect. | `TestQuitClosesNoneUntilAllAgree`, `TestTimeoutIsRefusal`, `TestStaleAnswerIgnored`, `TestTrayHideAsksNothing`, `TestBridgeClosesWithWindow`, `TestBridgeRefusesOverlongLine` and `TestBridgeIsolatesWindows`, with `-race`. `make suite-live`: the gallery's window refuses a close and shows its reason. | M | P5-S4 |
| P5-S6 | frostyard/frostui | Ask Brian to tag `suite/v0.12.0`. | Tag observed. | S | P5-S5 |
| P5-S7 | frostyard/frostmail | **Frostmail's Go side moves to the kit, behind an adapter.**<br>**Pins:** `cmd/frostmail-wails` requires `suite` v0.12.0, and `frontend` pins `suite/v0.12.0` in the same PR. It passes its options to `desktop.New`.<br>**Deletes what moved:** the window and role core, the window state, the page policy core, the native side, chrome, quit coordination, and the bridge's framing.<br>**Keeps:** mail parts and their policy, its roles and payloads, its maild dialer, credentials and greeting, notifications' routing, and its bound `Shell` for mail methods.<br>**Adapter:** `Shell`'s generic methods (window commands, `chrome`, menus, dialogs) delegate to the kit's. The `frostmail:quitting` event and `QuitSaved(ok)` map to the kit's quit requests, with the request ID carried inside the Go side. So today's page works unchanged.<br>**Quit rules kept:**<br>- a compose window agrees only after a durable save;<br>- a failed or timed-out save refuses the quit, and no window closes early;<br>- an old answer cannot approve a new request;<br>- a compose window's own Close Without Saving, confirmed by the user, stays separate from an app or system quit.<br>**Flatpak:** the Go sources are regenerated for the new module. | `make wails-test` and `make wails-live` green, `TestHostileMailInTheFrame` included. Quit tests:<br>- `TestQuitWaitsForEverySave` and `TestQuitIsHeldByAnUnsavedDraft`, unchanged;<br>- new `TestQuitRefusedWhenASaveFails`, `TestQuitRefusedOnTimeoutAndNoWindowCloses` and `TestStaleQuitAnswerIgnored`, with 2 compose windows;<br>- `TestQuitWaitsForADelayedLodgeSave`, with a delayed fake lodge connection.<br>`TestSuitePinsMatch` checks that `go.mod`'s suite version equals `package.json`'s tag. The Flatpak workflow's offline build passes with the regenerated Go sources. | M | P5-S6 |
| P5-S8 | frostyard/frostmail | **Frostmail's page side moves to the kit, and the adapter goes.** `frontend` takes `./desktop` and `TitleBar` from the kit, and deletes the moved parts of `src/shell`. `boot.ts`, `role.ts` and the mail command map stay. Its `ask` callers move to the kit's typed `ask`, and the quit reply to the kit's request ID. The P5-S7 adapter is removed.<br>**File drop keeps both of today's modes:**<br>- **native paths:** only when maild is local and the app is outside the Flatpak (`windows.go`, `fileDrop: !g.Remote && !g.Flatpak`). The compose role opts in, and the page takes the kit's file-drop event;<br>- **bytes:** with remote maild, in the Flatpak, or in a browser, the compose window takes the web view's files, and no native interception runs.<br>Each drop is delivered once. A drag inside the page is not a file drop.<br>**Flatpak:** the UI artifact path runs again. | `make wails-ui-check` green, with `ComposeDrop.flatpak.test.tsx` and `ComposeDrop.remote.test.tsx` (bytes, no native event) unchanged, and a new `ComposeDrop.native.test.tsx` (paths, through the kit's event, delivered once). `ComposeWindow.quit.test.tsx` answers the kit's request ID, and an old ID is ignored. The P5-S7 quit tests pass with no adapter in the tree. Plan 0020 Phase 1's observations, in a development machine under Xvfb: compose opens as a window with Ctrl+N, a popover menu's choice acts, and a double click maximizes. Pictures in the PR body. The Flatpak workflow's offline build passes. | M | P5-S7 |

## Phase 6 — Windows and macOS (medium)

- First find out what Wails can hold on WebView2 and WKWebView. Then
  build each platform's column of the
  [platform table](../design/suite.md#desktop-integration).
- **Done when:** Brian runs the gallery on his own Mac and Windows
  machines and sees these, recorded with pictures in the step's PR:
  - the window buttons where the platform puts them;
  - the platform's menus;
  - the system's accent followed;
  - a link that opens only after the opener's check.

  Tag `suite/v0.13.0` is observed.

| Step | Repo | Work | Stop condition | Size | Depends on |
| --- | --- | --- | --- | --- | --- |
| P6-S1 | frostyard/frostui | **Spike** (its code is not kept): on hosted Windows and macOS runners, which pinned Wails v3 APIs hold the page policy? That is navigation on the app's origin, refused new windows, the opener's check, and the CSP header, on WebView2 and WKWebView. | A report in the PR body (then closed): each rule, the API that holds it or "none", and the test run's evidence. | S | P5-S6 |
| P6-S2 | frostyard/frostui | **Windows:**<br>- a frameless window with the system's resize border;<br>- caption buttons drawn by the page (`WindowControls` `windows`);<br>- Wails' context menus;<br>- the system's accent and scheme;<br>- the page policy as P6-S1 found it, with its own file only where Wails has none. | The Windows CI job runs the policy tests: `TestNavigationStaysOnAppOrigin`, `TestNewWindowRefused` and `TestOpenerRefusesUnlistedSchemes`. The gallery builds as a CI artifact. | M | P6-S1 |
| P6-S3 | frostyard/frostui | **macOS:**<br>- a hidden, inset title bar with the system's traffic lights;<br>- `Mod` as Cmd;<br>- Wails' context menus;<br>- the system's accent and scheme;<br>- the page policy as P6-S1 found it. | The macOS CI job runs the same policy tests. The gallery builds as a CI artifact. | M | P6-S1 |
| P6-S4 | frostyard/frostui | **Brian's check:** a checklist in `suite/gallery/README.md` for a real machine, and the PR that records it, with the CI artifacts' links. | **Manual check by Brian** on his Mac and Windows machines: the checklist's items, with pictures added to the PR. | S | P6-S2, P6-S3 |
| P6-S5 | frostyard/frostui | Ask Brian to tag `suite/v0.13.0`. | Tag observed. | S | P6-S4 |

## Later / ideas

- **Each app moves to `./controls`**, in its own work: Frostmail's own
  controls, frostnotes and frostmarks. Each adoption PR shows before and
  after, and names the differences.
- **Removing `./react`'s deprecated exports** is a breaking tag, once no
  app's `main` imports them.
- **The ports:** ChairLift, onto the command center and the wizard, and
  the Firn GUI, onto the wizard. Each is a plan of its own. Firn's needs
  are a check that WebKitGTK 6.0 and GTK 4 work on the installer media,
  and its kiosk mode.
- **One-app controls join with their app's plan:** a data table, charts,
  a tree, a date picker, a diff view, a find bar, a chat view.
- **A high-contrast block**, `prefers-contrast: more`, as a look change.
- **Retiring `workspaceui`** after Frostmail's NSGo client is removed, and
  the MyGo kit after ChairLift and Firn move. Each is an ADR.

## Open questions

None. The design's questions were answered before this plan.

## References

- Implements: [design/suite.md](../design/suite.md), and `specs/suite-web.md`
  once P1-S1 moves it here
- Decisions: [ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
  [ADR-0016](../adr/0016-the-suite-draws-the-web-looks-palette.md),
  [ADR-0017](../adr/0017-build-the-suites-controls-on-shadcn-ui-and-base-ui.md),
  [lodge ADR-0027](https://github.com/frostyard/lodge/blob/main/docs/adr/0027-the-ui-package-moves-to-frostui.md)
- Waits on: [frostmail plan 0020](https://github.com/frostyard/frostmail/blob/main/docs/plans/0020-the-wails-client.md),
  Phase 4
