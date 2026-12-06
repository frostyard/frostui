// Package jobs runs a serial queue and publishes its state and console to a page.
package jobs

// EventName is the Wails event carrying an Event as its data.
const EventName = "suite:jobs"

// Emitter receives events in sequence order. It may read or call back into
// the queue. It should return promptly and treat its event as its own copy.
type Emitter func(Event)

// WailsEmitter adapts the app's app.Event.Emit method to the job stream.
func WailsEmitter(emit func(name string, data ...any) bool) Emitter {
	return func(event Event) { emit(EventName, event) }
}

// Level is the kind of console output, matching the page's ConsoleLevel.
type Level string

const (
	LevelDebug   Level = "debug"
	LevelOutput  Level = "output"
	LevelInfo    Level = "info"
	LevelCommand Level = "command"
	LevelDryRun  Level = "dry-run"
	LevelWarn    Level = "warn"
	LevelError   Level = "error"
)

// Line is one console line. IDs increase even after ClearConsole.
type Line struct {
	ID     uint64 `json:"id"`
	Level  Level  `json:"level"`
	Source string `json:"source,omitempty"`
	Text   string `json:"text"`
}

// Status is the lifecycle state of a job.
type Status string

const (
	Queued   Status = "queued"
	Running  Status = "running"
	Done     Status = "done"
	Failed   Status = "failed"
	Canceled Status = "canceled"
)

// JobView is a copy of a job's public state. Fraction is -1 when unknown.
type JobView struct {
	ID          uint64  `json:"id"`
	Title       string  `json:"title"`
	Source      string  `json:"source,omitempty"`
	Key         string  `json:"key,omitempty"`
	Unstoppable bool    `json:"unstoppable"`
	State       Status  `json:"state"`
	Fraction    float64 `json:"fraction"`
	Status      string  `json:"status,omitempty"`
	Error       string  `json:"error,omitempty"`
}

// State describes the current batch and recent completed jobs. Current is
// the ID of the running job (in Batch), or zero when no Run is active.
type State struct {
	Current   uint64    `json:"current"`
	Batch     []JobView `json:"batch"`
	BatchDone int       `json:"batchDone"`
	Stopping  bool      `json:"stopping"`
	History   []JobView `json:"history"`
}

// Snapshot is the state and bounded console at one stream sequence.
type Snapshot struct {
	Sequence  uint64 `json:"sequence"`
	State     State  `json:"state"`
	Lines     []Line `json:"lines"`
	LineLimit int    `json:"lineLimit"`
}

// Event is one sequenced update: replacement state, appended lines, or
// a console clear.
type Event struct {
	Sequence uint64 `json:"sequence"`
	State    *State `json:"state,omitempty"`
	Lines    []Line `json:"lines,omitempty"`
	Clear    bool   `json:"clear,omitempty"`
}
