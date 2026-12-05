#!/usr/bin/env bash
# Build and test on the host platform. The argument is a directory for CI
# outputs, normally the runner's temporary directory. Each run creates its
# own fresh directory under it and leaves it there: CI keeps it in job temp,
# a local caller removes that run directory when done.
set -euo pipefail

fail() { printf 'suite-native: %s\n' "$*" >&2; exit 1; }

output_root=${1:?pass an output directory}
# Reject an output path that is a symlink itself. Drop harmless trailing
# separators and final "." components first, since test -L misses a link
# when the caller adds them. An ancestor may be a symlink: macOS resolves
# /var to /private/var and Git Bash translates Windows paths.
link_check=$output_root
while :; do
	case $link_check in
	/) break ;;
	*/) link_check=${link_check%/} ;;
	*/.) link_check=${link_check%/.} ;;
	*) break ;;
	esac
done
[[ -L $link_check ]] && fail "output directory must not be a symlink: $output_root"
[[ -e $output_root && ! -d $output_root ]] && fail "output path is not a directory: $output_root"
mkdir -p -- "$output_root"
[[ -d $output_root ]] || fail "cannot create output directory: $output_root"
output_root=$(cd -- "$output_root" && pwd -P)
cd -- "$(dirname -- "$0")/../.."

# The workflow pins the intended target; an unset value means a local run on
# the host.
goos=$(go env GOOS)
goarch=$(go env GOARCH)
cgo=$(go env CGO_ENABLED)
[[ -z ${SUITE_NATIVE_GOOS:-} || $SUITE_NATIVE_GOOS == "$goos" ]] ||
	fail "host GOOS is $goos, want $SUITE_NATIVE_GOOS"
[[ -z ${SUITE_NATIVE_GOARCH:-} || $SUITE_NATIVE_GOARCH == "$goarch" ]] ||
	fail "host GOARCH is $goarch, want $SUITE_NATIVE_GOARCH"
printf '==> suite-native: target %s/%s cgo=%s\n' "$goos" "$goarch" "$cgo"

# Read the same literal assignment used by the Linux and cross-vet gates.
read -r -a modules <<< "$(sed -n 's/^SUITE_MODULES := //p' Makefile)"
(("${#modules[@]}" > 0)) || fail 'Makefile lists no SUITE_MODULES'
for module in "${modules[@]}"; do
	printf '==> suite-native: %s\n' "$module"
	(cd -- "$module" && go vet ./...) || fail "go vet failed in $module"
	(cd -- "$module" && go test ./...) || fail "go test failed in $module"
done

out=$(mktemp -d "$output_root/frostui-suite-gallery.XXXXXXXX")
# Both frozen installs share this run's store, under this run's output
# directory. Nothing is cached between runs or shared with the checkout.
(cd suite/web && corepack pnpm install --frozen-lockfile --store-dir "$out/store")
(cd suite/gallery/web &&
	corepack pnpm install --frozen-lockfile --store-dir "$out/store" &&
	corepack pnpm run build --outDir "$out/dist")

binary="$out/gallery"
if [[ $goos == windows ]]; then
	binary+=.exe
fi
(cd suite/gallery && go build -mod=readonly -tags production -o "$binary" .)

index="$out/dist/index.html"
[[ -s $index ]] || fail "missing or empty Vite HTML bundle: $index"
for extension in js css; do
	shopt -s nullglob
	files=("$out"/dist/assets/index-*."$extension")
	shopt -u nullglob
	(("${#files[@]}" > 0)) || fail "missing Vite $extension bundle"
	for file in "${files[@]}"; do
		[[ -s $file ]] || fail "empty Vite $extension bundle: $file"
	done
	printf '==> suite-native: %d Vite %s bundle(s)\n' "${#files[@]}" "$extension"
done

# Go reads its own build information from the executable: a non-Go or
# damaged file fails here, and the recorded target must match the host.
[[ -s $binary ]] || fail "missing gallery executable: $binary"
build_info=$(go version -m "$binary") || fail "invalid gallery executable: $binary"
printf '%s\n' "$build_info" | grep -Eq "^[[:space:]]+build[[:space:]]+GOOS=$goos$" ||
	fail "gallery executable is not built for $goos: $binary"
printf '%s\n' "$build_info" | grep -Eq "^[[:space:]]+build[[:space:]]+GOARCH=$goarch$" ||
	fail "gallery executable is not built for $goarch: $binary"
printf '%s\n' "$build_info" | grep -Eq "^[[:space:]]+build[[:space:]]+CGO_ENABLED=$cgo$" ||
	fail "gallery executable has a different CGO_ENABLED than $cgo: $binary"

printf '==> suite-native: built %s (%s/%s, cgo=%s) and %s (%d modules)\n' \
	"$binary" "$goos" "$goarch" "$cgo" "$out/dist" "${#modules[@]}"
