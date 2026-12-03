#!/bin/sh
# bump-suite: tag the next version of the suite, suite/vX.Y.Z, and push it.
#
# The suite is both halves, the Go module in suite/ and the web package in
# suite/web, released under 1 tag (ADR-0015 decision 5). This script refuses
# unless every one of these holds:
#   - the working tree is clean and HEAD is origin/main;
#   - the version is suite/vMAJOR.MINOR.PATCH and equals
#     suite/web/package.json's version and the version of
#     suite/web/CHANGELOG.md's first release heading;
#   - no tag of that name exists;
#   - make suite-check passes.
# VERSION is required for the first tag. After it, the version is svu's next
# one over the suite/v* tags, counting only the commits under suite/. Only a
# passed check reaches the annotated tag and its push.
#
# Freshness: this checks the local origin/main ref as last fetched and never
# fetches, so the maintainer refreshes it first. The tag names the commit
# validated: HEAD, the tree and origin/main are read again after suite-check.
#
# The maintainer runs it; agents never tag or push a tag, not even in a
# fixture. GIT, SVU, MAKE and NODE name the commands, so a fixture can mock
# them.
set -eu

GIT=${GIT:-git}
SVU=${SVU:-svu}
MAKE=${MAKE:-make}
NODE=${NODE:-node}

ROOT=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"

VERSION=${VERSION:-}

fail() {
	echo "bump-suite: $*" >&2
	exit 1
}

# The tree is clean, and git answered: an exit status on its own is not a
# clean tree.
status=$("$GIT" status --porcelain) || fail "cannot read the working tree: git status failed"
[ -z "$status" ] || fail "the working tree is not clean; commit or stash first"

head=$("$GIT" rev-parse HEAD) || fail "cannot read HEAD"
origin=$("$GIT" rev-parse origin/main 2>/dev/null) || fail "origin/main does not resolve; fetch it first"
[ "$head" = "$origin" ] || fail "HEAD $head is not origin/main $origin; release from main"

[ -f suite/web/package.json ] || fail "suite/web/package.json is missing"
[ -f suite/web/CHANGELOG.md ] || fail "suite/web/CHANGELOG.md is missing"
package_version=$("$NODE" -e 'process.stdout.write(String(require(process.argv[1]).version ?? ""))' "$ROOT/suite/web/package.json" 2>/dev/null) ||
	fail "cannot read suite/web/package.json's top-level version with node (is the file valid JSON, and Node.js installed: mise install?)"
printf '%s\n' "$package_version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' ||
	fail "suite/web/package.json's version '$package_version' is not MAJOR.MINOR.PATCH"

# The first "##" heading carries the version as its whole first word: a
# prerelease or a partial version is refused here, never read as an older
# release further down.
changelog_heading=$(sed -n 's/^##[[:space:]][[:space:]]*\([^[:space:]]*\).*/\1/p' suite/web/CHANGELOG.md | head -n 1)
[ -n "$changelog_heading" ] || fail "suite/web/CHANGELOG.md has no release heading"
printf '%s\n' "$changelog_heading" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' ||
	fail "suite/web/CHANGELOG.md's first release heading '$changelog_heading' is not MAJOR.MINOR.PATCH"
changelog_version=$changelog_heading

if [ -z "$VERSION" ]; then
	if [ -n "$("$GIT" tag --list 'suite/v*')" ]; then
		VERSION=$("$SVU" next --prefix suite/v --pattern 'suite/v*' --directory suite) ||
			fail "svu found no next version"
	else
		fail "no suite/v* tag yet: name the first one, make bump-suite VERSION=suite/v0.8.0"
	fi
fi

printf '%s\n' "$VERSION" | grep -Eq '^suite/v[0-9]+\.[0-9]+\.[0-9]+$' ||
	fail "$VERSION is not suite/vMAJOR.MINOR.PATCH"

version=${VERSION#suite/v}
[ "$version" = "$package_version" ] ||
	fail "$VERSION does not match suite/web/package.json's $package_version"
[ "$version" = "$changelog_version" ] ||
	fail "$VERSION does not match suite/web/CHANGELOG.md's first release, $changelog_version"

if "$GIT" rev-parse --verify --quiet "refs/tags/$VERSION" >/dev/null; then
	fail "tag $VERSION exists"
fi

# The commit the checks pass on is the commit the tag names: the tree,
# HEAD and origin/main are read again after the long gate.
release_commit=$head
echo "==> bump-suite: make suite-check"
"$MAKE" --no-print-directory suite-check || fail "make suite-check failed; no tag was made"

status=$("$GIT" status --porcelain) || fail "cannot read the working tree after suite-check: git status failed"
[ -z "$status" ] || fail "the working tree changed during suite-check"
now=$("$GIT" rev-parse HEAD) || fail "cannot read HEAD after suite-check"
[ "$now" = "$release_commit" ] || fail "HEAD moved during suite-check, $release_commit -> $now; no tag was made"
now_origin=$("$GIT" rev-parse origin/main 2>/dev/null) || fail "origin/main does not resolve after suite-check"
[ "$now_origin" = "$release_commit" ] || fail "origin/main moved during suite-check, $release_commit -> $now_origin; no tag was made"

"$GIT" tag -a "$VERSION" "$release_commit" -m "Version $VERSION" || fail "git tag failed"
echo "Tagged $VERSION"
echo "Pushing tag $VERSION to origin..."
"$GIT" push origin "$VERSION" || fail "git push failed; the tag is local"
