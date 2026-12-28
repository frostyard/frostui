# workspaceui: the kit for NSGo apps (removed)

Living document. Rationale: [ADR-0014](../adr/0014-hold-the-nsgo-kit-as-a-second-module.md),
[ADR-0026](../adr/0026-remove-workspaceui-and-the-unused-mygo-parts.md).
Contracts: [specs/workspaceui.md](../specs/workspaceui.md).
Built in: [WorkspaceUI plan](../plans/workspaceui.md).

`workspaceui/`, the module `github.com/frostyard/frostui/workspaceui` and
its gallery, was the kit for apps on NSGo. ADR-0026 removed it from `main`.
The last version is [`workspaceui/v0.6.0`](https://github.com/frostyard/frostui/tree/workspaceui/v0.6.0);
the design is in [that tag](https://github.com/frostyard/frostui/blob/workspaceui/v0.6.0/docs/design/workspaceui.md).

The `workspaceui/v*` tags stay, so an existing pin keeps working. There are
no new versions and no fixes. Do not take a new dependency on it.
