# Security Policy

## Supported versions

Only the latest release tag of each series and the `main` branch get fixes.
The series are:

- `vX.Y.Z` for the MyGo kit at the repository root;
- `suite/vX.Y.Z` for the suite kit, the Go module in `suite/` and the web
  package in `suite/web` together.

The NSGo kit, `workspaceui`, is removed from `main` and gets no more fixes.
Its `workspaceui/vX.Y.Z` tags stay
([ADR-0026](docs/adr/0026-remove-workspaceui-and-the-unused-mygo-parts.md)).

While a module is v0, a fix ships in a new patch or minor release, never as a
change to an old tag.

## Reporting a vulnerability

Use GitHub private vulnerability reporting:
https://github.com/frostyard/frostui/security

Open the Security tab and click **Report a vulnerability**.

Do not open a public issue with the details of a vulnerability. Do not post
credentials in an issue, a pull request or a discussion.

## What to include

- The affected version or commit.
- The impact: what an attacker can do.
- The steps to reproduce it.
