#!/usr/bin/env bash
# Build and test on the host platform. The argument is a directory for CI
# outputs, normally the runner's temporary directory.
set -euo pipefail

fail() { printf 'suite-native: %s\n' "$*" >&2; exit 1; }

output_root=${1:?pass an output directory}
mkdir -p -- "$output_root"
output_root=$(cd -- "$output_root" && pwd)
cd -- "$(dirname -- "$0")/../.."

# Read the same literal assignment used by the Linux and cross-vet gates.
read -r -a modules <<< "$(sed -n 's/^SUITE_MODULES := //p' Makefile)"
(("${#modules[@]}" > 0)) || fail 'Makefile lists no SUITE_MODULES'
for module in "${modules[@]}"; do
	printf '==> suite-native: %s\n' "$module"
	(cd -- "$module" && go vet ./... && go test ./...)
done

out=$(mktemp -d "$output_root/frostui-suite-gallery.XXXXXXXX")
# Use a writable native store on both runners instead of the workspace's
# Linux development path. Vite writes the bundle outside the checkout.
(cd suite/web && corepack pnpm install --frozen-lockfile --store-dir "$out/store")
(cd suite/gallery/web &&
	corepack pnpm install --frozen-lockfile --store-dir "$out/store" &&
	corepack pnpm run build --outDir "$out/dist")

binary="$out/gallery"
if [[ $(go env GOOS) == windows ]]; then
	binary+=.exe
fi
(cd suite/gallery && go build -mod=readonly -tags production -o "$binary" .)
[[ -s $binary && -s $out/dist/index.html ]] || fail 'missing gallery binary or bundle index'
for extension in js css; do
	files=("$out"/dist/assets/index-*."$extension")
	[[ -s ${files[0]} ]] || fail "missing Vite $extension bundle"
done
printf '==> suite-native: built %s and %s\n' "$binary" "$out/dist"
