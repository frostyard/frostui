package frostui

import (
	"context"
	"fmt"
	"image"
	"runtime"
	"strings"
	"testing"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/frostyard/frostui/frostuitest"
)

// The tests of the rows, wizard parts, toasts and other pieces that apps
// first wrote as helpers of their own (docs/design/frostui.md).

func TestDurationFormats(t *testing.T) {
	for d, want := range map[time.Duration]string{
		0: "0s", 8 * time.Second: "8s", 1400 * time.Millisecond: "1s", 63 * time.Second: "1m 03s",
		3723 * time.Second: "1h 02m",
	} {
		if got := Duration(d); got != want {
			t.Errorf("Duration(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestRunSummaryCountsEndedJobs(t *testing.T) {
	jobs := []*Job{{State: JobDone}, {State: JobFailed}, {State: JobDone}, {State: JobCanceled}, {State: JobRunning}}
	if got := RunSummary(jobs); got != "2 done · 1 failed · 1 canceled" {
		t.Errorf("RunSummary = %q", got)
	}
	if got := RunSummary([]*Job{{State: JobQueued}}); got != "" {
		t.Errorf("RunSummary of a batch that did not end = %q", got)
	}
}

func TestBatchJobsKeepsQueueOrderUntilIdle(t *testing.T) {
	loop := frostuitest.NewLoop()
	q := NewJobs(loop.Post, nil)
	gate := make(chan struct{})
	job := func(key string) *Job {
		return &Job{Title: key, Source: "s", Key: key, Run: func(context.Context, *Progress) error {
			if key == "a" {
				<-gate
			}
			return nil
		}}
	}
	q.Enqueue(job("a"), job("b"))
	q.Enqueue(job("c"))
	keys := func() string {
		var out []string
		for _, j := range q.BatchJobs() {
			out = append(out, j.Key)
		}
		return strings.Join(out, "")
	}
	if got := keys(); got != "abc" {
		t.Errorf("BatchJobs while a runs = %q", got)
	}
	close(gate)
	loop.RunUntil(t, func() bool { return !q.Busy() })
	if got := keys(); got != "" {
		t.Errorf("BatchJobs of an idle queue = %q", got)
	}
}

func TestSquareAvatarShowsInitials(t *testing.T) {
	for in, want := range map[string]string{"Mission Center": "MC", "fzf": "F", "JetBrains Mono Nerd Font": "JM", "": "?", "élan vital": "ÉV"} {
		if got := Initials(in); got != want {
			t.Errorf("Initials(%q) = %q, want %q", in, got, want)
		}
	}
	tt := ui.NewTester(func() {
		ui.Row().Children(func() { SquareAvatar("Mission Center", 40) })
	}, 200, 100)
	if r, ok := tt.Find("MC"); !ok || r.W > 40 {
		t.Errorf("avatar text %v %v: %q", r, ok, tt.Texts())
	}
}

func TestPillsShowTheirText(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Row().Style(mygostyle.Gap(SpaceS)).Children(func() {
			ColorPill("Cask", mygostyle.RGB(120, 60, 200))
			DotPill("Update", mygostyle.Palette.Accent).Tooltip("Update to 2.0")
		})
	}, 300, 100)
	for _, want := range []string{"Cask", "Update"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
}

func TestPillTabsChooseATab(t *testing.T) {
	sel := ui.NewSignal(0)
	tabs := []Tab{{Title: "Installed", Icon: "package-x-generic"}, {Title: "Bundles", Icon: "view-list-bullet"}}
	tt := ui.NewTester(func() {
		ui.Row().Children(func() { PillTabs(sel, tabs) })
	}, 400, 100)
	if _, ok := tt.AccessByRole(ui.RoleTab, "Bundles"); !ok {
		t.Fatalf("no Bundles tab: %q", tt.Texts())
	}
	if err := tt.Click("Bundles"); err != nil {
		t.Fatal(err)
	}
	if sel.Peek() != 1 {
		t.Errorf("selected = %d after clicking Bundles", sel.Peek())
	}
}

func TestSoftSelectionTintsOnlyTheChoice(t *testing.T) {
	for _, base := range []*ui.Theme{ui.LightTheme(), ui.DarkTheme()} {
		accent, text := base.Accent, base.Text
		s := SoftSelection(base)
		if s.Accent == accent || s.InactiveAccent != s.Accent || s.AccentText != text {
			t.Errorf("dark=%v: accent %v inactive %v text %v", base.Dark, s.Accent, s.InactiveAccent, s.AccentText)
		}
		if base.Accent != accent || s.Background != base.Background {
			t.Error("SoftSelection changed the theme it was given, or more than the selection")
		}
	}
}

func TestKeyValuesStyleSetsTheKeyColumn(t *testing.T) {
	valueX := func(style ...KeyValuesStyle) float32 {
		tt := ui.NewTester(func() {
			KeyValues([]KeyValue{{Key: "ID", Value: "org.example.App", Mono: true}, {Key: "Origin", Value: "flathub"}}, style...)
		}, 400, 200)
		r, ok := tt.Find("flathub")
		if !ok {
			t.Fatalf("no value: %q", tt.Texts())
		}
		return r.X
	}
	wide, narrow := valueX(), valueX(KeyValuesStyle{KeyWidth: 72, Gap: 10, FontSize: 12.5})
	if wide-narrow < 40 || wide-narrow > 56 {
		t.Errorf("value at %v by default and %v with a 72 DIP key column", wide, narrow)
	}
}

func TestSectionHeaderLinesUp(t *testing.T) {
	tt := ui.NewTester(func() {
		SectionHeader(SectionHead{Icon: "computer", Title: "System", Note: "From snosi-health", Aside: "2 hidden", Quiet: true})
		Section("", "Apps", "", func() { Body("content") })
	}, 600, 200)
	for _, want := range []string{"System", "From snosi-health", "2 hidden", "Apps", "content"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	note, _ := tt.Find("From snosi-health")
	aside, _ := tt.Find("2 hidden")
	if aside.X < 500 || aside.X < note.X+note.W {
		t.Errorf("the aside (%v) does not sit at the end, after the note (%v)", aside, note)
	}
}

func TestJobStatusShowsEachState(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status RowStatus
		texts  []string
		access string
		none   bool
	}{
		{name: "queued", status: RowStatus{State: StepQueued, Text: "Queued", Label: "Queued: Firefox", Compact: true}, texts: []string{"Queued"}, access: "Queued: Firefox"},
		{name: "running", status: RowStatus{State: StepRunning, Text: "Cleaning…"}, texts: []string{"Cleaning…"}, access: "Cleaning…"},
		{name: "done pill", status: RowStatus{State: StepDone, Text: "Updated", Compact: true}, texts: []string{"Updated"}},
		{name: "done", status: RowStatus{State: StepDone, Text: "Cleaned", Tooltip: "Cleaned at 09:30"}, texts: []string{"Cleaned"}},
		{name: "failed icon", status: RowStatus{State: StepFailed, Text: "Failed", Tooltip: "signature mismatch", Compact: true}, access: "Failed"},
		{name: "failed", status: RowStatus{State: StepFailed, Text: "Failed", Tooltip: "exit 1"}, texts: []string{"Failed"}},
		{name: "note", status: RowStatus{State: StepSkipped, Text: "Previewed"}, texts: []string{"Previewed"}},
		{name: "nothing", status: RowStatus{}, none: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ui.Row().Style(mygostyle.Gap(6)).Children(func() { JobStatus(tc.status) })
			}, 300, 80)
			for _, want := range tc.texts {
				if !tt.HasText(want) {
					t.Errorf("missing %q in %q", want, tt.Texts())
				}
			}
			if tc.access != "" {
				if _, ok := tt.AccessNamed(tc.access); !ok {
					t.Errorf("nothing is named %q: %q", tc.access, tt.Texts())
				}
			}
			if tc.none && len(tt.Texts()) != 0 {
				t.Errorf("an empty status drew %q", tt.Texts())
			}
		})
	}
}

func TestVersionChangeShowsTheArrowBetweenTwo(t *testing.T) {
	draw := func(from, to string) *ui.Tester {
		return ui.NewTester(func() {
			ui.Row().Children(func() { VersionChange(from, to) })
		}, 300, 60)
	}
	if tt := draw("1.0", "2.0"); !tt.HasText("1.0") || !tt.HasText("→") || !tt.HasText("2.0") {
		t.Errorf("both: %q", tt.Texts())
	}
	if tt := draw("", "2.0"); tt.HasText("→") || !tt.HasText("2.0") {
		t.Errorf("new only: %q", tt.Texts())
	}
}

func TestCommandRowRunsItsAction(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		CommandRow(CommandItem{
			Icon: "user-trash", Title: "Clean up Homebrew", Command: "brew cleanup --prune=all", Admin: true,
			Status: func() { JobStatus(RowStatus{State: StepDone, Text: "Cleaned"}) },
			Action: func() {
				ui.Button("Clean").Label("Clean: Clean up Homebrew").OnClick(func() {
					clicks++
				})
			},
		})
	}, 700, 80)
	for _, want := range []string{"Clean up Homebrew", "brew cleanup --prune=all", "admin", "Cleaned"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	if err := tt.Click("Clean: Clean up Homebrew"); err != nil || clicks != 1 {
		t.Errorf("click: %v, clicks %d", err, clicks)
	}
}

func TestStepTileShowsItsValue(t *testing.T) {
	tt := ui.NewTester(func() {
		StepTile(Tile{Icon: "object-select", Caption: "Booted · running now", Value: "2026.11.05", Detail: "sha256:0a1b2c3d",
			DetailTooltip: "sha256:0a1b2c3d4e5f", Pill: "pinned", PillIcon: "changes-prevent", Current: true})
		StepTile(Tile{Icon: "document-revert", Caption: "Rollback", Value: "none", Dim: true})
	}, 500, 200)
	for _, want := range []string{"Booted · running now", "2026.11.05", "sha256:0a1b2c3d", "pinned", "Rollback", "none"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
}

func TestSwitchRowReportsAChange(t *testing.T) {
	model, changes := ui.NewSignal(false), 0
	tt := ui.NewTester(func() {
		SwitchRow("Send problem reports", "Off: nothing is sent", model).OnChange(func() {
			changes++
		})
		SwitchRow("Plain", "", ui.NewSignal(false))
	}, 400, 120)
	sw, ok := tt.AccessByRole(ui.RoleSwitch, "Send problem reports")
	if !ok || sw.Checked {
		t.Fatalf("switch %+v %v", sw, ok)
	}
	if !tt.HasText("Off: nothing is sent") || !tt.HasText("Plain") {
		t.Errorf("texts %q", tt.Texts())
	}
	tt.ClickAt(sw.Bounds.Center())
	if !model.Peek() || changes != 1 {
		t.Errorf("model %v after %d changes", model.Peek(), changes)
	}
}

func TestDisclosureCardOpensInTheFrameOfTheClick(t *testing.T) {
	open, toggles := ui.NewSignal(false), 0
	tt := ui.NewTester(func() {
		DisclosureCard(open, Disclosure{
			Icon: "dialog-warning", Title: "Disk almost full", Subtitle: "sda1 · today",
			Trailing: func() { Pill("3×", Warning) },
			Body:     func() { Body("Free some space") },
			OnToggle: func(bool) { toggles++ },
		})
	}, 600, 300)
	if tt.HasText("Free some space") || !tt.HasText("3×") {
		t.Fatalf("closed card: %q", tt.Texts())
	}
	if err := tt.Click("Disk almost full"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() || toggles != 1 || !tt.HasText("Free some space") {
		t.Errorf("open %v, toggles %d, texts %q", open.Peek(), toggles, tt.Texts())
	}
	if head, ok := tt.AccessNamed("Disk almost full"); !ok || !head.Expanded {
		t.Errorf("head %+v", head)
	}
}

func TestTileGridWraps(t *testing.T) {
	names := []string{"first", "second", "third"}
	tt := ui.NewTester(func() {
		TileGrid().Children(func() {
			for i, name := range names {
				ui.Box().Key(i).Style(mygostyle.Width(150), mygostyle.Height(40)).Label(name).Role(ui.RoleImage)
			}
		})
	}, 400, 200)
	var at []ui.Rect
	for _, name := range names {
		info, ok := tt.AccessNamed(name)
		if !ok {
			t.Fatalf("no %s tile", name)
		}
		at = append(at, info.Bounds)
	}
	if at[1].Y != at[0].Y || at[1].X <= at[0].X || at[2].Y <= at[0].Y {
		t.Errorf("tiles at %v: want two on the first line and the third wrapped", at)
	}
}

func TestCodeDialogReportsActionAndCancel(t *testing.T) {
	report := &CodeText{Title: "Report this problem?", Summary: "This is the exact report.", Text: "kind: crash\n  code: 1", Action: "Send"}
	shown, acted, canceled := ui.NewSignal(report), 0, 0
	tt := ui.NewTester(func() {
		CodeDialog(shown, func(*CodeText) { acted++ }, func(*CodeText) { canceled++ })
	}, 900, 700)
	if !tt.HasText("Report this problem?") || !tt.HasText("This is the exact report.") {
		t.Fatalf("dialog: %q", tt.Texts())
	}
	if err := tt.Click("Send"); err != nil {
		t.Fatal(err)
	}
	if acted != 1 || canceled != 0 || shown.Peek() != nil {
		t.Errorf("acted %d canceled %d open %v", acted, canceled, shown.Peek() != nil)
	}
	shown.Set(report)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if canceled != 1 || shown.Peek() != nil {
		t.Errorf("Escape: canceled %d, open %v", canceled, shown.Peek() != nil)
	}
}

func TestHeroAndStepDots(t *testing.T) {
	tt := ui.NewTester(func() {
		StepDots(5, 1)
		Hero(HeroIcon{Name: "network-offline", Tone: Warning}, "No internet", "Connect later.")
		Hero(HeroIcon{Busy: true}, "Checking", "")
	}, 600, 500)
	if _, ok := tt.AccessByRole(ui.RoleProgress, "2 / 5"); !ok {
		t.Errorf("no step indicator at 2 / 5: %q", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleHeading, "No internet"); !ok {
		t.Errorf("no heading: %q", tt.Texts())
	}
	for _, want := range []string{"Connect later.", "Checking"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
}

func TestTopToastsCloseWithTheirButton(t *testing.T) {
	added := false
	tt := ui.NewTester(func() {
		c := ui.Current()
		if !added {
			c.AddToast(ui.Toast{Title: "The configuration has an error", Type: "error", Timeout: -1})
			added = true
		}
		TopToasts("Close")
		Body("page")
	}, 800, 400)
	r, ok := tt.Find("The configuration has an error")
	if !ok || r.Y > 100 {
		t.Fatalf("toast at %v (%v): %q", r, ok, tt.Texts())
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if tt.HasText("The configuration has an error") {
		t.Error("the toast stayed after Close")
	}
}

// colorDistance is the largest difference of two colors' channels.
func colorDistance(a, b mygostyle.Color) int {
	d := 0
	for _, p := range [][2]uint8{{a.R, b.R}, {a.G, b.G}, {a.B, b.B}} {
		d = max(d, abs(int(p[0])-int(p[1])))
	}
	return d
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// pixel is the color of the frame at x, y. Each call draws a new copy of
// the whole frame, so a loop over many pixels takes the frame once with
// tt.Image and reads it with pixelAt: a copy per pixel runs the js/wasm
// tests out of memory.
func pixel(tt *ui.Tester, x, y float32) mygostyle.Color {
	return pixelAt(tt.Image(), x, y)
}

// pixelAt is the color of img at x, y.
func pixelAt(img *image.RGBA, x, y float32) mygostyle.Color {
	p := img.RGBAAt(int(x), int(y))
	// A literal: it is only compared, never given to a style attribute.
	return mygostyle.Color{R: p.R, G: p.G, B: p.B, A: p.A}
}

// faceEnds returns a button's face near its leading and its trailing edge,
// halfway down, inside its border and its corners.
func faceEnds(tt *ui.Tester, b ui.Rect) (lead, trail mygostyle.Color) {
	y := b.Y + b.H/2
	return pixel(tt, b.X+4, y), pixel(tt, b.X+b.W-5, y)
}

// onAccentFace reports why the face of b is not MyGo's primary face, the
// theme's accent from edge to edge, or "" when it is. The brand gradient
// the kit drew before MyGo 1.0 is gone (ADR-0011's layer on top of MyGo).
func onAccentFace(tt *ui.Tester, th *ui.Theme, b ui.Rect) string {
	lead, trail := faceEnds(tt, b)
	switch {
	case colorDistance(lead, th.Accent) > 6:
		return fmt.Sprintf("leading edge %v is not the accent %v", lead, th.Accent)
	case colorDistance(trail, th.Accent) > 6:
		return fmt.Sprintf("trailing edge %v is not the accent %v", trail, th.Accent)
	}
	return ""
}

// labelInk is the pixel of b, inside its border and its corners, farthest from
// its face: a label's ink, light on a dark face or dark on a light one.
func labelInk(tt *ui.Tester, b ui.Rect, face mygostyle.Color) mygostyle.Color {
	best, far := face, -1
	img := tt.Image()
	for y := b.Y + 4; y < b.Y+b.H-4; y++ {
		for x := b.X + 4; x < b.X+b.W-4; x++ {
			if p := pixelAt(img, x, y); colorDistance(p, face) > far {
				best, far = p, colorDistance(p, face)
			}
		}
	}
	return best
}

// TestPrimaryButtonDrawsTheAccentFace draws PrimaryButton, enabled and
// disabled, in the dark and the light Frostyard theme. Its face is MyGo's
// primary face, the accent, and its label is in the accent's text.
// Disabled, face and label show at half their opacity over the window,
// and a click on it reports nothing.
func TestPrimaryButtonDrawsTheAccentFace(t *testing.T) {
	for _, dark := range []bool{true, false} {
		var th *ui.Theme
		clicks := 0
		tt := ui.NewTesterWith(func() {
			th = Adapt()
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.Background(th.Background), mygostyle.Padding(20), mygostyle.Gap(20), mygostyle.Align(mygostyle.Start)).Children(func() {
				PrimaryButton("Save changes").Style(mygostyle.Width(180)).OnClick(func() {
					clicks++
				})
				PrimaryButton("Apply update").Style(mygostyle.Width(180)).Disabled(true).OnClick(func() {
					clicks++
				})
			})
		}, 400, 200, ui.TesterOptions{Dark: dark})
		tt.Frame()
		on, ok := tt.AccessByRole(ui.RoleButton, "Save changes")
		off, ok2 := tt.AccessByRole(ui.RoleButton, "Apply update")
		if !ok || !ok2 {
			t.Fatalf("dark=%v: buttons missing: %q", dark, tt.Texts())
		}
		if why := onAccentFace(tt, th, on.Bounds); why != "" {
			t.Errorf("dark=%v: enabled face: %s", dark, why)
		}
		// Disabled: each point of the face is half the enabled face's
		// over the window's background.
		onLead, onTrail := faceEnds(tt, on.Bounds)
		offLead, offTrail := faceEnds(tt, off.Bounds)
		for _, p := range [][2]mygostyle.Color{{onLead, offLead}, {onTrail, offTrail}} {
			want := p[0].Alpha(0.5).Over(th.Background)
			if colorDistance(p[1], want) > 6 {
				t.Errorf("dark=%v: disabled face %v, want %v (half of %v over %v)", dark, p[1], want, p[0], th.Background)
			}
		}

		// The labels' ink, where the system draws text: js/wasm's Tester
		// has no text engine and paints no glyphs. Elsewhere the check
		// runs, so a missing native text engine fails it.
		if runtime.GOOS == "js" {
			t.Logf("dark=%v: js/wasm paints no glyphs: no label ink to check", dark)
		} else {
			ink := labelInk(tt, on.Bounds, onLead)
			if colorDistance(ink, th.AccentText) > 48 {
				t.Errorf("dark=%v: label ink %v, want the accent's text %v", dark, ink, th.AccentText)
			}
			// MyGo dims each paint of a disabled element: the label is
			// half its ink over the dimmed face around it.
			offFace := offLead
			offInk := labelInk(tt, off.Bounds, offFace)
			if want := ink.Alpha(0.5).Over(offFace); colorDistance(offInk, want) > 24 || colorDistance(offInk, ink) < 12 {
				t.Errorf("dark=%v: disabled label ink %v, want near %v (half of %v over the dimmed face %v)", dark, offInk, want, ink, offFace)
			}
		}

		if err := tt.Click("Save changes"); err != nil {
			t.Fatal(err)
		}
		_ = tt.Click("Apply update")
		if clicks != 1 {
			t.Errorf("dark=%v: clicks %d, want 1 (the disabled button reports none)", dark, clicks)
		}
	}
}

// TestDialogActionsUseThePrimaryButton draws the kit's dialogs in the
// Frostyard theme: the action of a confirmation and of CodeDialog is on
// the accent, MyGo's primary face, and a destructive confirmation's is not.
func TestDialogActionsUseThePrimaryButton(t *testing.T) {
	for _, tc := range []struct {
		name, action string
		brand        bool
		view         func()
	}{
		{"confirmation", "Turn on", true, func() {
			d := Dialogs{}
			d.Ask(Confirm{Title: "Turn on sync?", Action: "Turn on"})
			d.View()
		}},
		{"destructive confirmation", "Delete", false, func() {
			d := Dialogs{}
			d.Ask(Confirm{Title: "Delete it?", Action: "Delete", Destructive: true})
			d.View()
		}},
		{"code dialog", "Send", true, func() {
			CodeDialog(ui.NewSignal(&CodeText{Title: "Report this problem?", Text: "kind: crash", Action: "Send"}), nil, nil)
		}},
	} {
		var th *ui.Theme
		tt := ui.NewTesterWith(func() {
			th = Adapt()
			tc.view()
		}, 900, 700, ui.TesterOptions{Dark: true})
		tt.Frame()
		b, ok := tt.AccessByRole(ui.RoleButton, tc.action)
		if !ok {
			t.Fatalf("%s: no %s button: %q", tc.name, tc.action, tt.Texts())
		}
		why := onAccentFace(tt, th, b.Bounds)
		if tc.brand && why != "" {
			t.Errorf("%s: action face: %s", tc.name, why)
		}
		if !tc.brand && why == "" {
			t.Errorf("%s: the action is on the accent, want the danger fill", tc.name)
		}
	}
}

// KeyValues' values follow the desktop's text size while they show, as
// every kit text does: a style's FontSize is given at the usual size.
func TestKeyValuesFollowTheTextSize(t *testing.T) {
	var c *ui.Context
	tt := ui.NewTester(func() {
		c = ui.Current()
		KeyValues([]KeyValue{{Key: "ID", Value: "org.example.App", Mono: true}, {Key: "Origin", Value: "flathub"}},
			KeyValuesStyle{FontSize: 12.5})
	}, 600, 300)
	tt.Frame()
	mono, plain := rect(t, tt, "org.example.App"), rect(t, tt, "flathub")
	big := *ui.LightTheme()
	big.FontSize *= 2
	c.SetTheme(&big)
	tt.Frame()
	if got := rect(t, tt, "org.example.App"); got.H < mono.H*1.6 {
		t.Errorf("the monospaced value is %v high at twice the text size, %v before", got.H, mono.H)
	}
	if got := rect(t, tt, "flathub"); got.H < plain.H*1.6 {
		t.Errorf("the value is %v high at twice the text size, %v before", got.H, plain.H)
	}
}
