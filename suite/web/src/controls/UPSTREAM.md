# Controls upstream

The source for the copies is shadcn/ui's **Base UI / Nova** style at
revision `4057453399be6b9737a1645da46a78acc415c93a`. The immutable
[Base UI registry](https://github.com/shadcn-ui/ui/tree/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base)
holds the components, and the [Nova stylesheet](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/styles/style-nova.css)
holds their style rules. See the upstream [MIT license](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/LICENSE.md).

The runtime is `@base-ui/react@1.9.0`
([source and MIT license](https://github.com/mui/base-ui/tree/ad7ecda5296b0295b41a51ecb01fce6204acd099)).
Both license texts ship in [LICENSES](../../LICENSES/).

## Button

Registry ID `button`, style `base-nova`, at
[`apps/v4/registry/bases/base/ui/button.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/button.tsx).
The [Nova style rules](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/styles/style-nova.css)
at the same revision supply the variant and size reference.

- Kept the Base UI primitive, button slot, layout and disabled styling.
  A native button is the root, with `type="button"` by default and native
  submit and reset available explicitly.
- Replaced CVA and `cn` with local classes. The neutral default is based
  on Nova's outline, primary on its default, quiet on its ghost, danger
  on its destructive treatment, and icon on a square quiet button.
- Restyled the variants with the suite bridge, including a filled danger
  with its paired foreground and the suite's visible focus outline.
  Suite typography, control height, padding and radius set the density.
  The icon variant takes an explicit accessible name and a caller-sized icon.

## Forms

The registry IDs below use style `base-nova` at the revision above.

| Registry ID   | Immutable source under `apps/v4/registry/bases/base/ui`                                                                                           |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| `input`       | [`input.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/input.tsx)             |
| `textarea`    | [`textarea.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/textarea.tsx)       |
| `select`      | [`select.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/select.tsx)           |
| `checkbox`    | [`checkbox.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/checkbox.tsx)       |
| `switch`      | [`switch.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/switch.tsx)           |
| `radio-group` | [`radio-group.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/radio-group.tsx) |
| `field`       | [`field.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/field.tsx)             |
| `label`       | [`label.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/label.tsx)             |

- Kept the native input and textarea roots and Base UI's Checkbox,
  Switch, Radio and Select parts. TextArea uses Base UI Field.Control
  to participate in field naming and validation while retaining a textarea.
- Folded the Select and RadioGroup parts into single-choice controls with
  caller-owned values, explicit option labels and disabled options.
  Select uses the kit portal, an anchored list and a fallback focus ref.
- Adapted Field's label, description and error slots to Base UI's Field
  attributes. The label retains the registry's native label behavior for
  individual controls, with a non-label element for RadioGroup. A persistent
  live region announces errors as they appear.
- Removed registry-only helpers, stock scales, animations and icon
  placeholders. The kit supplies the surface, focus, spacing and radius
  utilities and decorative text marks without another runtime dependency.

## Dialog

Registry ID `dialog`, style `base-nova`, at
[`apps/v4/registry/bases/base/ui/dialog.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/dialog.tsx).
The [Nova stylesheet](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/styles/style-nova.css)
at the same revision supplies the surface reference.

- Retained Base UI's root, trigger, portal, backdrop, popup, title,
  description and close primitives. Compose them into one named modal
  using the nearest kit portal and a mounted focus fallback.
- Kept the centered surface and visible dismiss action; replaced registry
  helpers, animation, fixed scales and icons with bridge styles and
  the kit button. Native modal dismissal and focus stay in Base UI.

## Sheet and Drawer

Both registry IDs use style `base-nova` at the revision above.

| Registry ID | Immutable source under `apps/v4/registry/bases/base/ui`                                                                                 |
| ----------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| `sheet`     | [`sheet.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/sheet.tsx)   |
| `drawer`    | [`drawer.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/drawer.tsx) |

- Sheet keeps the registry's four edges and Base UI Dialog primitives,
  sharing the kit's Dialog structure, visible close and focus rules.
  Its slide follows the selected edge.
- Drawer retains Base UI's Drawer portal, viewport, popup, scrollable
  content, title, description, close, and default downward swipe.
  The grip uses suite styles and Base UI applies the live drag transform.
  Snap points, indent backgrounds and registry stack styling are outside
  this wrapper's API.
- Both replace stock colors and sizes with the suite bridge and relative
  dimensions. Reduced motion removes the transition. Drawer follows
  active drag movement directly.

## ConfirmDialog

Registry ID `alert-dialog`, style `base-nova`, at
[`apps/v4/registry/bases/base/ui/alert-dialog.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/alert-dialog.tsx).

- Kept the Base UI Alert Dialog root, portal, backdrop, popup, title,
  description and cancel primitive, and the kit Button for the action.
  The pinned alert root supplies the modal role and blocks outside dismissal.
- Replaced the registry's size variants and utility classes with the
  suite modal styles and semantic action and error colors. The portal
  uses the nearest provider. Alert Dialog handles Escape and focuses the
  given Cancel ref.
- FrostUI supplies the request queue, action ownership, error state and
  focus return. The alert dialog remains mounted while its action runs.

## Browser menus

Both registry IDs use style `base-nova` at the revision above.

| Registry ID     | Immutable source under `apps/v4/registry/bases/base/ui`                                                                                               |
| --------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| `dropdown-menu` | [`dropdown-menu.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/dropdown-menu.tsx) |
| `context-menu`  | [`context-menu.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/context-menu.tsx)   |

- Kept the pinned roots and triggers, start-aligned positioners, popup
  and item parts. The kit wraps flat actions and uses its theme portal,
  semantic styles and the existing menu row radius.
- Left registry variants, animated styling, submenus and checkable items
  outside these wrappers. Added a keyboard context-menu shortcut and
  a caller-supplied focus fallback.

## Tooltip

Registry ID `tooltip`, style `base-nova`, at
[`apps/v4/registry/bases/base/ui/tooltip.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/tooltip.tsx).

- Kept the pinned root, trigger and top-centred positioner, with the
  registry's default hover delay and anchor gap. The kit provides the
  scoped portal and bridge styles.
- The wrapper accepts plain description text and a focusable trigger.
  It uses the suite's foreground/background pair and omits the arrow.
  The wrapper supplies the tooltip role and description ID because the
  pinned primitive manages interaction without adding those attributes.
  Focus stays on the trigger unless it is removed.

## Toast and Alert

Both registry IDs use style `base-nova` at the pinned revision above.

| Registry ID | Immutable source under `apps/v4/registry/bases/base/ui`                                                                               |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| `toast`     | [`toast.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/toast.tsx) |
| `alert`     | [`alert.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/alert.tsx) |

- Toast retains the Base UI provider, viewport, portal, root, content,
  title, description, action and close. The kit scopes the host and uses
  the viewport's polite announcements and keyboard path. The kit makes
  Dismiss accessible outside the expanded viewport, replaces the animated
  stack with bridge surfaces, and keeps swiping and stock icons outside
  the wrapper. The kit owns the once-only action and expiration so focus
  can pause the countdown even when it is not focus-visible.
- Alert keeps the native alert role and the separate title, description
  and action structure. The kit supplies banner and inline styles, keeps
  the live text region mounted for updates, and uses a named kit Button
  for Retry alongside the live region.

## States and small parts

These registry IDs use style `base-nova` at the pinned revision above.

| Registry ID  | Immutable source under `apps/v4/registry/bases/base/ui`                                                                                         |
| ------------ | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| `empty`      | [`empty.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/empty.tsx)           |
| `spinner`    | [`spinner.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/spinner.tsx)       |
| `skeleton`   | [`skeleton.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/skeleton.tsx)     |
| `progress`   | [`progress.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/progress.tsx)     |
| `badge`      | [`badge.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/badge.tsx)           |
| `avatar`     | [`avatar.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/avatar.tsx)         |
| `code-block` | [`code-block.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/code-block.tsx) |

- Empty keeps the centered title and description. Problem uses the same
  layout with the suite's alert semantics. Loading pairs a visible status
  label with the registry's spinner or decorative skeleton pattern. The
  spinner uses CSS borders, and motion follows the system preference.
- Progress retains the Base UI root, label, value, track and indicator.
  Badge keeps the passive span and pill shape. Avatar keeps Base UI's
  root, image and fallback with the name on the root and derived initials.
  All sizes and colors use the suite's bridge and typography.
- CodeBlock keeps the registry's preformatted text and native Copy action
  with polite feedback. It uses the kit Button, a scrollable keyboard
  focus target and visible failure feedback.

## Cards and rows

These registry IDs use style `base-nova` at the pinned revision above.

| Registry ID   | Immutable source under `apps/v4/registry/bases/base/ui`                                                                                           |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| `card`        | [`card.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/card.tsx)               |
| `item`        | [`item.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/item.tsx)               |
| `collapsible` | [`collapsible.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/collapsible.tsx) |
| `separator`   | [`separator.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/separator.tsx)     |

- Card keeps the titled surface with a header, actions, content and
  footer. The kit folds the registry's parts into one component with flat
  props and replaces the registry's spacing, radius and shading with the
  suite surface, border and density tokens. PageHeader, SectionHeader and
  KeyValues are the kit's own compositions of that surface and the
  registry's Item and Separator rows: a heading block, a definition list
  and the page and section actions.
- The rows use the Item row padding and radius with the suite's row and
  control heights. SwitchRow wraps the existing kit Switch and names it
  from the visible row label instead of using the registry's card
  composition. CommandRow is a native button with the shared focus ring, and
  the shortcut hint is decorative text.
- Collapsible keeps Base UI's root, trigger and panel. The trigger is the
  registry's native button with the kit's row surface, and the panel stays
  mounted while closed so `aria-controls` resolves. The registry's
  animation classes are replaced by reduced-motion-aware rotation.
- Item is used for the row layout only; its media, image and menu variants,
  stock sizes and CVA helpers are outside these wrappers. Separator is used
  only as the KeyValues and footer rule, with the suite border token.

## Tabs and search

These registry IDs use style `base-nova` at the pinned revision above.

| Registry ID    | Immutable source under `apps/v4/registry/bases/base/ui`                                                                                             |
| -------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| `tabs`         | [`tabs.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/tabs.tsx)                 |
| `toggle-group` | [`toggle-group.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/toggle-group.tsx) |
| `input-group`  | [`input-group.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/input-group.tsx)   |

- Tabs keeps the Base UI root, list, tab and panel parts with automatic
  activation on arrow focus. ToggleGroup keeps the Base UI group and
  toggle parts with its single and multiple selection modes. Both take
  option records and use suite colors, density and focus outlines.
- SearchField adapts the Input Group's input and inline-end action.
  It uses the pinned Base UI Input for Field integration and a named kit
  Button. Clearing uses the same value callback as typing and focuses
  the input. The group uses the suite field and focus colors.

## Toolbar

The only copy from Frostmail is `fitItems`, from [Frostmail's `fit.ts`](https://github.com/frostyard/frostmail/blob/58d3d67cf84c75abd08f993cec3326af67890262/cmd/frostmail-wails/frontend/src/features/toolbar/fit.ts)
at that immutable commit. The function is already typed upstream; the copy
in `suite/web/src/controls/toolbar-fit.ts` adds only its provenance comment
and is otherwise unchanged. The other two functions in that file, `pixels`
and `contentWidth`, are kit code written for this package and are not from
Frostmail. Upstream's `fit.ts` exports `fitItems` and nothing else.
Frostmail is frostyard's own work and MIT, the same license as this
package:

> MIT License
>
> Copyright (c) 2026 Brian Ketelsen
>
> Permission is hereby granted, free of charge, to any person obtaining a copy
> of this software and associated documentation files (the "Software"), to deal
> in the Software without restriction, including without limitation the rights
> to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
> copies of the Software, and to permit persons to whom the Software is
> furnished to do so, subject to the following conditions:
>
> The above copyright notice and this permission notice shall be included in all
> copies or substantial portions of the Software.
>
> THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
> IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
> FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
> AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
> LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
> OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
> SOFTWARE.

- `fitItems` keeps Frostmail's rule unchanged: an unmeasured container
  shows every action, an overflowing one keeps the longest leading run
  that fits beside the overflow button, and a container too narrow for
  that button alone shows none. The copy adds the provenance comment, and
  no other change.
- `pixels`, which reads a computed CSS length, and `contentWidth`, which
  removes padding and borders from a border box, are the kit's own sizing
  helpers, guarded by `test/toolbar.test.tsx` beside the exact-copy check.
- `Toolbar` itself is the kit's: it draws the visible actions with the kit
  Button, fits them to the container's content box, and measures the
  actions in an intrinsic row that is clipped to zero and observed beside
  the container, so a font metric change refits even at a fixed width. It
  reuses the kit's `DropdownMenu` for the suffix and adds no Base UI
  registry part.

## Resizable and SourceList

Both use style `base-nova` at the registry revision above.

| Registry ID | Immutable source under `apps/v4/registry/bases/base/ui`                                                                                       |
| ----------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| `resizable` | [`resizable.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/resizable.tsx) |
| `sidebar`   | [`sidebar.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/sidebar.tsx)     |

- Resizable retains the group, panels and accessible separators. Its prop
  adapter applies app sizes and reports completed user resizes. It disables
  library cursor injection and applies handle styles from the suite CSS.
  The pinned [react-resizable-panels 4.27.0 source](https://github.com/bvaughn/react-resizable-panels/tree/1d77a68a15c8a130185a5aad13cbc667cac60eb4)
  backs the primitives. The MIT text from the installed package ships in
  [LICENSES/react-resizable-panels.txt](../../LICENSES/react-resizable-panels.txt).
- SourceList retains Sidebar's scrolling content, group labels, list and
  native button rows with active and count slots. The row uses the suite's
  sidebar surface and selection tokens. Its label and count are exposed
  separately to assistive technology. The app supplies the current item.
  The Sidebar provider, collapse modes, mobile drawer and tooltip helpers
  are outside this control's scope.

## ShortcutHelp

Kbd retains the native keycap and slot from the pinned Base UI / Nova
[`kbd.tsx`](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/kbd.tsx).
The kit uses its code surface, border and control radius for the keycaps.
ShortcutHelp composes those keycaps with the kit Dialog and lists the
app's bindings by group.

## Status

StepList, ConnectionStatus, ConnectingScreen, StatusBar and StatusBarItem
are Suite originals. They use native list, time and ARIA status semantics
and the existing controls bridge. ConnectingScreen composes the kit's
Loading state from the states and small parts above.

## Command palette and autocomplete

- CommandPalette follows the Base UI / Nova registry ID `command` at the
  pinned [Base registry source](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/command.tsx).
  The suite composes the named root, input, list, group and item exports
  from [cmdk 1.1.1](https://www.npmjs.com/package/cmdk/v/1.1.1) directly.
  The kit Dialog replaces the registry's CommandDialog. The input drops
  InputGroup and its search icon, and the rows drop the checkmark and
  CommandShortcut. The kit omits CommandEmpty and CommandSeparator.
  Its source status region announces loading, error and empty results.
  Suite tokens replace the registry styles, and the MyGo ranking runs
  with cmdk filtering disabled. The installed MIT text ships in
  [LICENSES/cmdk.txt](../../LICENSES/cmdk.txt).
  The [dependency notices](../../LICENSES/cmdk-dependencies.txt) cover the
  Radix modules and related utilities retained in the gallery bundle.
  The react-remove-scroll-bar tarball declares MIT and omits the text,
  which comes from its upstream
  [source revision](https://github.com/theKashey/react-remove-scroll-bar/blob/8ca9ba5ea52de03308fe8ced94f7b159a44d28ff/LICENSE).
- Combobox adapts Base UI / Nova registry ID `combobox` from the pinned
  [Base registry source](https://github.com/shadcn-ui/ui/blob/4057453399be6b9737a1645da46a78acc415c93a/apps/v4/registry/bases/base/ui/combobox.tsx).
  It keeps the Base UI input, trigger, portal and positioner, popup,
  list, item indicator and empty parts. A plain div replaces InputGroup
  and the suite uses a 4px side offset in place of the registry's 6px.
  The trigger and selected item use chevron and check glyphs in place
  of the registry's icon placeholders. The kit omits clear, chips and
  ComboboxValue and renders the selected label in the input. It uses
  a controlled single choice, the provider's portal target, suite
  density and color tokens, and caller-supplied fallback focus. It
  case-normalizes the label and query before Base UI's lookup for
  WebKitGTK's C locale.
