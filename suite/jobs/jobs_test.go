package jobs_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/frostyard/frostui/suite/jobs"
)

func TestJobsRunInOrder(t *testing.T) {
	started := make(chan string, 3)
	release := make(chan struct{})
	idle := make(chan []jobs.JobView, 1)
	q := jobs.New(jobs.Options{OnIdle: func(batch []jobs.JobView) { idle <- batch }})
	q.Enqueue(jobs.Job{Title: "first", Run: func(_ context.Context, p *jobs.Progress) error {
		p.Set(0.4, "working")
		started <- "first"
		<-release
		return nil
	}}, jobs.Job{Title: "second", Run: func(context.Context, *jobs.Progress) error {
		started <- "second"
		return nil
	}})
	if got := <-started; got != "first" {
		t.Fatalf("started %q first", got)
	}
	q.Enqueue(jobs.Job{Title: "third", Run: func(context.Context, *jobs.Progress) error {
		started <- "third"
		return nil
	}})
	snap := q.Snapshot()
	if batch := snap.State.Batch; len(batch) != 3 || snap.State.Current != batch[0].ID ||
		batch[0].Fraction != 0.4 || batch[0].Status != "working" || batch[1].State != jobs.Queued {
		t.Fatalf("running batch = %+v", snap.State)
	}
	snap.State.Batch[0].Title = "changed copy"
	close(release)
	for _, want := range []string{"second", "third"} {
		if got := <-started; got != want {
			t.Fatalf("started %q, want %q", got, want)
		}
	}
	batch := <-idle
	if len(batch) != 3 {
		t.Fatalf("completed batch = %+v", batch)
	}
	for i, title := range []string{"first", "second", "third"} {
		j := batch[i]
		if j.Title != title || j.State != jobs.Done || j.Fraction != 1 {
			t.Fatalf("completed job %d = %+v", i, j)
		}
	}
	if state := q.Snapshot().State; len(state.Batch) != 0 || len(state.History) != 3 || state.Current != 0 {
		t.Fatalf("idle state = %+v", state)
	}
}

func TestCancelAllSparesUnstoppable(t *testing.T) {
	started := make(chan context.Context, 1)
	release := make(chan struct{})
	dropped := make(chan error, 1)
	droppedRun := make(chan struct{}, 1)
	idle := make(chan []jobs.JobView, 1)
	q := jobs.New(jobs.Options{OnIdle: func(batch []jobs.JobView) { idle <- batch }})
	q.Enqueue(jobs.Job{Title: "unstoppable", Unstoppable: true, Run: func(ctx context.Context, _ *jobs.Progress) error {
		started <- ctx
		<-release
		return ctx.Err()
	}}, jobs.Job{Title: "drop", Done: func(err error) { dropped <- err }, Run: func(context.Context, *jobs.Progress) error {
		droppedRun <- struct{}{}
		return nil
	}})
	ctx := <-started
	q.CancelAll()
	if err := <-dropped; !errors.Is(err, context.Canceled) {
		t.Fatalf("dropped result = %v", err)
	}
	if err := ctx.Err(); err != nil {
		t.Fatalf("unstoppable job's context was canceled: %v", err)
	}
	if s := q.Snapshot().State; !s.Stopping || s.Current == 0 || s.BatchDone != 1 || s.Batch[1].State != jobs.Canceled {
		t.Fatalf("stopping state = %+v", s)
	}
	q.Enqueue(jobs.Job{Title: "new"})
	if !q.Snapshot().State.Stopping {
		t.Fatal("enqueue cleared Stopping before the unstoppable job returned")
	}
	close(release)
	batch := <-idle
	if want := []jobs.Status{jobs.Done, jobs.Canceled, jobs.Done}; len(batch) != len(want) ||
		batch[0].State != want[0] || batch[1].State != want[1] || batch[2].State != want[2] {
		t.Fatalf("completed batch = %+v", batch)
	}
	if q.Snapshot().State.Stopping {
		t.Fatal("Stopping stayed true after the unstoppable job returned")
	}
	select {
	case <-droppedRun:
		t.Fatal("dropped job ran")
	default:
	}
}

func TestPanicIsTheJobsError(t *testing.T) {
	finished := make(chan error, 1)
	idle := make(chan []jobs.JobView, 1)
	q := jobs.New(jobs.Options{OnIdle: func(batch []jobs.JobView) { idle <- batch }})
	q.Enqueue(jobs.Job{Title: "broken", Run: func(context.Context, *jobs.Progress) error {
		panic("boom")
	}, Done: func(err error) { finished <- err }}, jobs.Job{Title: "next"})
	err := <-finished
	if err == nil || err.Error() != "broken: panic: boom" {
		t.Fatalf("panic result = %v", err)
	}
	batch := <-idle
	if batch[0].Error != err.Error() || batch[0].State != jobs.Failed || batch[1].State != jobs.Done {
		t.Fatalf("completed batch = %+v", batch)
	}
}

func TestWailsEmitterForwardsJobEvent(t *testing.T) {
	event := jobs.Event{Sequence: 7, Lines: []jobs.Line{{ID: 1, Level: jobs.LevelInfo, Text: "started"}}}
	calls := 0
	emit := jobs.WailsEmitter(func(name string, data ...any) bool {
		calls++
		if name != "suite:jobs" || !reflect.DeepEqual(data, []any{event}) {
			t.Errorf("Wails event = %q, %v", name, data)
		}
		return true
	})
	emit(event)
	if calls != 1 {
		t.Fatalf("Wails callback ran %d times, want 1", calls)
	}
}

func TestSnapshotThenSequencedEvents(t *testing.T) {
	events := make(chan jobs.Event, 32)
	progress := make(chan *jobs.Progress)
	release := make(chan struct{})
	q := jobs.New(jobs.Options{LineLimit: 3, Emitter: func(event jobs.Event) { events <- event }})
	first := q.Snapshot()
	if first.Sequence != 0 || len(first.Lines) != 0 || first.LineLimit != 3 {
		t.Fatalf("initial snapshot = %+v", first)
	}
	q.Enqueue(jobs.Job{Title: "job", Source: "worker", Run: func(_ context.Context, p *jobs.Progress) error {
		progress <- p
		<-release
		return nil
	}})
	p := <-progress
	var workers sync.WaitGroup
	workers.Go(func() { p.Set(0.5, "halfway") })
	workers.Go(func() { p.Log(jobs.LevelWarn, "%s\r\nb\nc\nd\n", "a") })
	workers.Wait()
	// Start plus four output lines wraps a three-slot ring to a nonzero start.
	wrapped := q.Snapshot().Lines
	if len(wrapped) != 3 || wrapped[0].Text != "b" || wrapped[1].Text != "c" || wrapped[2].Text != "d" {
		t.Fatalf("wrapped console out of order: %+v", wrapped)
	}
	close(release)
	next := first.Sequence + 1
	var sawProgress bool
	for {
		e := <-events
		if e.Sequence != next {
			t.Fatalf("event sequence = %d, want %d", e.Sequence, next)
		}
		next++
		if e.State != nil && e.State.Current != 0 && e.State.Batch[0].Fraction == 0.5 {
			sawProgress = true
			e.State.Batch[0].Title = "changed event copy"
		}
		if e.State != nil && e.State.Current == 0 {
			break
		}
	}
	snap := q.Snapshot()
	if !sawProgress || snap.Sequence != next-1 || snap.State.History[0].Title != "job" {
		t.Fatalf("progress seen = %v, snapshot = %+v", sawProgress, snap)
	}
	var got []string
	for _, l := range snap.Lines {
		got = append(got, string(l.Level)+"/"+l.Source+"/"+l.Text)
	}
	if want := []string{"warn/worker/c", "warn/worker/d", "info/worker/✓ job"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("console = %q, want %q", got, want)
	}
	snap.Lines[0].Text = "changed snapshot"
	p.Log(jobs.LevelError, "late")
	p.Set(0, "late")
	if now := q.Snapshot(); now.Sequence != snap.Sequence || now.Lines[0].Text != "c" {
		t.Fatalf("late progress changed snapshot: %+v", now)
	}
	q.ClearConsole()
	if e := <-events; !e.Clear || e.Sequence != next || len(q.Snapshot().Lines) != 0 {
		t.Fatalf("clear event = %+v", e)
	}
	finished := make(chan struct{})
	q.Enqueue(jobs.Job{Title: "after clear", Done: func(error) { close(finished) }})
	e := <-events
	if len(e.Lines) != 1 || e.Lines[0].ID != snap.Lines[len(snap.Lines)-1].ID+1 {
		t.Fatalf("console ID did not advance after clear: %+v", e)
	}
	<-finished
}

func TestDefaultConsoleLimit(t *testing.T) {
	idle := make(chan struct{})
	q := jobs.New(jobs.Options{OnIdle: func([]jobs.JobView) { close(idle) }})
	q.Enqueue(jobs.Job{Title: "chatty", Run: func(_ context.Context, p *jobs.Progress) error {
		p.Log(jobs.LevelOutput, "%s", strings.Repeat("line\n", 1000))
		return nil
	}})
	<-idle
	s := q.Snapshot()
	if s.LineLimit != 1000 || len(s.Lines) != 1000 || s.Lines[0].ID != 3 || s.Lines[999].ID != 1002 {
		t.Fatalf("default console limit = %d, retained %d lines or incorrect bounds", s.LineLimit, len(s.Lines))
	}
}

func TestTerminalHistoryLimit(t *testing.T) {
	idle := make(chan struct{})
	q := jobs.New(jobs.Options{OnIdle: func([]jobs.JobView) { close(idle) }})
	q.Enqueue(make([]jobs.Job, 201)...)
	<-idle
	history := q.Snapshot().State.History
	if len(history) != 200 || history[0].ID != 2 || history[199].ID != 201 {
		t.Fatalf("terminal history has %d entries or incorrect bounds", len(history))
	}
}

func TestGapAsksForSnapshot(t *testing.T) {
	var received []jobs.Event
	q := jobs.New(jobs.Options{Emitter: func(e jobs.Event) { received = append(received, e) }})
	page := q.Snapshot()
	q.ClearConsole()
	q.ClearConsole()
	// The transport dropped the first event. A request may race with
	// still-in-flight events, so the response must carry its own watermark.
	e := received[1]
	if e.Sequence != page.Sequence+1 {
		page = q.Snapshot()
	}
	if page.Sequence != e.Sequence {
		t.Fatalf("replacement snapshot sequence = %d, want %d", page.Sequence, e.Sequence)
	}
	q.ClearConsole()
	if received[2].Sequence != page.Sequence+1 {
		t.Fatalf("stream did not resume from snapshot %d: %+v", page.Sequence, received[2])
	}
}

func TestCancelAllCancelsAWorkerAndKeepsItsResult(t *testing.T) {
	for _, keepResult := range []bool{false, true} {
		started := make(chan struct{})
		idle := make(chan []jobs.JobView, 1)
		q := jobs.New(jobs.Options{OnIdle: func(batch []jobs.JobView) { idle <- batch }})
		q.Enqueue(jobs.Job{Title: "worker", Run: func(ctx context.Context, _ *jobs.Progress) error {
			close(started)
			<-ctx.Done()
			if keepResult {
				return nil
			}
			return ctx.Err()
		}})
		<-started
		q.CancelAll()
		job := (<-idle)[0]
		if keepResult && job.State != jobs.Done ||
			!keepResult && (job.State != jobs.Canceled || !strings.Contains(job.Error, "context canceled")) {
			t.Fatalf("keep result = %v, job = %+v", keepResult, job)
		}
	}
}

func TestCallbacksCanReadAndEnqueue(t *testing.T) {
	finished := make(chan []jobs.JobView, 1)
	var q *jobs.Queue
	q = jobs.New(jobs.Options{
		Emitter: func(event jobs.Event) {
			if q.Snapshot().Sequence < event.Sequence {
				t.Error("emitter saw a snapshot older than its event")
			}
		},
		OnIdle: func(batch []jobs.JobView) { finished <- batch },
	})
	q.Enqueue(jobs.Job{Title: "first", Done: func(error) {
		q.Enqueue(jobs.Job{Title: "from callback"})
	}})
	batch := <-finished
	if len(batch) != 2 || batch[0].Title != "first" || batch[1].Title != "from callback" {
		t.Fatalf("idle batch = %+v", batch)
	}
	batch[0].Title = "changed idle copy"
	if history := q.Snapshot().State.History; history[0].Title != "first" || history[1].Title != "from callback" {
		t.Fatalf("history = %+v", history)
	}
}
