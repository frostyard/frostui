package frostuitest

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestLoopRunsPostsOnTheTestGoroutine(t *testing.T) {
	var l Loop
	done := 0
	for range 3 {
		go l.Post(func() { done++ })
	}
	l.RunUntil(t, func() bool { return done == 3 })
	if l.Ran() != 3 || l.Pending() != 0 {
		t.Errorf("ran %d, pending %d", l.Ran(), l.Pending())
	}
}

func TestFlushRunsWhatPostsPost(t *testing.T) {
	l := NewLoop()
	var order []int
	l.Post(func() {
		order = append(order, 1)
		l.Post(func() { order = append(order, 2) })
	})
	if n := l.Flush(); n != 2 || len(order) != 2 || order[1] != 2 {
		t.Errorf("Flush ran %d: %v", n, order)
	}
	if n := l.Flush(); n != 0 {
		t.Errorf("an empty Flush ran %d", n)
	}
}

// TestRunUntilSeesAWorkerThatDoesNotPost holds the worker for a moment of
// the bubble's clock without posting: the first cond check fails, so
// RunUntil must poll until the worker sets the flag.
func TestRunUntilSeesAWorkerThatDoesNotPost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var l Loop
		var flag atomic.Bool
		checks := 0
		start := time.Now()
		go func() {
			time.Sleep(5 * time.Millisecond)
			flag.Store(true)
		}()
		l.RunUntil(t, func() bool {
			checks++
			return flag.Load()
		})
		if !flag.Load() || checks < 2 {
			t.Fatalf("cond checks = %d: RunUntil returned without polling past a failed check", checks)
		}
		if d := time.Since(start); d < 5*time.Millisecond {
			t.Errorf("RunUntil returned after %v, before the worker's 5ms", d)
		}
	})
}

// TestSettleWaitsForTheFullQuietInterval posts every 20ms, inside a 50ms
// quiet window: Settle must let each post restart the window, and return
// only after the whole window passes with nothing posted.
func TestSettleWaitsForTheFullQuietInterval(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const quiet = 50 * time.Millisecond
		const gap = 20 * time.Millisecond
		const posts = 4
		var l Loop
		var got atomic.Int32
		start := time.Now()
		done := make(chan struct{})
		go func() {
			defer close(done)
			for range posts {
				time.Sleep(gap)
				l.Post(func() { got.Add(1) })
			}
		}()
		l.Settle(quiet)
		elapsed := time.Since(start)
		<-done // let the worker finish, so a failing run leaves no blocked goroutine
		if n := got.Load(); n != posts {
			t.Errorf("settled after %d posts, want %d", n, posts)
		}
		want := posts*gap + quiet
		if elapsed < want {
			t.Errorf("Settle returned after %v, want %v: a post must restart the quiet window, and the full window must pass after the last one", elapsed, want)
		}
	})
}
