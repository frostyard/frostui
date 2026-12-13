#!/usr/bin/env bash
# Run from make suite-live. Capture evidence is disposable unless requested.
set -euo pipefail

fail() { printf 'suite-live: %s\n' "$*" >&2; exit 1; }
script_dir=$(cd -- "$(dirname -- "$0")" && pwd)

require_native_passes() {
	local label=$1 log=$2 status=$3 passes=0 native_case count
	shift 3
	for native_case in "$@"; do
		count=$(grep -c "^--- PASS: $native_case (" "$log" || true)
		passes=$((passes+count))
		if ((count != native_count)); then
			printf 'suite-live: missing successful native test result: %s (%d/%d)\n' "$native_case" "$count" "$native_count" >&2
			status=1
		fi
	done
	printf 'suite-live: %s passed %d/%d\n' "$label" "$passes" "$(($#*native_count))"
	((status == 0)) || fail "$label incomplete or failed"
}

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
	# One record per completed run and per kept PNG: evidence.mjs checks that
	# every run captured the required scenes and that no PNG is left out.
	captures=$work/captures.txt
	: >"$captures"
	record() { [[ ${base:-1} == 1 ]] || return 0; local IFS=$'\t'; printf '%s\n' "$*" >>"$captures"; }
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

	validate_focus() {
		local variant=$1
		[[ $event =~ ^focus\ $variant\ solid\ ([0-9.]+)\ ([0-9.]+)\ ([0-9A-F]{6})\ ([0-9.]+)\ ([0-9.]+)$ ]] ||
			trace_fail "expected $variant focus evidence, got $event"
		local width=${BASH_REMATCH[1]} offset=${BASH_REMATCH[2]} ring=${BASH_REMATCH[3]} surface=${BASH_REMATCH[4]}
		awk -v w="$width" -v o="$offset" -v r="$surface" 'BEGIN { exit !(w >= 2 && o >= 1 && r >= 3) }' ||
			trace_fail "$variant focus indicator is not distinct: $event"
		last_focus_signature="$variant $width $offset $ring $surface"
		printf 'suite-live: %s / %s / base=%s %s\n' "$policy" "$scheme" "$base" "$event"
	}

	if [[ ${3:-} == --native-tests ]]; then
		native_count=${SUITE_LIVE_COUNT:-1}
		[[ $native_count =~ ^[1-9][0-9]{0,2}$ ]] || fail 'SUITE_LIVE_COUNT must be 1–999'
		if ! timeout "$limit" bash "$0" --wait-wm "$work/native-wm.log"; then
			cat "$work/native-wm.log" >&2 || true
			fail 'Openbox did not become ready for native desktop tests'
		fi
		native_cases=(TestDesktopStartupWiresNativeServices TestNativePopoverReturnsChoice TestDesktopServiceReachesPage TestGalleryWizardRefusesCloseWhileRunning TestDesktopProbeRejectsWrongReply TestDoubleClickMaximizes TestDoubleClickHonorsGTKSetting
			TestNavigationPolicyHookRefuses TestCSPIsEnforced TestAWebViewHasNoRouteOut
			TestBrowserDispatchFollowsOpenerPolicy TestNativeNewWindowFollowsOpenerPolicy
			TestDragReleaseDoesNotAuthorizeBrowserDispatch TestProxyInstalledBeforeFirstLoad TestPagePolicyAppliesToBothRoleViews)
		printf -v native_pattern '%s|' "${native_cases[@]}"
		native_status=0
		SUITE_NATIVE_FIXTURE_BIN="$work/native-fixture" SUITE_NATIVE_GALLERY_DIR="$work" "$work/native-tests" -test.v \
			-test.count="$native_count" -test.timeout="$((2*native_count))m" \
			-test.run "${SUITE_LIVE_NATIVE_PATTERN:-^(${native_pattern%|})$}" | tee "$work/native-tests.log" ||
			native_status=$?
		require_native_passes "native tests" "$work/native-tests.log" "$native_status" "${native_cases[@]}"
		native_status=0
		"$work/native-fixture" -test.v -test.count="$native_count" -test.timeout="$((30*native_count))s" -test.run '^TestNativeFileDropWiring$' |
			tee "$work/native-drop-tests.log" || native_status=$?
		require_native_passes "native drop tests" "$work/native-drop-tests.log" "$native_status" TestNativeFileDropWiring
		[[ -z ${SUITE_LIVE_NATIVE_PATTERN:-} ]] || exit 0
		admission_cases=(TestAnUntrustedRolePageWithAFragmentOpensAfterTheInstall TestAnInstallThatOvertakesTheRefusalRetriesOnce TestAFrameThatCannotRecoverWaitsForAdmission)
		printf -v admission_pattern '%s|' "${admission_cases[@]}"
		native_status=0
		"$work/native-fixture" -test.v -test.count="$native_count" -test.timeout="$((60*native_count))s" \
			-test.run "^(${admission_pattern%|})$" | tee "$work/native-admission-tests.log" || native_status=$?
		require_native_passes "native admission tests" "$work/native-admission-tests.log" "$native_status" "${admission_cases[@]}"
	fi

	policies=(frostmail lodge)
	if [[ -n ${SUITE_LIVE_POLICY:-} ]]; then
		[[ $SUITE_LIVE_POLICY == frostmail || $SUITE_LIVE_POLICY == lodge ]] || fail "unknown policy"
		policies=("$SUITE_LIVE_POLICY")
	fi
	declare -A expected_focus=()
	# Exercise the optional base layer too: the Button's own focus rule must win
	# over base.css's :focus-visible rule and produce the same indicator.
	for base in 0 1; do
		if ((base)); then base_label=' with base.css'; else base_label=' without base.css'; fi
		shots=$work
		if ((!base)); then
			shots=$work/nobase
			mkdir -p "$shots"
		fi
	for policy in "${policies[@]}"; do
		for scheme in light dark; do
			record run "$policy" "$scheme"
			fifo="$work/$policy-$scheme-base$base.events"
			mkfifo "$fifo"
			exec 3<>"$fifo"
			"$work/gallery" -policy "$policy" -scheme "$scheme" -base="$base" -dist "$work/dist" \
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
			timeout "$remaining" xdotool key Tab || trace_fail 'could not send primary keyboard focus'
			read_event 'primary keyboard focus'
			validate_focus primary
			primary_signature=$last_focus_signature
			timeout "$remaining" xdotool key Tab || trace_fail 'could not send danger keyboard focus'
			read_event 'danger keyboard focus'
			validate_focus danger
			signature="$primary_signature|$last_focus_signature"
			if [[ -n ${expected_focus[$policy-$scheme]:-} ]]; then
				[[ $signature == "${expected_focus[$policy-$scheme]}" ]] ||
					trace_fail "focus styles differ with$base_label: $signature vs ${expected_focus[$policy-$scheme]}"
			else
				expected_focus[$policy-$scheme]=$signature
			fi
			timeout "$remaining" xdotool mousemove --window "$window" "$x" "$y" ||
				trace_fail 'could not send hover input'
			read_event 'settled focus and hover'
			[[ $event =~ ^settled\ ([0-9]+)\ ([0-9]+)\ ([0-9A-F]{6})\ ([0-9]+)\ ([0-9]+)\ ([0-9A-F]{6})$ ]] ||
				trace_fail "expected settled state with paint probes, got $event"
			hx=${BASH_REMATCH[1]} hy=${BASH_REMATCH[2]} hover=${BASH_REMATCH[3]}
			fx=${BASH_REMATCH[4]} fy=${BASH_REMATCH[5]} backdrop=${BASH_REMATCH[6]}
			png="$shots/$policy-$scheme.png"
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
			record capture "$policy" "$scheme" main "$(basename -- "$png")"
			xdotool key F9 || trace_fail 'could not request post-capture verification'
			read_event 'post-capture verification'
			[[ $event == verified ]] || trace_fail "expected verified, got $event"
			gallery_key() {
				xdotool key "$1" || trace_fail "could not send gallery key $1"
				read_event "$2"
				[[ $event == "$2" ]] || trace_fail "expected $2, got $event"
			}
			gallery_capture() {
				local image="$shots/$policy-$scheme-$1.png" px=${2:-} py=${3:-} wanted=${4:-}
				local paint_deadline=$((SECONDS + limit)) pixel
				while ((SECONDS < paint_deadline)); do
					timeout "$((paint_deadline - SECONDS))" "${capture[@]}" -silent -window "$window" -strip "$image" ||
						trace_fail "$1 capture failed"
					[[ $("${inspect[@]}" -format "%wx%h" "$image") == 800x380 ]] || trace_fail "invalid $1 capture size"
					pixel=
					if [[ -n $wanted ]]; then
						pixel=$("${inspect[@]}" -format "%[hex:p{$px,$py}]" "$image")
					fi
					# Some probes check that the outline replaced the background.
					if [[ -z $wanted || $pixel == "$wanted" ||
						($wanted == !* && $pixel =~ ^[0-9A-F]{6}$ && $pixel != "${wanted:1}") ]]; then
						record capture "$policy" "$scheme" "$1" "$(basename -- "$image")"
						return
					fi
				done
				trace_fail "timed out waiting for painted $1"
			}
			edge_capture() {
				local key=$1 label=$2 image=$3
				xdotool key "$key" || trace_fail "could not send edge key $key"
				read_event "$label"
				[[ $event =~ ^$label\ ([0-9]+)\ ([0-9]+)\ ([!]?[0-9A-F]{6})$ ]] || trace_fail "expected painted $label coordinates, got $event"
				gallery_capture "$image" "${BASH_REMATCH[1]}" "${BASH_REMATCH[2]}" "${BASH_REMATCH[3]}"
			}
			gallery_key F10 form-ready
			gallery_key Return form-open
			gallery_key Down form-move
			gallery_capture select-open
			gallery_key F6 form-options-verified
			gallery_key Return form-chosen
			gallery_key space form-reopen
			gallery_key Escape form-dismissed
			gallery_key space form-open-for-removal
			gallery_key F8 form-recovered
			gallery_key F7 form-capture
			gallery_capture forms
			gallery_key F6 form-verified
			# Leave the pointer off the buttons before switching gallery scenes.
			xdotool mousemove --window "$window" 790 365 || trace_fail 'could not clear dialog hover'
			gallery_key d dialog-ready
			gallery_capture dialog-closed
			xdotool key Return || trace_fail 'could not open the dialog'
			read_event 'dialog-open'
			[[ $event =~ ^dialog-open\ ([0-9]+)\ ([0-9]+)$ ]] || trace_fail "expected opened dialog, got $event"
			dx=${BASH_REMATCH[1]} dy=${BASH_REMATCH[2]}
			gallery_capture dialog-open
			xdotool mousemove --window "$window" "$dx" "$dy" click 1 ||
				trace_fail 'could not click the blocked background'
			read_event 'blocked background click'
			[[ $event == dialog-outside-blocked ]] || trace_fail "expected blocked background click, got $event"
			gallery_key Tab dialog-advance
			gallery_key Tab dialog-wrap
			gallery_key shift+Tab dialog-reverse
			gallery_key Escape dialog-closed
			gallery_key n nested-ready
			gallery_key Return nested-outer-open
			xdotool key Return || trace_fail 'could not open the nested dialog'
			read_event 'nested-open'
			[[ $event =~ ^nested-open\ ([0-9]+)\ ([0-9]+)$ ]] || trace_fail "expected nested dialog click coordinates, got $event"
			xdotool mousemove --window "$window" "${BASH_REMATCH[1]}" "${BASH_REMATCH[2]}" click 1 ||
				trace_fail 'could not click over the exposed outer action'
			read_event 'nested-dismissed'
			[[ $event == nested-dismissed ]] || trace_fail "expected only inner dismissal, got $event"
			gallery_key Escape nested-closed
			xdotool mousemove --window "$window" 790 365 || trace_fail 'could not clear hover before edge capture'
			edge_capture e edge-ready edge-surfaces
			edge_capture Return sheet-open sheet-open
			gallery_key Tab sheet-tab
			gallery_key Escape sheet-restored
			gallery_key Return sheet-for-outside
			xdotool mousemove --window "$window" 40 300 click 1 || trace_fail 'could not press outside the sheet'
			read_event 'sheet outside dismissal'
			[[ $event == sheet-outside-restored ]] || trace_fail "expected sheet outside dismissal, got $event"
			xdotool mousemove --window "$window" 790 365 || trace_fail 'could not clear hover before drawer capture'
			gallery_key Tab edge-drawer-focus
			edge_capture Return drawer-open drawer-open
			gallery_key Tab drawer-tab
			gallery_key Escape drawer-restored
			xdotool key Return || trace_fail 'could not reopen the drawer'
			read_event 'drawer swipe coordinates'
			[[ $event =~ ^drawer-for-swipe\ ([0-9]+)\ ([0-9]+)$ ]] || trace_fail "expected drawer swipe coordinates, got $event"
			dx=${BASH_REMATCH[1]} dy=${BASH_REMATCH[2]}
			drag_stage() {
				local stage=$1
				shift
				timeout "$limit" xdotool "$@" || trace_fail "could not send $stage"
				read_event "$stage"
				[[ $event == "$stage" ]] || trace_fail "expected $stage, got $event"
			}
			drag_stage drawer-grip-pressed mousemove --window "$window" "$dx" "$dy" mousedown 1
			drag_stage drawer-drag-start mousemove --window "$window" "$dx" "$((dy + 8))"
			drag_stage drawer-grip-moved mousemove --window "$window" "$dx" "$((dy + 30))"
			drag_stage drawer-drag-end mousemove --window "$window" "$dx" 379
			xdotool mouseup 1 || trace_fail 'could not release the drawer grip'
			read_event 'drawer swipe dismissal'
			[[ $event == drawer-swipe-restored ]] || trace_fail "expected drawer swipe dismissal, got $event"
			gallery_key g nested-drawer-ready
			gallery_key Return nested-drawer-outer-open
			xdotool key Return || trace_fail 'could not open the nested drawer'
			read_event 'nested-drawer-open'
			[[ $event =~ ^nested-drawer-open\ ([0-9]+)\ ([0-9]+)$ ]] || trace_fail "expected nested drawer click coordinates, got $event"
			xdotool mousemove --window "$window" "${BASH_REMATCH[1]}" "${BASH_REMATCH[2]}" click 1 ||
				trace_fail 'could not click over the exposed outer drawer action'
			read_event 'nested-drawer-dismissed'
			[[ $event == nested-drawer-dismissed ]] || trace_fail "expected only inner drawer dismissal, got $event"
			gallery_key Escape nested-drawer-closed
			xdotool mousemove --window "$window" 790 365 || trace_fail 'could not clear hover before confirmation capture'
			gallery_key c confirm-ready
			edge_capture Return confirm-open confirm-open
			gallery_key Return confirm-enter-canceled
			gallery_key Return confirm-reopened
			gallery_key Escape confirm-escape-canceled
			gallery_key Return confirm-for-action
			gallery_key Tab confirm-action-focused
			edge_capture Return confirm-busy confirm-busy
			gallery_key Escape confirm-busy-retained
			edge_capture j confirm-error confirm-error
			gallery_key Escape confirm-queue-advanced
			gallery_key Return confirm-queue-canceled
			gallery_key k confirm-chain-ready
			gallery_key Return confirm-first-open
			gallery_key Return confirm-cancel-chain-focused
			gallery_key Return confirm-cancel-chain-drained
			gallery_key k confirm-chain-ready
			gallery_key Return confirm-first-open
			gallery_key Escape confirm-escape-chain-focused
			gallery_key Escape confirm-escape-chain-drained
			xdotool mousemove --window "$window" 790 365 || trace_fail 'could not clear hover before menu capture'
			gallery_key m menus-ready
			gallery_capture menus-closed
			edge_capture Down dropdown-open dropdown-menu
			gallery_key Down dropdown-arrow
			gallery_key e dropdown-typeahead
			gallery_key Return dropdown-selected
			xdotool key Tab || trace_fail 'could not focus the context region'
			read_event 'context-ready'
			[[ $event =~ ^context-ready\ ([0-9]+)\ ([0-9]+)$ ]] ||
				trace_fail "expected context region coordinates, got $event"
			xdotool mousemove --window "$window" "${BASH_REMATCH[1]}" "${BASH_REMATCH[2]}" click 3 ||
				trace_fail 'could not open the context menu'
			read_event 'context-open'
			[[ $event =~ ^context-open\ ([0-9]+)\ ([0-9]+)\ ([0-9A-F]{6})$ ]] ||
				trace_fail "expected pointer menu with paint coordinates, got $event"
			gallery_capture context-menu "${BASH_REMATCH[1]}" "${BASH_REMATCH[2]}" "${BASH_REMATCH[3]}"
			gallery_key Escape context-restored
			gallery_key shift+F10 context-keyboard-open
			gallery_key Down context-arrow
			gallery_key Return context-selected
			gallery_key g context-controlled-open
			gallery_key Escape context-controlled-restored
			xdotool mousemove --window "$window" 790 365 || trace_fail 'could not clear hover before tooltip capture'
			gallery_key t tooltip-ready
			gallery_capture tooltip-closed
			edge_capture Tab tooltip-focused tooltip-open
			gallery_key Escape tooltip-dismissed
			xdotool key Tab || trace_fail 'could not move focus off the tooltip trigger'
			read_event 'tooltip-approach'
			[[ $event =~ ^tooltip-approach\ ([0-9]+)\ ([0-9]+)$ ]] ||
				trace_fail "expected tooltip trigger coordinates, got $event"
			xdotool mousemove --window "$window" "${BASH_REMATCH[1]}" "${BASH_REMATCH[2]}" ||
				trace_fail 'could not hover over the tooltip trigger'
			read_event 'tooltip-hovered'
			[[ $event == tooltip-hovered ]] || trace_fail "expected tooltip-hovered, got $event"
			xdotool mousemove --window "$window" 790 365 || trace_fail 'could not leave the tooltip trigger'
			read_event 'tooltip-unhovered'
			[[ $event == tooltip-unhovered ]] || trace_fail "expected tooltip-unhovered, got $event"
			gallery_key shift+Tab tooltip-refocused
			gallery_key Delete tooltip-fallback-focused
			gallery_key u notifications-ready
			gallery_capture notifications-alerts
			edge_capture Return toast-open toast-open
			gallery_key F6 toast-viewport-focused
			gallery_key Tab toast-card-focused
			gallery_key Tab toast-action-focused
			gallery_key Return toast-action-ran
			gallery_key Tab toast-timer-focused
			xdotool key Return || trace_fail 'could not show the timed toast'
			read_event 'toast-timer-open'
			[[ $event =~ ^toast-timer-open\ ([0-9]+)\ ([0-9]+)$ ]] || trace_fail "expected toast coordinates, got $event"
			xdotool mousemove --window "$window" "${BASH_REMATCH[1]}" "${BASH_REMATCH[2]}" || trace_fail 'could not hover over the toast'
			read_event 'toast-hover-retained'
			[[ $event == toast-hover-retained ]] || trace_fail "expected toast-hover-retained, got $event"
			gallery_key F6 toast-timer-viewport
			gallery_key Tab toast-timer-card
			xdotool mousemove --window "$window" 790 365 || trace_fail 'could not leave the toast'
			read_event 'toast-focus-retained'
			[[ $event == toast-focus-retained ]] || trace_fail "expected toast-focus-retained, got $event"
			gallery_key Tab toast-dismiss-focused
			gallery_key Tab toast-expired
			gallery_key Tab alert-retry-focused
			gallery_key Return alert-retried
			gallery_capture notifications-retried
			edge_capture v small-parts-ready small-parts
			edge_capture Return code-copied code-copied
			gallery_key Tab code-focused
			gallery_key shift+Tab copy-focused
			xdotool mousemove --window "$window" 790 365 || trace_fail 'could not clear hover before pane captures'
			edge_capture p panes-wide panes-wide
			gallery_key Home panes-resized
			gallery_key shift+Tab panes-item-focused
			gallery_key Return panes-item-selected
			edge_capture w panes-narrow panes-narrow
			xdotool mousemove --window "$window" 790 365 || trace_fail 'could not clear hover before cards and rows capture'
			edge_capture r cards-and-rows-ready cards-and-rows
			gallery_key space switch-off
			gallery_key Tab switch-tab
			gallery_key Tab collapsible-ready
			edge_capture Return collapsible-open cards-and-rows-open
			gallery_key space collapsible-closed
			gallery_key Tab command-focused
			gallery_key F2 shortcut-help-ready
			gallery_key Tab shortcut-help-trigger-focused
			gallery_capture shortcut-help-closed
			gallery_key ctrl+shift+k shortcut-help-shortcut-open
			gallery_key Tab shortcut-help-tab
			gallery_capture shortcut-help-open
			gallery_key Escape shortcut-help-shortcut-dismissed
			gallery_key Return shortcut-help-trigger-open
			gallery_key Escape shortcut-help-trigger-dismissed
			# Xvfb's F8 keycode avoids xdotool's keysym lookup adding Alt.
			gallery_key 74 shortcut-help-window-f8
			gallery_key Tab shortcut-help-editor-focused
			gallery_key a shortcut-help-editor-typed
			gallery_key 74 shortcut-help-editor-f8
			printf 'suite-live: %s / %s / base=%s shortcut help verified Mod+Shift+K, trigger, Tab, Escape, opener focus and window/editor F8\n' "$policy" "$scheme" "$base"
			gallery_key F3 status-connected
			# Wait for X11 to paint the focused button after the elapsed timer appears.
			edge_capture Tab status-next-focused status-connected
			for connection in offline reconnecting connecting; do
				gallery_key Return "status-$connection"
				gallery_capture "status-$connection"
			done
			gallery_key Tab status-reset-focused
			gallery_key Return status-reset
			printf 'suite-live: %s / %s / base=%s status verified all steps, connection transitions, connecting screen and tab order\n' "$policy" "$scheme" "$base"
			# The loading request is released by F6. All waits use the page's
			# state and policy listener before taking the next capture.
			gallery_key 70 palette-ready
			gallery_key Tab palette-trigger-focused
			gallery_key Return palette-grouped
			gallery_capture palette-grouped
			gallery_key Down palette-moved
			gallery_key Return palette-chosen
			gallery_key Return palette-reopened
			gallery_key s palette-ranked
			gallery_capture palette-ranked
			gallery_key BackSpace palette-cleared
			gallery_key z palette-loading
			gallery_capture palette-loading
			gallery_key F6 palette-error
			gallery_capture palette-error
			gallery_key BackSpace palette-cleared
			gallery_key q palette-empty
			gallery_capture palette-empty
			gallery_key Escape palette-dismissed
			gallery_key Return palette-reopened-for-removal
			gallery_key 71 palette-trigger-removed
			gallery_key Escape palette-fallback-focused
			gallery_key Tab combobox-focused
			gallery_key b combobox-open
			gallery_capture combobox-open
			gallery_key Down combobox-moved
			gallery_key Return combobox-chosen
			gallery_capture combobox-chosen
			gallery_key Down combobox-reopened
			gallery_key Escape combobox-dismissed
			xdotool key ctrl+a
			gallery_key z combobox-empty
			gallery_capture combobox-empty
			gallery_key 71 combobox-fallback-focused
			printf 'suite-live: %s / %s / base=%s verified palette and autocomplete keyboard paths, source states and fallback focus\n' "$policy" "$scheme" "$base"
			xdotool mousemove --window "$window" 790 365 || trace_fail 'could not clear hover before toolbar captures'
			xdotool key y || trace_fail 'could not show the wide toolbar'
			read_event 'toolbar wide labels'
			[[ $event == 'toolbar-wide-labels New Open Save Share Archive' ]] ||
				trace_fail "unexpected wide toolbar labels: $event"
			gallery_capture toolbar-wide
			xdotool key n || trace_fail 'could not narrow the toolbar'
			read_event 'toolbar narrow labels'
			[[ $event == 'toolbar-narrow-labels New Open' ]] ||
				trace_fail "unexpected narrow toolbar labels: $event"
			gallery_capture toolbar-narrow
			xdotool key o || trace_fail 'could not open the toolbar overflow menu'
			read_event 'toolbar menu labels'
			[[ $event == 'toolbar-menu-labels Save Share Archive' ]] ||
				trace_fail "unexpected toolbar menu order: $event"
			gallery_capture toolbar-menu
			xdotool key Escape || trace_fail 'could not dismiss the toolbar overflow menu'
			read_event 'toolbar menu dismissal'
			[[ $event == toolbar-menu-closed ]] ||
				trace_fail "unexpected toolbar menu dismissal: $event"
			gallery_key F1 settings-ready
			xdotool key Tab Tab || trace_fail 'could not reach the Network page'
			gallery_key Return settings-page
			gallery_capture settings-page
			xdotool key shift+Tab shift+Tab || trace_fail 'could not return to settings search'
			xdotool key shift+s shift+y shift+n shift+c || trace_fail 'could not enter the whole-word settings query'
			gallery_key F1 settings-results
			gallery_capture settings-results
			xdotool key BackSpace || trace_fail 'could not shorten the settings query'
			gallery_key F1 settings-empty
			gallery_capture settings-empty
			xdotool key Tab || trace_fail 'could not reach Clear search'
			gallery_key Return settings-cleared
			gallery_key F12 tabs-search-initial
			gallery_capture tabs-search-initial
			gallery_key Right tabs-search-archived
			gallery_capture tabs-search-archived
			gallery_key Tab tabs-search-panel-focused
			gallery_key Tab tabs-search-list-focused
			gallery_key Right tabs-search-grid-focused
			gallery_key space tabs-search-grid
			gallery_capture tabs-search-grid
			gallery_key Tab tabs-search-documents-focused
			gallery_key Right tabs-search-images-focused
			gallery_key space tabs-search-file-types
			gallery_capture tabs-search-file-types
			gallery_key Tab tabs-search-input-focused
			gallery_key Tab tabs-search-clear-focused
			gallery_key Return tabs-search-cleared
			gallery_capture tabs-search-cleared
			printf 'suite-live: %s / %s / base=%s verified Tabs and search keyboard captures\n' "$policy" "$scheme" "$base"
			gallery_key x wizard-frame-ready
			gallery_key Tab wizard-input
			gallery_key Tab wizard-back
			gallery_key Tab wizard-next
			gallery_key Tab wizard-cancel
			gallery_key shift+Tab wizard-reverse-next
			gallery_key shift+Tab wizard-reverse-back
			printf 'suite-live: %s / %s / base=%s Wizard: keyboard moves through the footer (input → Back → Next → Cancel → Next → Back)\n' "$policy" "$scheme" "$base"
			gallery_key 1 command-center-ready
			gallery_key ctrl+j command-center-console-ready
			xdotool key Up Up || trace_fail 'could not enlarge the console'
			gallery_key Up command-center-console-resized
			gallery_key Return command-center-job
			gallery_capture command-center-job
			gallery_key Return command-center-recovered
			gallery_capture command-center-recovered
			gallery_key Return command-center-complete
			printf 'suite-live: %s / %s / base=%s CommandCenter verified Go queue console and 25%% status over Wails events, then recovered a dropped line and 75%% status from a fresh Go snapshot\n' "$policy" "$scheme" "$base"
			gallery_key 2 wizard-page-1
			gallery_capture wizard-page-1
			for page in 2 3 4; do
				gallery_key Return "wizard-page-$page"
				gallery_capture "wizard-page-$page"
			done
			gallery_key 3 pane-workspace
			gallery_capture pane-workspace
			printf 'suite-live: %s / %s / base=%s verified all four Wizard pages and the PaneWorkspace files, preview and details\n' "$policy" "$scheme" "$base"
			printf 'suite-live: %s / %s / base=%s passed, including primary and danger keyboard focus, Select focus recovery, modal focus trap, edge dismissal, nested Dialog and Drawer dismissal, confirmation keyboard, queue and error, browser menu positioning, keys and controlled focus return, tooltip focus, hover and dismissal, notification countdown, actions and Retry, pane resize and source selection, toolbar overflow labels, order and dismissal, cards and rows switch and disclosure keyboard paths, shortcut help, status, palette, autocomplete and settings search (800x380)\n' "$policy" "$scheme" "$base"
			kill "$app_pid" 2>/dev/null || true
			wait "$app_pid" 2>/dev/null || true
			app_pid=
			exec 3>&-
		done
	done
	done
	node "$script_dir/evidence.mjs" check --captures "$captures" --source "$work"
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
(cd .. && CGO_ENABLED=1 "${GOCMD:-go}" test -c -tags integration,production -o "$work/native-fixture" ./desktop)
CGO_ENABLED=1 "${GOCMD:-go}" test -c -tags integration,production -o "$work/native-tests" .
(cd ../web && corepack pnpm install --frozen-lockfile)
(cd web && corepack pnpm install --frozen-lockfile && corepack pnpm run build --outDir "$work/dist")
CGO_ENABLED=1 "${GOCMD:-go}" build -tags production -o "$work/gallery" .
export GDK_BACKEND=x11 XDG_SESSION_TYPE=x11 GDK_SCALE=1 GDK_DPI_SCALE=1 GTK_THEME=Adwaita
export WEBKIT_DISABLE_DMABUF_RENDERER=1 WEBKIT_SKIA_ENABLE_CPU_RENDERING=1 LIBGL_ALWAYS_SOFTWARE=1
export XDG_CONFIG_HOME="$work/config" XDG_CACHE_HOME="$work/cache"
unset WAYLAND_DISPLAY FRONTEND_DEVSERVER_URL
xvfb-run -a -s '-screen 0 1024x768x24 -dpi 96' dbus-run-session -- bash "$PWD/live.sh" --session "$work" --native-tests
# A native-only run stops before the capture tour.
[[ -z ${SUITE_LIVE_NATIVE_PATTERN:-} ]] || exit 0

artifact=$(realpath -m -- "${SUITE_LIVE_EVIDENCE:-$work/evidence}")
pictures="$artifact/pictures"
export_dir=
if [[ -n ${SUITE_LIVE_PICTURES:-} ]]; then
	export_dir=$(realpath -m -- "$SUITE_LIVE_PICTURES")
	# An explicit directory inside the artifact can hold the verified copies.
	if [[ $export_dir == "$artifact" || $export_dir == "$artifact/"* ]]; then
		pictures=$export_dir
	fi
fi
node "$script_dir/evidence.mjs" manifest \
	--captures "$work/captures.txt" --source "$work" \
	--pictures "$pictures" --out "$artifact/manifest.json"
node "$script_dir/evidence.mjs" verify --artifact "$artifact"

if [[ -n $export_dir && $export_dir != "$pictures" ]]; then
	mkdir -p -- "$export_dir"
	cp -- "$work"/*.png "$export_dir/"
fi
