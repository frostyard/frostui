# 0016 — The suite draws the web look's palette

- **Status:** Superseded by [0027](0027-remove-the-retired-suite-kit.md)
- **Date:** 2026-12-03

## Context

- **frostyard's apps draw 2 palettes today.**
  - The web look (`@frostyard/lodge-ui`, moving to this repository by
    [ADR-0015](0015-one-suite-kit-for-wails-apps-with-the-web-look.md)) has
    neutral surfaces: white and light greys in the light scheme (window
    `#ffffff`, sidebar `#f2f2f4`), and dark greys in the dark scheme
    (`#1e1e1e`, `#2a2a2c`). Its accent is frostyard's cold blue,
    `#2c6380` in the light scheme and `#47b8ef` in the dark
    ([lodge ADR-0019](https://github.com/frostyard/lodge/blob/main/docs/adr/0019-the-accent-is-frostyards-cold-blue.md)).
    Its text tokens reach 4.5:1 on every surface
    ([lodge ADR-0021](https://github.com/frostyard/lodge/blob/main/docs/adr/0021-the-text-tokens-reach-4-5-to-1-on-every-surface.md)).
    Frostmail's Wails client and lodge's web apps draw it.
  - The MyGo kit's Frostyard themes
    ([ADR-0011](0011-draw-the-frostyard-brand-in-a-dark-and-a-light-theme.md),
    [spec](../specs/frostyard-theme.md)) have navy surfaces (`#06111d`,
    `#0d2a41`) and a blue-tinted light theme (`#f5f9fc`, `#dfeaf2`). The
    accent is `#47b8ef` dark and `#0b6ea6` light. ChairLift and the Firn
    GUI draw them.
- **The 2 dark accents are the same color.** The surfaces, the borders and
  the light accent differ.
- **A suite looks like one family only when its apps share one palette.**

## Decision

1. **Every app on the suite kit draws the web look's palette**: its tokens,
   both schemes, as `suite/web` carries them. An app does not draw the
   Frostyard themes' navy surfaces.
2. **An app that moves to the suite kit changes palette in the move.**
   ChairLift and the Firn GUI move from the Frostyard themes to this
   palette when each is ported. Frostmail and lodge's web apps already
   draw it, and moving the package changes none of their pixels.
3. **The Frostyard themes stay the MyGo kit's**, unchanged, until that kit
   retires ([ADR-0015](0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
   decision 8). ADR-0011 and ADR-0013 keep governing the MyGo kit only.
4. **A change to a token's value is a look change.** It ships as a release
   of its own and passes the contrast tests, as lodge ADR-0018 and
   ADR-0021 hold.

## Consequences

- From the first port on, the suite's apps look alike in both schemes.
- ChairLift's and Firn's users see their app's colors change when it
  moves. No app keeps the navy theme.
- The web look meets 4.5:1 for body text. The MyGo kit's 7:1 under the
  desktop's high contrast (ADR-0013) has no counterpart in the web look
  yet. A `prefers-contrast: more` block is a later look change.
- The brand's navy stays in frostyard's marketing and the design system.

## Alternatives considered

- **The Frostyard themes for the suite:** Frostmail and lodge's web apps
  would change color, and the tokens' measured contrast would have to be
  measured again.
- **Both palettes, chosen by each app:** the apps would not look like one
  family.

## References

- Shapes: [design/suite.md](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/design/suite.md#the-look)
- Builds on: [ADR-0015](0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
  [ADR-0011](0011-draw-the-frostyard-brand-in-a-dark-and-a-light-theme.md),
  [ADR-0013](0013-hold-text-to-7-to-1-under-high-contrast.md),
  [lodge ADR-0019](https://github.com/frostyard/lodge/blob/main/docs/adr/0019-the-accent-is-frostyards-cold-blue.md),
  [lodge ADR-0021](https://github.com/frostyard/lodge/blob/main/docs/adr/0021-the-text-tokens-reach-4-5-to-1-on-every-surface.md)
