# Security Policy

## Supported versions

Only the latest release tag of the root MyGo kit (`vX.Y.Z`) and the `main`
branch get fixes.

The NSGo kit (`workspaceui/`) and Wails kit (`suite/`, including `suite/web`)
have been removed from `main` and get no more fixes. Their existing tags
and published versions stay
([ADR-0026](docs/adr/0026-remove-workspaceui-and-the-unused-mygo-parts.md),
[ADR-0027](docs/adr/0027-remove-the-retired-suite-kit.md)).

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
