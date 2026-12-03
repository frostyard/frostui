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
# The maintainer runs it; agents never tag or push a tag, not even in a
# fixture. GIT, SVU and MAKE name the commands, so a fixture can mock them.
set -eu

GIT=${GIT:-git}
SVU=${SVU:-svu}
MAKE=${MAKE:-make}

ROOT=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"

VERSION=${VERSION:-}

fail() {
	echo "bump-suite: $*" >&2
	exit 1
}

if [ -n "$("$GIT" status --porcelain)" ]; then
	fail "the working tree is not clean; commit or stash first"
fi

head=$("$GIT" rev-parse HEAD) || fail "cannot read HEAD"
origin=$("$GIT" rev-parse origin/main 2>/dev/null) || fail "origin/main does not resolve; fetch it first"
[ "$head" = "$origin" ] || fail "HEAD $head is not origin/main $origin; release from main"

[ -f suite/web/package.json ] || fail "suite/web/package.json is missing"
[ -f suite/web/CHANGELOG.md ] || fail "suite/web/CHANGELOG.md is missing"
package_version=$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' suite/web/package.json | head -n 1)
changelog_version=$(sed -n 's/^## \([0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*\).*/\1/p' suite/web/CHANGELOG.md | head -n 1)
[ -n "$package_version" ] || fail "suite/web/package.json names no version"
[ -n "$changelog_version" ] || fail "suite/web/CHANGELOG.md has no release heading"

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

echo "==> bump-suite: make suite-check"
"$MAKE" --no-print-directory suite-check || fail "make suite-check failed; no tag was made"

"$GIT" tag -a "$VERSION" -m "Version $VERSION" || fail "git tag failed"
echo "Tagged $VERSION"
echo "Pushing tag $VERSION to origin..."
"$GIT" push origin "$VERSION" || fail "git push failed; the tag is local"
