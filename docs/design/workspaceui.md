# workspaceui: the kit for NSGo apps

Living document. Rationale: [ADR-0014](../adr/0014-hold-the-nsgo-kit-as-a-second-module.md).
Contracts: [specs/workspaceui.md](../specs/workspaceui.md).
Retired from active development by [ADR-0024](../adr/0024-keep-native-tools-on-mygo-and-frostmail-on-wails.md); no new features.
The module and its gallery remain in the repository. The legacy checks
cover Linux and js/wasm ([ADR-0025](../adr/0025-target-linux-desktops-and-browsers.md)).
Built in: [WorkspaceUI plan](../plans/workspaceui.md).

## Overview

`workspaceui/` is a second Go module in this repository,
`github.com/frostyard/frostui/workspaceui`. It composes
[NSGo](https://github.com/nsgo-dev/nsgo)'s themed controls into a window
for NSGo apps. An app supplies destinations, content and actions; the kit
lays them out. The MyGo kit at the repository's root ([frostui](frostui.md))
and this module share no code.

```
NSGo app
  └─ workspaceui ──► NSGo (core, base, ui, desktop, icons/lucide)

frostui (root module) ──► MyGo        no import in either direction
```

## Design

The module is one package:

| File | Parts |
| --- | --- |
| `shell.go` | `Shell`, the window: a resizable navigation sidebar (NSGo's `ui.SidebarShell`), the content, an optional `Inspector` at the right and an auxiliary panel beside the content, with a one-pane layout for narrow windows. `PaneWidths` and `OnWidthsChange` let an app keep the panes' widths, and `Inspector.Open` and `OnOpenChange` the right panel's state. `Page`, `Row` and `Stack` lay content out. |
| `sidebar.go` | `BranchLabel` and `ChildLabel`, the content of a group row and of its indented children in the navigation. |
| `sections.go` | `Section` (a disclosure with a count), `Card`, `InspectorGroup` and `InspectorRow`. |
| `conversation.go` | `Conversation`, `Message` and `ConversationEntries`, over NSGo's chat view. |
| `explorer.go` | `FileExplorer`: a tree beside its preview, whose width an app keeps with `OnTreeWidthChange`. |
| `window.go` | `KeepWindow`: the window's size and place, kept in the app's storage. |
| `notice.go` | `Notice`: one dismissible message over the window. |
| `theme.go` | `Theme`, the Frostyard look as an NSGo theme with a dark and a light palette; `Apply`, which sets it and registers Inter; `Frame`, the window's root view, which sets the font family. `fonts/` holds Inter's upright variable file. |
| `colors.go` | `ColorsOf` and `Tone`: the Frostyard colors NSGo has no role for (the chrome, the panel, the chosen row's fill, the label, each tone's fill and line). |
| `appearance.go` | `AppearanceChoice`: the System, Light or Dark setting, as a segmented control. |
| `pipeline.go` | `Pipeline`: the stages of a run as columns of steps, each step showing its state in words and with its own mark (NSGo's spinner while it runs), a failed step's error, and an optional overall bar. `PipelineState`, `PipelineStep` and `PipelineStage` are its inputs. |
| `space.go` | The spacing steps (`SpaceXS` to `SpaceXL`) and `Indent`, a tree row's inset by its depth; `Heading`, the type of a document's headings by level. |
| `parts.go` | The parts NSGo has no control for, and the content of its rows: `NavLabel` (a sidebar row's icon, name and count), `SummaryRow` (a list row of a sender, a subject and a preview), `SoftRows` (the rows' hover and chosen fills), `Banner`, `EmptyState`, `DialogPanel` (a floating panel's opaque ground), `ConnectionItem` and `SearchField`. |

`workspaceui/gallery/` is a third module, an app: the standard window on
fixture mail, and a page for each family of controls (colors and type,
flags and a page and sizes, buttons and toolbars, fields and forms, rows
and marks, dialogs and menus, search and trees and popovers, settings). It
is where a change of the look is drawn and accepted before an app takes
it. Its picture tours keep 32 pictures in
`workspaceui/gallery/comparison/linux`, each view in both themes.

Every part reads its colors from the current theme, so it follows the
desktop's light and dark appearance. An app takes the look with one call
at its root and one view around its content:

```go
func root(cx *core.Scope) core.Node {
	_ = workspaceui.Apply(cx) // the theme, and Inter
	return workspaceui.Frame(workspaceui.Shell{...})
}
```

NSGo's controls then draw Frostyard's colors, since the palettes set
NSGo's own roles; a kit part or an app reads the other colors with
`ColorsOf(cx)`, inside a `StyleFunc`. `Theme.Sans` reaches only classes
(`font-sans`), so `Frame` sets the family for the views inside it. An app
that keeps the user's choice of appearance calls `cx.SetAppearance` after
`Apply`, and shows the choice with `AppearanceChoice`.

On Linux, `Shell` keeps the system's title bar: NSGo's GTK backend draws
no window controls and resizes no window under a hidden one (ADR-0014).

## Using the parts

The gallery is the working reference for the parts it draws; the targets in
[the gallery note](#operational-notes) open it and run its tours. Each link
below opens the gallery source that draws the part: the standard window, or
one page per family (`page_colors.go`, `page_buttons.go`, `page_fields.go`,
`page_rows.go`, `page_overlays.go`, `page_more.go`, `page_settings.go`). A
part the gallery does not draw yet says so in its row.

| Part | Use it when | Gallery |
| --- | --- | --- |
| `Shell` | An app needs its whole window: navigation, content, an optional inspector and auxiliary panel. It owns the panes' widths and the narrow layout. | [the standard window](../../workspaceui/gallery/window.go), [the gallery's own shell](../../workspaceui/gallery/main.go) |
| `Page` | Every page of content: the scrolling column at most 920 wide, centred, with its padding. | [the gallery's pages](../../workspaceui/gallery/main.go) |
| `Row`, `Stack` | Gap 8 between a page's blocks; `Row` wraps and centres on the cross axis. | [the colors and type page](../../workspaceui/gallery/page_colors.go), [the rows and marks page](../../workspaceui/gallery/page_rows.go) |
| `Heading` | A heading inside a document the app draws, such as a note. App chrome takes NSGo's type styles instead. | [the flags, a page and sizes page](../../workspaceui/gallery/page_colors.go) |
| `ColorsOf`, `Tone` | A color NSGo has no role for: the chrome, the panel, the chosen row's fill, a tone's fill and line. Read them inside a `StyleFunc`. | [the colors and type page](../../workspaceui/gallery/page_colors.go) |
| `SpaceXS` to `SpaceXL` | Every padding and gap, in place of a number: 4 beside a mark, 8 at a pane's edge, 12 between blocks, 16 in a reading pane, 24 for a page. | [the flags, a page and sizes page](../../workspaceui/gallery/page_colors.go) |
| `Indent` | A tree or outline row's leading inset by its depth. | no gallery example yet |
| `PageFrame` | A page that is not the app's own, such as a message: the sender's ground inside a hairline, in both themes. | [the flags, a page and sizes page](../../workspaceui/gallery/page_colors.go) |
| `AppearanceChoice` | The System, Light or Dark setting in a toolbar or a settings row. It applies the choice at once; the app saves it in `OnChange`. | [the standard window](../../workspaceui/gallery/main.go), [the settings page](../../workspaceui/gallery/page_settings.go), [the fields and forms page](../../workspaceui/gallery/page_fields.go) |
| `ConnectionItem` | One line of connection state at the sidebar's foot, such as "Local" or a server's name. | [the standard window](../../workspaceui/gallery/window.go), [the gallery's own shell](../../workspaceui/gallery/main.go) |
| `NavLabel` | The content of a navigation row: icon, name and count, with `Tint` for a flag's row. | [the rows and marks page](../../workspaceui/gallery/rows.go), [the flags, a page and sizes page](../../workspaceui/gallery/page_colors.go) |
| `SummaryRow` | The content of a list row of things with a sender or an owner: the unread dot, the avatar, the title with its date, the subject with its marks and the preview. `Scale` follows an app's text size. | [the rows and marks page](../../workspaceui/gallery/rows.go), [the flags, a page and sizes page](../../workspaceui/gallery/page_colors.go) |
| `SoftRows` | The rows' hover and chosen fills for NSGo's list, with the text's colors kept. | [the rows and marks page](../../workspaceui/gallery/page_rows.go), [the standard window](../../workspaceui/gallery/window.go) |
| `BranchLabel` | The content of a navigation group's row: a disclosure chevron when `Expanded` is set, the icon and name, and a `Trailing` node. | no gallery example yet |
| `ChildLabel` | The content of a child row below the first level: the indent by `Depth` and the guide back to the parent's icon, `Last` ending it at the final child. | no gallery example yet |
| `Banner` | Something a pane has to say about its content, such as blocked remote images or a failed send. It belongs inside a pane; `Notice` is for the app's own messages over the window. | [the dialogs and menus page](../../workspaceui/gallery/page_overlays.go), [the standard window](../../workspaceui/gallery/window.go) |
| `EmptyState` | A pane with nothing in it: an icon, a title, a hint and its action buttons in a centred row. | [the search, trees and popovers page](../../workspaceui/gallery/page_more.go), [the rows and marks page](../../workspaceui/gallery/page_rows.go), [the standard window](../../workspaceui/gallery/window.go) |
| `DialogPanel` | The opaque ground of anything that floats over the window: a dialog, an alert, the command palette, a popover or a toast, with NSGo's control on top. | [the dialogs and menus page](../../workspaceui/gallery/page_overlays.go), [the search, trees and popovers page](../../workspaceui/gallery/page_more.go) |
| `SearchField` | A search field inside a pane, with its keys while empty and its clear button while it holds text. | [the search, trees and popovers page](../../workspaceui/gallery/page_more.go), [the standard window](../../workspaceui/gallery/window.go) |
| `Pipeline` | A run of stages and steps, such as an update or an install: each step shows its state in words and with its own mark, a failed one its error. It draws what it is given and runs nothing. | [a pipeline](../../workspaceui/gallery/page_pipeline.go) |
| `Section`, `Card`, `InspectorGroup`, `InspectorRow` | Long reference content: cards grouped under a disclosure whose content is built only while open, and a labelled value with its actions in the right panel. | no gallery example yet |
| `Conversation`, `Message`, `ConversationEntries` | A transcript the app feeds: the scroll-following chat view, one message in the incoming or outgoing layout, and its entries. | no gallery example yet |
| `FileExplorer` | A folder tree beside a preview, with the tree's width kept by the app. | no gallery example yet |
| `Notice` | One dismissible message over the workspace, for the app itself rather than a pane's content. | no gallery example yet |
| `KeepWindow` | Once, at the root: the window's size and place, kept in the app's storage. A browser's window is left alone. | no gallery example yet |

The canonical table of needs and the control each takes is the spec's
[control map](../specs/workspaceui.md#the-control-map). A row marked "no
gallery example yet" has no page in the gallery today.

## Operational notes

- **The AppearanceChoice label, measured.** NSGo draws a segmented tab's
  unselected label at `Alpha(text, 0.6)` (`ui/tabs.go`, `tabLook`); on the
  light appearances' track that rendered at 3.70 to 4.17:1 in the gallery's
  three placements, under WCAG AA's 4.5:1 for the small text (frostui#93).
  Each of `AppearanceChoice`'s three labels now colours itself through its
  option content: the chosen label keeps NSGo's text colour and an unselected
  one takes `appearanceLabelAlphaLight` (`0.72`) in the light appearance or
  NSGo's 0.6 in the dark one. A `TabStyle` cannot do this: it is a static
  style, so after a switch it would keep the colour of the appearance it was
  built in. The per-label style reads the appearance shown, and leaves the
  selected label, the thumb, the focus ring, keyboard and press behaviour
  alone. A switch keeps the tab views' IDs, so the tested tab is not
  remounted; the tests assert the selection and the callbacks `OnChange`
  receives, and measure no focus.
  That rendering is checked by two modeled tests in regular CI:
  `TestAppearanceChoiceLabelContrast` in `workspaceui/theme_test.go` composes
  the palettes' alphas over each placement's ground, and
  `TestAppearanceChoiceLabelStylesAcrossSwitches` in
  `workspaceui/appearance_test.go` reads the labels' reactive styles through a
  switch. The native pixel check is a separate, manually run measurement:
  `TestAppearanceChoiceLabelContrast` in
  `workspaceui/gallery/appearance_contrast_test.go`. It needs real pixels, so
  it requires the native target and skips headless, and no gate runs it; from
  the repository root:
  `cd workspaceui/gallery && env -u WAYLAND_DISPLAY GDK_BACKEND=x11
  XDG_SESSION_TYPE=x11 XDG_CONFIG_DIRS=/etc/xdg:$(pwd -P)/testdata/xdg
  xvfb-run -a -s "-screen 0 1600x1200x24" go tool nsgo test -target linux
  -run TestAppearanceChoiceLabelContrast .` It samples each label's own frame
  (background is the modal colour there; the glyph is the most frequent colour
  that repeats at least 3 times at least half the maximum colour distance away,
  with a total colour tie-break; a frame of one colour fails as no ink), and
  requires 4.5:1 in light and a 5.0:1 tolerance in dark, below the measured
  dark values. The sampled colour is a representative rendered core of the
  glyph, not the palette's value: in the recorded GTK runs the header's Actions
  and the settings page's item sample cores that include tinted subpixel
  values, such as `#7a5577`, and the fields page's label samples a different
  core, such as `#49525c`. Measured before and after (light before:
  header 3.7099/3.7032,
  fields 4.1686/4.1647, settings 3.7099/3.7032 across wide/compact; after:
  header 5.1521/5.1396, fields 6.0170/6.0288, settings 5.1521/5.1396; dark
  before and after, unchanged: header 5.2741/5.3188, fields 5.5333/5.5380,
  settings 5.2741/5.3188). GTK 4 under Xvfb, X11, Inter, scale 1; two captures
  agree exactly.
- **The gallery on the web.** `make gallery-pictures-web` runs the tours
  in a headless Chromium (`NSGO_BROWSER` names one) and writes
  `workspaceui/gallery/comparison/web`, which git ignores: its 30 pictures
  are 2560 by 1640 and 6.9 MB. A tour is one test for each theme, since
  on the web target only the first app a test process starts writes its
  pictures.
- **The gallery.** `make gallery` opens it in a window. `make
  gallery-live` runs its tours in a GTK 4 window under Xvfb, and `make
  gallery-pictures` takes the kept pictures again; a change of the look
  commits its changed pictures. The targets set `GDK_BACKEND=x11`: without
  it GTK opens the windows on a Wayland desktop even under `xvfb-run`. Two
  takes of the pictures give the same bytes; a control that animates (a
  busy button's spinner) is left out of them for that reason. `go build`
  in the gallery's directory writes a binary named `gallery`, which git
  ignores.
- **Gates.** The Makefile's `MODULES` lists the three modules, and `make
  verify`, `make ci` and `make cross` run each step in each. The gallery's
  tours run headless there; no gate runs them in a real window. The module's
  tests run headless on NSGo's `nsgotest`, with no display.
- **Guards.** `workspaceui/imports_test.go` holds the module's imports and
  its one direct requirement. The root's guards (`internal/repocheck`)
  skip a directory with a go.mod of its own, so they do not read this
  module, and the root's pinned API list does not cover it.
- **Releases.** Tags are `workspaceui/vX.Y.Z`; the first is
  `workspaceui/v0.1.0`. The maintainer runs `make bump-workspaceui`, which
  takes the next version from svu, or the one `VERSION` names. `make bump`
  reads `v*` tags only.
- **Fonts.** `Apply` hands Inter's bytes to the platform
  (`Scope.RegisterFont`); a headless test registers nothing. The file adds
  about 0.9 MB to an app's binary, the web build's included.
- **After an NSGo bump**, read its release notes for `ui.SidebarShell`,
  the title bar on Linux and the theme's roles before merging.

## References

- Rationale: [ADR-0014](../adr/0014-hold-the-nsgo-kit-as-a-second-module.md)
- Contracts: [specs/workspaceui.md](../specs/workspaceui.md)
- Built in: [the workspaceui plan](../plans/workspaceui.md), Phase 0
