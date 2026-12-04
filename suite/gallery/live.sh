#!/usr/bin/env bash
# Run from make suite-live. Only an explicit SUITE_LIVE_PICTURES copies PNGs out.
set -euo pipefail

fail() { printf 'suite-live: %s\n' "$*" >&2; exit 1; }

wm_ready() {
	local root child line supporting='' atoms=''
	local check='^_NET_SUPPORTING_WM_CHECK\(WINDOW\): window id # (0x[[:xdigit:]]+)$'
	root=$(LC_ALL=C xprop -root _NET_SUPPORTING_WM_CHECK _NET_SUPPORTED) || return
	printf '%s\n' "$root"
	while IFS= read -r line; do
		if [[ $line =~ $check ]]; then
			supporting=${BASH_REMATCH[1]}
		elif [[ $line == '_NET_SUPPORTED(ATOM) = '* ]]; then
			atoms=${line#*= }
		fi
	done <<< "$root"
	[[ -n $supporting && ! $supporting =~ ^0x0+$ ]] || return 1
	[[ " ${atoms//,/ } " =~ [[:space:]]_NET_ACTIVE_WINDOW[[:space:]] ]] || return 1
	child=$(LC_ALL=C xprop -id "$supporting" _NET_SUPPORTING_WM_CHECK) || return
	printf '%s\n' "$child"
	[[ $child =~ $check && ${BASH_REMATCH[1]} == "$supporting" ]]
}

activate_gallery() {
	local window=$1 limit=$2 deadline=$3 remaining status output
	local backoff=0.05
	local observation='no active-window read' request='no activation request'

	# Openbox can advertise activation support before publishing the active
	# window. Confirm the target independently of the activation request.
	while (( (remaining = deadline - SECONDS) > 0 )); do
		if output=$(timeout "$remaining" xdotool getactivewindow 2>&1); then
			[[ $output == "$window" ]] && return 0
			observation="active window was ${output:-<empty>}"
		else
			status=$?
			observation="getactivewindow exited $status${output:+: $output}"
			((status != 124)) || break
		fi
		(( (remaining = deadline - SECONDS) > 0 )) || break
		if output=$(timeout "$remaining" xdotool windowactivate "$window" 2>&1); then
			request='last activation request accepted'
		else
			status=$?
			request="windowactivate exited $status${output:+: $output}"
			((status != 124)) || break
		fi
		((SECONDS < deadline)) || break
		sleep "$backoff"
		case "$backoff" in
			0.05) backoff=0.1 ;;
			0.1) backoff=0.2 ;;
		esac
	done
	printf 'gallery window %s did not become active within %ss: %s (%s)\n' \
		"$window" "$limit" "$observation" "$request"
	return 1
}

if [[ ${1:-} == --wait-wm ]]; then
	# Watch root property changes. The short read timeout also covers a
	# change on the supporting window or during watcher registration.
	exec {events}< <(exec stdbuf -oL xprop -spy -root)
	watcher=$!
	trap 'kill "$watcher" 2>/dev/null || true; wait "$watcher" 2>/dev/null || true' EXIT
	while ! wm_ready >"$2" 2>&1; do
		IFS= read -r -t 0.1 -u "$events" || [[ $? -gt 128 ]] || exit 1
	done
	exit
fi

if [[ ${1:-} == --session ]]; then
	work=$2
	limit=${SUITE_LIVE_TIMEOUT:-15}
	app_pid=
	openbox >"$work/openbox.log" 2>&1 &
	wm_pid=$!
	# Invoked by the EXIT trap.
	# shellcheck disable=SC2329
	cleanup() {
		if [[ -n $app_pid ]]; then kill "$app_pid" 2>/dev/null || true; wait "$app_pid" 2>/dev/null || true; fi
		kill "$wm_pid" 2>/dev/null || true
		wait "$wm_pid" 2>/dev/null || true
	}
	trap cleanup EXIT
	trap 'exit 1' HUP INT TERM

	trace_fail() {
		cat "$work/app.log" "$work/openbox.log" >&2
		fail "$policy/$scheme: $*"
	}
	read_event() {
		IFS= read -r -t "$limit" event <&3 || trace_fail "timed out waiting for $1"
		case "$event" in
			violation*|invalid*) trace_fail "$event" ;;
		esac
	}

	policies=(frostmail lodge)
	if [[ -n ${SUITE_LIVE_POLICY:-} ]]; then
		[[ $SUITE_LIVE_POLICY == frostmail || $SUITE_LIVE_POLICY == lodge ]] || fail "unknown policy"
		policies=("$SUITE_LIVE_POLICY")
	fi
	for policy in "${policies[@]}"; do
		for scheme in light dark; do
			fifo="$work/$policy-$scheme.events"
			mkfifo "$fifo"
			exec 3<>"$fifo"
			"$work/gallery" -policy "$policy" -scheme "$scheme" -dist "$work/dist" \
				-events "$fifo" -probe "${SUITE_LIVE_PROBE:-}" >"$work/app.log" 2>&1 &
			app_pid=$!
			read_event 'CSP listener'
			[[ $event == armed ]] || trace_fail "expected CSP listener acknowledgement, got $event"
			read_event 'ready layout'
			[[ $event =~ ^layout\ ([0-9]+)\ ([0-9]+)$ ]] || trace_fail "expected ready layout, got $event"
			x=${BASH_REMATCH[1]} y=${BASH_REMATCH[2]}
			if ! timeout "$limit" bash "$0" --wait-wm "$work/wm.log"; then
				cat "$work/wm.log" >&2 || true
				trace_fail 'Openbox not ready: expected a valid _NET_SUPPORTING_WM_CHECK and _NET_ACTIVE_WINDOW in _NET_SUPPORTED'
			fi
			window=$(timeout "$limit" xdotool search --sync --onlyvisible --pid "$app_pid") || {
				xdotool search --onlyvisible --name '.*' getwindowname %@ >&2 || true
				trace_fail 'window not found'
			}
			[[ $window =~ ^[0-9]+$ ]] || trace_fail "expected one native gallery window, got $window"
			deadline=$((SECONDS + limit))
			activation=$(activate_gallery "$window" "$limit" "$deadline") || trace_fail "$activation"
			(( (remaining = deadline - SECONDS) > 0 )) ||
				trace_fail "gallery window $window activation exhausted the input deadline"
			timeout "$remaining" xdotool key Tab mousemove --window "$window" "$x" "$y" ||
				trace_fail 'could not send focus and hover input'
			read_event 'settled focus and hover'
			[[ $event =~ ^settled\ ([0-9]+)\ ([0-9]+)\ ([0-9A-F]{6})\ ([0-9]+)\ ([0-9]+)\ ([0-9A-F]{6})$ ]] ||
				trace_fail "expected settled state with paint probes, got $event"
			hx=${BASH_REMATCH[1]} hy=${BASH_REMATCH[2]} hover=${BASH_REMATCH[3]}
			fx=${BASH_REMATCH[4]} fy=${BASH_REMATCH[5]} backdrop=${BASH_REMATCH[6]}
			png="$work/$policy-$scheme.png"
			if command -v magick >/dev/null; then
				capture=(magick import)
				inspect=(magick identify)
			else
				capture=(import)
				inspect=(identify)
			fi
			# An iframe can report settled DOM before WebKit presents its X11 pixels.
			deadline=$((SECONDS + limit))
			while :; do
				((SECONDS < deadline)) || trace_fail 'timed out waiting for painted hover and focus'
				timeout "$((deadline - SECONDS))" "${capture[@]}" -silent -window "$window" -strip "$png" ||
					trace_fail 'capture failed'
				sample=$("${inspect[@]}" -format "%wx%h %[hex:p{$hx,$hy}] %[hex:p{$fx,$fy}]" "$png")
				read -r size hover_pixel focus_pixel <<< "$sample"
				[[ $size == 800x380 ]] || trace_fail "capture size $size, want 800x380"
				if [[ $hover_pixel == "$hover" && $focus_pixel =~ ^[0-9A-F]{6}$ && $focus_pixel != "$backdrop" ]]; then
					break
				fi
			done
			xdotool key F9 || trace_fail 'could not request post-capture verification'
			read_event 'post-capture verification'
			[[ $event == verified ]] || trace_fail "expected verified, got $event"
			form_key() {
				xdotool key "$1" || trace_fail "could not send form key $1"
				read_event "$2"
				[[ $event == "$2" ]] || trace_fail "expected $2, got $event"
			}
			form_capture() {
				local image="$work/$policy-$scheme-$1.png"
				timeout "$limit" "${capture[@]}" -silent -window "$window" -strip "$image" ||
					trace_fail "$1 capture failed"
				[[ $("${inspect[@]}" -format "%wx%h" "$image") == 800x380 ]] || trace_fail "invalid $1 capture size"
			}
			form_key F10 form-ready
			form_key Return form-open
			form_key Down form-move
			form_capture select-open
			form_key F6 form-options-verified
			form_key Return form-chosen
			form_key space form-reopen
			form_key Escape form-dismissed
			form_key space form-open-for-removal
			form_key F8 form-recovered
			form_key F7 form-capture
			form_capture forms
			form_key F6 form-verified
			# Leave the pointer off the buttons before switching gallery scenes.
			xdotool mousemove --window "$window" 790 365 || trace_fail 'could not clear dialog hover'
			form_key d dialog-ready
			form_capture dialog-closed
			xdotool key Return || trace_fail 'could not open the dialog'
			read_event 'dialog-open'
			[[ $event =~ ^dialog-open\ ([0-9]+)\ ([0-9]+)$ ]] || trace_fail "expected opened dialog, got $event"
			dx=${BASH_REMATCH[1]} dy=${BASH_REMATCH[2]}
			form_capture dialog-open
			xdotool mousemove --window "$window" "$dx" "$dy" click 1 ||
				trace_fail 'could not click the blocked background'
			read_event 'blocked background click'
			[[ $event == dialog-outside-blocked ]] || trace_fail "expected blocked background click, got $event"
			form_key Tab dialog-advance
			form_key Tab dialog-wrap
			form_key shift+Tab dialog-reverse
			form_key Escape dialog-closed
			form_key n nested-ready
			form_key Return nested-outer-open
			xdotool key Return || trace_fail 'could not open the nested dialog'
			read_event 'nested-open'
			[[ $event =~ ^nested-open\ ([0-9]+)\ ([0-9]+)$ ]] || trace_fail "expected nested dialog click coordinates, got $event"
			xdotool mousemove --window "$window" "${BASH_REMATCH[1]}" "${BASH_REMATCH[2]}" click 1 ||
				trace_fail 'could not click over the exposed outer action'
			read_event 'nested-dismissed'
			[[ $event == nested-dismissed ]] || trace_fail "expected only inner dismissal, got $event"
			form_key Escape nested-closed
			printf 'suite-live: %s / %s passed, including Select focus recovery, modal focus trap, and nested outside dismissal (800x380)\n'  "$policy" "$scheme"
			kill "$app_pid" 2>/dev/null || true
			wait "$app_pid" 2>/dev/null || true
			app_pid=
			exec 3>&-
		done
	done
	exit
fi

cd -- "$(dirname -- "$0")"
for tool in node corepack pkg-config "${GOCMD:-go}" gcc Xvfb xvfb-run xauth dbus-run-session openbox xdotool xprop stdbuf timeout; do
	command -v "$tool" >/dev/null || fail "missing $tool"
done
if ! command -v magick >/dev/null && { ! command -v import >/dev/null || ! command -v identify >/dev/null; }; then
	fail "missing ImageMagick (magick or import and identify)"
fi
for package in gtk4 webkitgtk-6.0 x11; do
	pkg-config --exists "$package" || fail "missing $package development files (pkg-config)"
done

work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
trap 'exit 1' HUP INT TERM
(cd ../web && corepack pnpm install --frozen-lockfile)
(cd web && corepack pnpm install --frozen-lockfile && corepack pnpm run build --outDir "$work/dist")
CGO_ENABLED=1 "${GOCMD:-go}" build -tags production -o "$work/gallery" .
export GDK_BACKEND=x11 XDG_SESSION_TYPE=x11 GDK_SCALE=1 GDK_DPI_SCALE=1 GTK_THEME=Adwaita
export WEBKIT_DISABLE_DMABUF_RENDERER=1 WEBKIT_SKIA_ENABLE_CPU_RENDERING=1 LIBGL_ALWAYS_SOFTWARE=1
export XDG_CONFIG_HOME="$work/config" XDG_CACHE_HOME="$work/cache"
unset WAYLAND_DISPLAY FRONTEND_DEVSERVER_URL
xvfb-run -a -s '-screen 0 1024x768x24 -dpi 96' dbus-run-session -- bash "$PWD/live.sh" --session "$work"
if [[ -n ${SUITE_LIVE_PICTURES:-} ]]; then
	mkdir -p "$SUITE_LIVE_PICTURES"
	cp -- "$work"/*.png "$SUITE_LIVE_PICTURES/"
fi
