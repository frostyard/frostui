package desktop

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"time"
)

const (
	maxKeptSize = 16384
	keepAfter   = 400 * time.Millisecond
)

// Width and height are the size before maximizing.
type windowState struct {
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximised bool `json:"maximised,omitzero"`
}

func (role Role) acceptsSize(width, height int) bool {
	return width >= max(1, role.MinWidth) && height >= max(1, role.MinHeight) &&
		width <= maxKeptSize && height <= maxKeptSize
}

func readWindowState(path string) windowState {
	var state windowState
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &state) != nil {
		return windowState{}
	}
	return state
}

func writeWindowState(path string, state windowState) error {
	b, err := json.Marshal(state)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".window-*.json")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(append(b, '\n')); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

type windowKeeper struct {
	path     string
	role     Role
	schedule func(time.Duration, func()) func()
	write    func(string, windowState) error
	warn     func(error)
	sizeOnly bool

	mu       windowMutex
	state    windowState
	stop     func()
	revision uint64
}

func newWindowKeeper(path string, role Role) *windowKeeper {
	return &windowKeeper{
		path: path, role: role, state: readWindowState(path), write: writeWindowState,
		schedule: func(delay time.Duration, f func()) func() {
			timer := time.AfterFunc(delay, f)
			return func() { timer.Stop() }
		},
	}
}

func (k *windowKeeper) kept() windowState {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.state
}

func (k *windowKeeper) observe(width, height int, maximised bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	next := k.state
	next.Maximised = maximised && !k.sizeOnly
	if !maximised && k.role.acceptsSize(width, height) {
		next.Width, next.Height = width, height
	}
	if next == k.state {
		return
	}
	k.state = next
	k.cancelWrite()
	revision := k.revision
	k.stop = k.schedule(keepAfter, func() {
		k.mu.Lock()
		var err error
		if k.revision == revision {
			err = k.flushLocked()
		}
		k.mu.Unlock()
		k.report(err)
	})
}

func (k *windowKeeper) flush() {
	k.mu.Lock()
	err := k.flushLocked()
	k.mu.Unlock()
	k.report(err)
}

func (k *windowKeeper) cancelWrite() {
	k.revision++
	if k.stop != nil {
		k.stop()
		k.stop = nil
	}
}

func (k *windowKeeper) flushLocked() error {
	k.cancelWrite()
	if k.state == (windowState{}) || k.state == readWindowState(k.path) {
		return nil
	}
	return k.write(k.path, k.state)
}

func (k *windowKeeper) report(err error) {
	if err != nil && k.warn != nil {
		k.warn(err)
	}
}
