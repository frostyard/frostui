# Controls upstream

The source for future copies is shadcn/ui's **Base UI / Nova** style at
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
