package jobs

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
)

const historyLimit = 200

// Job is one unit of work. Run receives a context for cancellation and a
// Progress for worker reports. Done receives the actual result or
// context.Canceled if dropped. An Unstoppable job keeps running on CancelAll.
type Job struct {
	Title       string
	Source      string
	Key         string
	Unstoppable bool
	Run         func(context.Context, *Progress) error
	Done        func(error)
}

// Options configures a queue. A nonpositive LineLimit keeps 1000 lines.
// OnIdle receives a copy of the completed batch in enqueue order.
type Options struct {
	Emitter   Emitter
	LineLimit int
	OnIdle    func([]JobView)
}

type entry struct {
	view JobView
	run  func(context.Context, *Progress) error
	done func(error)
}

// Queue runs jobs in enqueue order, one at a time. Its methods and Progress
// reports are safe to call from any goroutine. Emitter, Done, and OnIdle
// run outside its lock and may call back into it. They should return promptly.
type Queue struct {
	mu        sync.Mutex
	options   Options
	queue     []*entry
	current   *entry
	cancel    context.CancelFunc
	batch     []*entry
	batchDone int
	stopping  bool
	finishing bool // the running job returned and its Done callback is pending
	history   []JobView
	nextID    uint64
	sequence  uint64

	lines     []Line
	lineStart int
	nextLine  uint64

	dispatching   bool
	notifications []func()
}

// New returns an idle serial queue.
func New(options Options) *Queue {
	if options.LineLimit <= 0 {
		options.LineLimit = 1000
	}
	return &Queue{options: options}
}

// Enqueue appends work to the current batch or starts a new batch when idle.
func (q *Queue) Enqueue(jobs ...Job) {
	if len(jobs) == 0 {
		return
	}
	q.mu.Lock()
	for _, job := range jobs {
		q.nextID++
		j := &entry{
			view: JobView{
				ID: q.nextID, Title: job.Title, Source: job.Source, Key: job.Key,
				Unstoppable: job.Unstoppable, State: Queued, Fraction: -1,
			},
			run: job.Run, done: job.Done,
		}
		q.queue = append(q.queue, j)
		q.batch = append(q.batch, j)
	}
	q.advanceLocked()
	q.unlockAndDispatch()
}

// CancelAll drops pending work and cancels a stoppable running job. The
// running job owns its result, and holds the queue until Run returns.
func (q *Queue) CancelAll() {
	q.mu.Lock()
	if q.current == nil && len(q.queue) == 0 {
		q.mu.Unlock()
		return
	}
	if q.current != nil {
		if q.current.view.Unstoppable {
			q.stopping = true
		} else {
			q.cancel()
		}
	}
	for _, j := range q.queue {
		q.finishLocked(j, Canceled, context.Canceled, context.Canceled.Error())
	}
	q.queue = nil
	q.stateEventLocked()
	q.unlockAndDispatch()
}

// Snapshot returns an independent copy of the stream at its latest sequence.
func (q *Queue) Snapshot() Snapshot {
	q.mu.Lock()
	defer q.mu.Unlock()
	lines := make([]Line, 0, len(q.lines))
	lines = append(lines, q.lines[q.lineStart:]...)
	lines = append(lines, q.lines[:q.lineStart]...)
	return Snapshot{Sequence: q.sequence, State: q.stateLocked(), Lines: lines, LineLimit: q.options.LineLimit}
}

// ClearConsole removes all retained lines and publishes a clear event.
func (q *Queue) ClearConsole() {
	q.mu.Lock()
	q.lines, q.lineStart = nil, 0
	q.emitLocked(Event{Clear: true})
	q.unlockAndDispatch()
}

func (q *Queue) viewsLocked() []JobView {
	batch := make([]JobView, len(q.batch))
	for i, j := range q.batch {
		batch[i] = j.view
	}
	return batch
}

func (q *Queue) stateLocked() State {
	state := State{
		Batch: q.viewsLocked(), BatchDone: q.batchDone, Stopping: q.stopping,
		History: append(make([]JobView, 0, len(q.history)), q.history...),
	}
	if q.current != nil {
		state.Current = q.current.view.ID
	}
	return state
}

func (q *Queue) stateEventLocked() {
	if q.options.Emitter == nil {
		q.sequence++
		return
	}
	state := q.stateLocked()
	q.emitLocked(Event{State: &state})
}

func (q *Queue) emitLocked(event Event) {
	q.sequence++
	event.Sequence = q.sequence
	if emit := q.options.Emitter; emit != nil {
		q.notifications = append(q.notifications, func() { emit(event) })
	}
}

// One drainer preserves the order chosen under the lock while allowing
// callbacks to take a snapshot or enqueue more notifications.
func (q *Queue) unlockAndDispatch() {
	if q.dispatching || len(q.notifications) == 0 {
		q.mu.Unlock()
		return
	}
	q.dispatching = true
	for len(q.notifications) > 0 {
		pending := q.notifications
		q.notifications = nil
		q.mu.Unlock()
		for _, notify := range pending {
			notify()
		}
		q.mu.Lock()
	}
	q.dispatching = false
	q.mu.Unlock()
}

func (q *Queue) advanceLocked() {
	if q.current != nil || q.finishing {
		q.stateEventLocked()
		return
	}
	if len(q.queue) == 0 {
		if idle := q.options.OnIdle; idle != nil {
			batch := q.viewsLocked()
			q.notifications = append(q.notifications, func() { idle(batch) })
		}
		q.batch, q.batchDone = nil, 0
		q.stateEventLocked()
		return
	}
	j := q.queue[0]
	q.queue[0] = nil
	q.queue = q.queue[1:]
	q.current = j
	ctx, cancel := context.WithCancel(context.Background())
	q.cancel = cancel
	j.view.State = Running
	q.logLocked(LevelInfo, j.view.Source, "» "+j.view.Title)
	q.stateEventLocked()
	q.notifications = append(q.notifications, func() { go q.run(ctx, cancel, j) })
}

func (q *Queue) run(ctx context.Context, cancel context.CancelFunc, j *entry) {
	err := runJob(ctx, j.run, &Progress{queue: q, job: j}, j.view.Title)
	cancel()
	state, message := Done, ""
	if err != nil {
		state, message = Failed, err.Error()
		if errors.Is(err, context.Canceled) {
			state = Canceled
		}
	}
	q.mu.Lock()
	q.current, q.cancel, q.stopping = nil, nil, false
	q.finishLocked(j, state, err, message)
	if j.done == nil {
		q.advanceLocked()
	} else {
		// Done may enqueue more work for the same batch before we go idle.
		q.finishing = true
		q.stateEventLocked()
		q.notifications = append(q.notifications, q.afterDone)
	}
	q.unlockAndDispatch()
}

func (q *Queue) afterDone() {
	q.mu.Lock()
	q.finishing = false
	q.advanceLocked()
	q.unlockAndDispatch()
}

func runJob(ctx context.Context, run func(context.Context, *Progress) error, progress *Progress, title string) (err error) {
	defer func() {
		if value := recover(); value != nil {
			err = fmt.Errorf("%s: panic: %v", title, value)
		}
	}()
	if run != nil {
		return run(ctx, progress)
	}
	return nil
}

func (q *Queue) finishLocked(j *entry, state Status, err error, message string) {
	j.view.State, j.view.Error = state, message
	switch state {
	case Done:
		j.view.Fraction = 1
		q.logLocked(LevelInfo, j.view.Source, "✓ "+j.view.Title)
	case Canceled:
		q.logLocked(LevelWarn, j.view.Source, "Canceled: "+j.view.Title)
	case Failed:
		q.logLocked(LevelError, j.view.Source, j.view.Title+" failed: "+message)
	}
	q.batchDone++
	q.history = append(q.history, j.view)
	if len(q.history) > historyLimit {
		q.history = slices.Delete(q.history, 0, 1)
	}
	if j.done != nil {
		q.notifications = append(q.notifications, func() { j.done(err) })
	}
}

func (q *Queue) logLocked(level Level, source, text string) {
	var added []Line
	for part := range strings.SplitSeq(strings.TrimRight(text, "\n"), "\n") {
		q.nextLine++
		line := Line{ID: q.nextLine, Level: level, Source: source, Text: strings.TrimRight(part, "\r")}
		if len(q.lines) < q.options.LineLimit {
			q.lines = append(q.lines, line)
		} else {
			q.lines[q.lineStart] = line
			q.lineStart = (q.lineStart + 1) % q.options.LineLimit
		}
		added = append(added, line)
	}
	q.emitLocked(Event{Lines: added})
}

// Progress reports progress and logs while its job is running.
type Progress struct {
	queue *Queue
	job   *entry
}

// Set reports a fraction (0–1, or -1 for unknown) and a status line.
// Reports sent after the job ends are ignored.
func (p *Progress) Set(fraction float64, status string) {
	q := p.queue
	q.mu.Lock()
	if q.current != p.job {
		q.mu.Unlock()
		return
	}
	if math.IsNaN(fraction) || fraction < 0 {
		fraction = -1
	}
	p.job.view.Fraction, p.job.view.Status = min(fraction, 1), status
	q.stateEventLocked()
	q.unlockAndDispatch()
}

// Log adds output under the job's source. It splits multiline output and
// ignores reports sent after the job ends.
func (p *Progress) Log(level Level, format string, args ...any) {
	text := format
	if len(args) > 0 {
		text = fmt.Sprintf(format, args...)
	}
	q := p.queue
	q.mu.Lock()
	if q.current != p.job {
		q.mu.Unlock()
		return
	}
	q.logLocked(level, p.job.view.Source, text)
	q.unlockAndDispatch()
}
