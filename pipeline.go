package frostui

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StepState is the state of one item of a Pipeline.
type StepState int

const (
	// StepReady waits for a run.
	StepReady StepState = iota
	// StepQueued is in the run, after the items before it.
	StepQueued
	// StepRunning runs now.
	StepRunning
	// StepDone ended well.
	StepDone
	// StepFailed ended with an error.
	StepFailed
	// StepHeld is left out of the run, as an item that waits for the
	// user's confirmation.
	StepHeld
	// StepSkipped was left out by the user or canceled.
	StepSkipped
)

// StateOf maps a job's state to a step's.
func StateOf(j *Job) StepState {
	if j == nil {
		return StepReady
	}
	switch j.State {
	case JobQueued:
		return StepQueued
	case JobRunning:
		return StepRunning
	case JobDone:
		return StepDone
	case JobFailed:
		return StepFailed
	}
	return StepSkipped
}

// Step is one item of a pipeline stage: a package, a mailbox, a file.
type Step struct {
	Title string
	Note  string
	State StepState
}

// Stage is one column of a Pipeline: a source of work, as an account.
type Stage struct {
	Title, Icon string
	Note        string
	Steps       []Step
	// Empty is what the stage says when it has no steps ("Up to date").
	Empty string
}

// Pipeline draws stages side by side, left to right, each a column of
// steps, with arrows between the stages: one run across sources. Screen
// readers hear it as a list named "Pipeline"; chain Label on the result to
// name the run.
func Pipeline(stages []Stage) ui.Element {
	return ui.Row().Style(style.Gap(SpaceS), style.Align(style.Start)).Role(ui.RoleList).Label("Pipeline").Children(func() {
		for i, st := range stages {
			if i > 0 {
				ui.Box().Key(i * 2).Style(style.Padding(34, 0, 0, 0)).Children(func() {
					Icon("go-next").Style(style.TextColor(style.Palette.TextMuted))
				})
			}
			ui.Column().Key(i*2+1).Style(style.Grow(1), style.Basis(0), style.Gap(6), style.Align(style.Stretch)).Children(func() {
				ui.Row().Style(style.Gap(6), style.Padding(0, 2, 4, 2), style.Align(style.Center)).Children(func() {
					stageIcon(st)
					ui.Text(st.Title).Style(style.FontWeight(style.Bold), textSize(13), style.SingleLine(true), style.Grow(1))
					if st.Note != "" {
						Caption(st.Note).Style(style.SingleLine(true))
					}
				})
				if len(st.Steps) == 0 {
					empty := st.Empty
					if empty == "" {
						empty = "Nothing to do"
					}
					ui.Row().Style(style.Padding(8, 10), style.Radius(RadiusChip), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(0.6))).Children(func() {
						Muted(empty).Style(style.SingleLine(true))
					})
				}
				for _, step := range st.Steps {
					stepChip(step)
				}
			})
		}
	})
}

func stageIcon(st Stage) {
	running, failed, done, all := false, false, 0, 0
	for _, s := range st.Steps {
		switch s.State {
		case StepRunning, StepQueued:
			running = running || s.State == StepRunning
		case StepFailed:
			failed = true
		case StepDone:
			done++
		}
		if s.State != StepHeld {
			all++
		}
	}

	switch {
	case running:
		ui.Spinner().Label(st.Title + " running")
	case failed:
		Icon("dialog-error").Style(style.TextColor(style.Palette.Danger))
	case all > 0 && done == all:
		Icon("object-select").Style(style.TextColor(style.Palette.Success))
	default:
		Icon(st.Icon).Style(style.TextColor(style.Palette.TextMuted))
	}
}

func stepChip(s Step) {
	border, bg := style.Palette.Border, style.Attr(panelFace())
	opacity := float32(1)
	switch s.State {
	case StepRunning:
		border, bg = style.Palette.Accent, style.Background(style.Palette.Accent.Alpha(0.12))
	case StepDone:
		border = style.Palette.Success.Alpha(0.5)
	case StepFailed:
		border, bg = style.Palette.Danger, style.Background(style.Palette.Danger.Alpha(0.1))
	case StepHeld, StepSkipped:
		opacity = 0.55
	}
	ui.Row().Style(style.Gap(SpaceS), style.Padding(7, 10), style.Radius(RadiusChip), bg, style.BorderWidth(1), style.BorderColor(border), style.Opacity(opacity), style.Align(style.Center)).Role(ui.RoleListItem).Label(s.Title + ", " + stepWord(s.State)).Children(func() {
		switch s.State {
		case StepRunning:
			ui.Spinner().Label("Running")
		case StepDone:
			Icon("object-select").Style(style.TextColor(style.Palette.Success))
		case StepFailed:
			Icon("dialog-error").Style(style.TextColor(style.Palette.Danger))
		case StepHeld:
			Icon("changes-prevent").Style(style.TextColor(style.Palette.TextMuted))
		case StepSkipped:
			Icon("media-skip-forward").Style(style.TextColor(style.Palette.TextMuted))
		case StepQueued:
			Icon("content-loading").Style(style.TextColor(style.Palette.TextMuted))
		default:
			Icon("software-update-available").Style(style.TextColor(style.Palette.TextMuted))
		}
		ui.Text(s.Title).Style(textSize(12.5), style.SingleLine(true), style.Grow(1))
		if s.Note != "" {
			Caption(s.Note).Style(style.SingleLine(true))
		}
	})
}

func stepWord(s StepState) string {
	return [...]string{"ready", "queued", "running", "done", "failed", "held", "skipped"}[s]
}

// JobCard is the rail's card for the running job: its title, the batch's
// progress and "Job 2 of 5". A title that does not fit beside the icons
// wraps to at most three lines on its own row. The status wraps to at most four lines;
// activating it opens the full text in a dialog whose focusable text scrolls
// with the keyboard. It shows nothing while the queue is idle, and follows
// the queue by itself.
func JobCard(q *Jobs) {
	var info Info
	info.View()
	type shown struct {
		id       int
		stopping bool
	}
	ui.DynamicOn(func() shown {
		if cur := q.Current(); cur != nil {
			return shown{cur.ID, q.Stopping()}
		}
		return shown{}
	}, func(k shown) {
		cur := ui.Untrack(q.Current)
		if k.id == 0 || cur == nil {
			return
		}
		ui.Column().Style(style.Gap(jobCardGap), style.Padding(10, 12), style.Radius(RadiusChip), style.Background(style.Palette.Accent.Alpha(0.10)), style.BorderWidth(1), style.BorderColor(style.Palette.Accent.Alpha(0.35)), style.Align(style.Stretch)).Role(ui.RoleStatus).Label(cur.Title).Children(func() {
			jobCardHeader(cur, k.stopping, q.CancelAll)
			ui.ProgressBar(q.BatchFraction).Label("Progress")
			status := func() string {
				if q.Stopping() {
					return "Finishing; the queued jobs were dropped"
				}
				if st := q.Current(); st != nil && st.Status != "" {
					return st.Status
				}
				done, total := q.Batch()
				return sprintf("Job %d of %d", done+1, total)
			}
			ui.ButtonBase().Style(style.Width(style.Fill), style.Direction(style.Vertical), style.Align(style.Stretch), style.Justify(style.Start), style.NoShrink(false), style.Cursor(style.CursorPointer)).
				Label(status).Tooltip("Open the full job status").HasPopup(ui.PopupDialog).Expanded(info.Showing).
				OnClick(func() {
					text := status()
					info.Show(cur.Title+" status", func() {
						// Tab reaches the text for scrolling. Inset its ring so the
						// surrounding ScrollView does not clip it.
						Body(text).Style(style.Wrap(true)).Selectable().Focusable().FocusRingOffset(-2)
					})
				}).
				Children(func() {
					Caption(status).Style(style.Wrap(true), style.MaxLines(4))
				})
		})
	})
}

const jobCardGap = 6

// jobCardHeader uses a single set of elements in either arrangement. The
// Placer chooses from their intrinsic sizes and the header's assigned
// width during layout, not from a title that was cut in a previous frame.
func jobCardHeader(job *Job, stopping bool, cancel func()) {
	h := &jobHeader{ctx: ui.Current(), multiline: strings.ContainsAny(job.Title, "\r\n")}
	ui.Box().Style(style.Width(style.Fill)).Placer(h).Children(func() {
		h.spinner = ui.Spinner().Label("Working")
		h.title = ui.Text(job.Title).Style(textSize(12.5), style.FontWeight(style.Bold), style.Wrap(true), style.MaxLines(3))
		if !stopping {
			stop := "Stop: drop the queued jobs and cancel this one"
			if job.Unstoppable {
				stop = "Stop: drop the queued jobs; this one cannot be stopped and finishes first"
			}
			h.stop = IconButton("process-stop", stop).OnClick(cancel)
		}
	})
}

type jobHeader struct {
	ctx                  *ui.Context
	spinner, title, stop ui.Element
	multiline            bool
	height               float32
}

// The header fills the card horizontally and reports its height back to
// MyGo, which remeasures it in this frame if Place changed that height.
func (h *jobHeader) ContentSize() (float32, float32) { return 0, h.height }

func (h *jobHeader) Place(width, _ float32) {
	const unbounded = 1e30
	spinW, spinH := h.spinner.MeasureWithin(unbounded, unbounded)
	stopW, stopH := h.stop.MeasureWithin(unbounded, unbounded)
	titleX := spinW + SpaceS
	titleW := width - titleX
	if stopW > 0 {
		titleW -= stopW + SpaceS
	}
	wantW, titleH := h.title.MeasureWithin(unbounded, unbounded)
	iconH := max(spinH, stopH)
	rowH := max(iconH, titleH)
	titleY := (rowH - titleH) / 2
	if h.multiline || wantW > titleW {
		titleX, titleW = 0, width
		_, titleH = h.title.MeasureWithin(width, unbounded)
		rowH = iconH
		titleY = rowH + jobCardGap
	}
	h.height = max(rowH, titleY+titleH)

	rtl := h.ctx.Direction() == ui.RightToLeft
	place := func(el ui.Element, x, y, w, height float32) {
		if rtl {
			x = width - x - w
		}
		el.Place(x, y, w, height)
	}
	place(h.spinner, 0, (rowH-spinH)/2, spinW, spinH)
	place(h.title, titleX, titleY, titleW, titleH)
	place(h.stop, width-stopW, (rowH-stopH)/2, stopW, stopH)
}
