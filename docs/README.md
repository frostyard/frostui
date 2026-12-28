# Documentation

Docs are split by the question they answer:

| Directory | Question | Contents |
| --- | --- | --- |
| [adr/](adr/) | **Why** did we choose this? | Architecture Decision Records — immutable once accepted; superseded, never edited |
| [design/](design/) | **How** does it fit together? | Living documents describing the current architecture |
| [specs/](specs/) | **What exactly** is the contract? | Precise, testable interface definitions |
| [plans/](plans/) | **When/in what order** do we build? | Roadmaps and phase plans; updated as work lands |

## Index

### Decisions (ADRs)

- [0001 — Record architecture decisions](adr/0001-record-architecture-decisions.md)
- [0002 — Agent-portable instruction surface](adr/0002-agent-portable-instruction-surface.md)
- [0003 — Verify gate, risk paths and corrections](adr/0003-verify-gate-risk-paths-and-corrections.md)
- [0004 — Extract the UI kit into its own module](adr/0004-extract-the-ui-kit-into-its-own-module.md)
- [0005 — Build everywhere, with the freedesktop parts behind build tags](adr/0005-build-everywhere-with-freedesktop-parts-behind-build-tags.md)
- [0006 — A frame without the rail, whose top-bar segments live in the panes' columns (Superseded by 0026)](adr/0006-a-frame-without-the-rail.md)
- [0007 — Embed a Lucide icon set as the last fallback](adr/0007-embed-a-lucide-icon-set-as-the-last-fallback.md)
- [0008 — Open behind allow-lists, and let editors keep their keys](adr/0008-open-behind-allow-lists-and-let-editors-keep-their-keys.md)
- [0009 — The top bar's end belongs to the window, and the palette field turns compact](adr/0009-the-top-bars-end-belongs-to-the-window.md)
- [0010 — Keep only a mailto link's addressees, subject and body (Superseded by 0026)](adr/0010-keep-only-a-mailto-links-addressees-subject-and-body.md)
- [0011 — Draw the frostyard brand, in a dark and a light theme](adr/0011-draw-the-frostyard-brand-in-a-dark-and-a-light-theme.md)
- [0012 — One tray component, with a close-to-tray check the app switches (Superseded by 0026 for the MyGo kit)](adr/0012-one-tray-component-with-a-close-to-tray-check-the-app-switches.md)
- [0013 — Hold text to 7:1 under the desktop's high contrast](adr/0013-hold-text-to-7-to-1-under-high-contrast.md)
- [0014 — Hold the NSGo kit as a second module, and give it the Frostyard look (Superseded by 0026)](adr/0014-hold-the-nsgo-kit-as-a-second-module.md)
- [0015 — One suite kit for apps on Wails, with the web look, held here](adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md)
- [0016 — The suite draws the web look's palette](adr/0016-the-suite-draws-the-web-looks-palette.md)
- [0017 — Build the suite's controls on shadcn/ui and Base UI](adr/0017-build-the-suites-controls-on-shadcn-ui-and-base-ui.md)
- [0018 — Give every web view a proxy that sends nothing on](adr/0018-give-every-web-view-a-proxy-that-sends-nothing-on.md)
- [0019 — Take Windows from Frostmail's Wails client, before Frostmail moves onto the kit (Superseded by 0025)](adr/0019-take-windows-from-frostmails-wails-client.md)
- [0020 — Hear Linux's quit from the system through the session portal](adr/0020-hear-linuxs-quit-from-the-system-through-the-session-portal.md)
- [0021 — Hear a Windows press from the notice its web view's parent gets (Superseded by 0025)](adr/0021-hear-a-windows-press-from-its-parents-notice.md)
- [0022 — Move the kit to MyGo 1.0's retained signals](adr/0022-move-the-kit-to-mygo-1-0s-retained-signals.md)
- [0023 — Retire WorkspaceUI (Superseded by 0024)](adr/0023-retire-workspaceui.md)
- [0024 — Keep native tools on MyGo and Frostmail on Wails](adr/0024-keep-native-tools-on-mygo-and-frostmail-on-wails.md)
- [0025 — Target Linux desktops and browsers](adr/0025-target-linux-desktops-and-browsers.md)
- [0026 — Remove WorkspaceUI and the unused MyGo parts](adr/0026-remove-workspaceui-and-the-unused-mygo-parts.md)

### Org-wide decisions

- [Org-wide decisions (frostyard/core ADRs)](org-adrs.md)

### Guides

- [After you create a repository from this template](new-repository.md): the admin steps for frostyard/frostui

### Design

- [frostui: frostyard's desktop UI kit](design/frostui.md): start here
- [workspaceui: the kit for NSGo apps (removed)](design/workspaceui.md)
- [suite: the kit for apps on Wails](design/suite.md): the second module and the web package
- [Agent-ready repository](design/agent-ready-repository.md)

### Specs

- [API stability and versions](specs/api-stability.md)
- [The Frostyard themes](specs/frostyard-theme.md)
- [The workspaceui module (removed)](specs/workspaceui.md)
- [The suite module](specs/suite.md)
- [The suite web package](specs/suite-web.md)

### Plans

- [Roadmap](plans/roadmap.md)
- [The Frostyard look](plans/frostyard-look.md)
- [The NSGo kit and its look (closed)](plans/workspaceui.md)
- [The suite kit for apps on Wails](plans/suite.md)
- [Verify local gallery captures](plans/local-gallery-verifier.md)

## Conventions

- **New docs start from their category's `TEMPLATE.md`** (in each directory).
- New decision → new ADR with the next number; if it reverses an old one, mark
  the old one `Superseded by NNNN` rather than editing it.
- Design docs are updated in place to always reflect reality.
- Specs change only alongside the code that implements them.
- Cross-links between categories are mandatory in both directions — see the
  documentation rules in [AGENTS.md](../AGENTS.md) (CLAUDE.md/GEMINI.md are
  symlinks to it, ADR-0002).
- Adding a doc means adding it to the index above.
