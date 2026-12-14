package frostui

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DiffView draws a read-only unified diff with old/new line numbers and signed,
// colored additions and removals. Keep one instance per window. SetPatch parses
// only when the text changes; View builds only visible rows and wraps long lines.
// The zero value is ready to use. File operations belong to the caller.
type DiffView struct {
	patch  string
	gen    int
	lines  *ui.Signal[[]diffLine]
	list   *ui.ListElement[diffLine, diffKey]
	digits *ui.Signal[int]
}

type diffLine struct {
	text      string
	kind      byte
	old, next int
	key       diffKey
}

// diffKey tells a row of a patch from the rows of every other patch shown.
type diffKey struct{ gen, row int }

// signals makes the view's state on first use.
func (v *DiffView) signals() {
	if v.lines == nil {
		v.lines = ui.NewSignalFunc[[]diffLine](nil, func(a, b []diffLine) bool { return len(a) == 0 && len(b) == 0 })
		v.digits = ui.NewSignal(4)
	}
}

var diffHunk = regexp.MustCompile(`^@@ -([0-9]+)(?:,([0-9]+))? \+([0-9]+)(?:,([0-9]+))? @@`)

// SetPatch replaces the unified diff and scrolls to its beginning. An identical
// patch preserves the current scroll position. Metadata and binary notices are
// displayed literally; unrecognized text never becomes executable content.
func (v *DiffView) SetPatch(patch string) {
	if v.patch == patch {
		return
	}
	v.signals()
	v.patch = patch
	v.gen++
	lines := parseDiff(patch)
	digits := 4
	for i := range lines {
		lines[i].key = diffKey{v.gen, i}
		digits = max(digits, len(strconv.Itoa(max(lines[i].old, lines[i].next))))
	}
	v.lines.Set(lines)
	v.digits.Set(digits)
	if v.list != nil && v.list.Valid() {
		v.list.ScrollTo(0, style.Start)
	}
}

func parseDiff(patch string) []diffLine {
	if patch == "" {
		return nil
	}
	var lines []diffLine
	old, next, leftOld, leftNew := 0, 0, 0, 0
	for _, text := range strings.Split(strings.TrimSuffix(patch, "\n"), "\n") {
		text = strings.TrimSuffix(text, "\r")
		line := diffLine{text: text}
		if o, n, lo, ln, ok := parseHunkHeader(text); ok {
			old, next, leftOld, leftNew = o, n, lo, ln
			line.kind = '@'
		} else if leftOld > 0 || leftNew > 0 {
			first := byte(' ') // An empty line in a hunk is a blank context line.
			if text != "" {
				first = text[0]
			}
			switch first {
			case ' ':
				if leftOld > 0 && leftNew > 0 {
					line.old, line.next = old, next
					old++
					next++
					leftOld--
					leftNew--
				}
			case '-':
				if leftOld > 0 {
					line.kind, line.old = '-', old
					old++
					leftOld--
				}
			case '+':
				if leftNew > 0 {
					line.kind, line.next = '+', next
					next++
					leftNew--
				}
			case '\\': // A no-final-newline marker consumes neither side.
			default:
				leftOld, leftNew = 0, 0
			}
		}
		lines = append(lines, line)
	}
	return lines
}

// parseHunkHeader reads a hunk header's start lines and counts. A header whose
// numbers do not fit in an int, or whose range ends past the largest int, is
// not a header: the caller keeps it as literal text.
func parseHunkHeader(text string) (old, next, leftOld, leftNew int, ok bool) {
	match := diffHunk.FindStringSubmatch(text)
	if match == nil {
		return 0, 0, 0, 0, false
	}
	number := func(s string) int {
		if s == "" { // An omitted count is 1.
			return 1
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			ok = false
		}
		return n
	}
	ok = true
	old, leftOld = number(match[1]), number(match[2])
	next, leftNew = number(match[3]), number(match[4])
	if !ok || old > math.MaxInt-leftOld || next > math.MaxInt-leftNew {
		return 0, 0, 0, 0, false
	}
	return old, next, leftOld, leftNew, true
}

// View makes the diff. Call it once; it follows SetPatch by itself. Give
// the returned element a height or a share of a sized parent with Grow.
// Text can be selected and copied; the original +/- prefixes distinguish
// changes without relying on color.
func (v *DiffView) View() ui.Element {
	v.signals()
	width := func() float32 { return float32(max(v.digits.Get(), 4)) * TextSize(8) }
	code := themeColor(func(tc ThemeColors) style.Color { return tc.Code })
	v.list = ui.List(v.lines, func(l diffLine) diffKey { return l.key }, func(line diffLine, _ ui.ListRow) {
		bg, fg := code, themed(func(t *ui.Theme) style.Color { return t.Text })
		switch line.kind {
		case '+':
			bg = themed(func(t *ui.Theme) style.Color { return ToneFill(t, Success) })
		case '-':
			bg = themed(func(t *ui.Theme) style.Color { return ToneFill(t, Danger) })
		case '@':
			bg = themed(func(t *ui.Theme) style.Color { return ToneFill(t, Accent) })
			fg = themed(func(t *ui.Theme) style.Color { return ToneColor(t, Accent) })
		}
		ui.Row().Style(style.Gap(SpaceS), style.Padding(2, SpaceS), style.Align(style.Start), style.Background(bg)).Children(func() {
			old, next := "", ""
			if line.old > 0 {
				old = fmt.Sprint(line.old)
			}
			if line.next > 0 {
				next = fmt.Sprint(line.next)
			}
			Mono(old).Style(style.Width(width), style.TextColor(style.Palette.TextMuted)).AccessHidden(true)
			Mono(next).Style(style.Width(width), style.TextColor(style.Palette.TextMuted)).AccessHidden(true)
			Mono(line.text).Style(style.TextColor(fg), style.Wrap(true), style.Grow(1), style.Basis(0)).Selectable()
		})
	}).RowLabel(func(l diffLine) string { return l.text })
	return v.list.Label("Changes").Style(style.Background(code)).Element
}
