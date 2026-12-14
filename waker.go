package frostui

import (
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

// Waker coalesces wake-ups from many goroutines into at most one post per
// interval: a stream such as a process's output must not post once per
// line. Each post moves Rev on, on the UI thread, so a view that follows
// Rev (ui.DynamicOn, a memo or a binding reading it) redraws at most once
// per interval. MyGo 1.0 redraws only what reads a signal that changed,
// so a post alone redraws nothing.
type Waker struct {
	post  func(func())
	every time.Duration
	after func(time.Duration, func())

	mu      sync.Mutex
	pending bool

	rev *ui.Signal[uint64] // read and set on the UI thread only
}

// Rev is a counter that grows at every post of the Waker, on the UI
// thread: a key for ui.DynamicOn, or a signal to follow. It is for the UI
// thread only.
func (w *Waker) Rev() uint64 { return w.signal().Get() }

func (w *Waker) signal() *ui.Signal[uint64] {
	if w.rev == nil {
		w.rev = ui.NewSignal[uint64](0)
	}
	return w.rev
}

// NewWaker returns a Waker that posts an empty function through post at
// most once every interval.
func NewWaker(post func(func()), every time.Duration) *Waker {
	return &Waker{post: post, every: every, after: func(d time.Duration, fn func()) { time.AfterFunc(d, fn) }}
}

// Wake asks for a move of Rev, one interval from now unless one is already
// due. It is safe from any goroutine.
func (w *Waker) Wake() {
	w.mu.Lock()
	if w.pending {
		w.mu.Unlock()
		return
	}
	w.pending = true
	w.mu.Unlock()
	w.after(w.every, func() {
		w.mu.Lock()
		w.pending = false
		w.mu.Unlock()
		w.post(func() {
			sig := w.signal()
			sig.Set(sig.Peek() + 1)
		})
	})
}
