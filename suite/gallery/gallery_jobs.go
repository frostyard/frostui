package main

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"

	"github.com/frostyard/frostui/suite/jobs"
)

// The worker waits for the gallery's actions so the running states can be
// inspected without racing a timer. Only the queue publishes job state.
type galleryJobs struct {
	queue           *jobs.Queue
	mu              sync.Mutex
	advance, finish chan struct{}
}

func (g *galleryJobs) routes(assets http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", assets)
	mux.HandleFunc("GET /gallery-jobs/snapshot", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(g.queue.Snapshot())
	})
	mux.HandleFunc("POST /gallery-jobs/{action}", func(w http.ResponseWriter, r *http.Request) {
		// A cross-origin form cannot drive the loopback demo.
		if r.Header.Get("X-Gallery-Action") != "jobs" {
			http.Error(w, "missing gallery action header", http.StatusForbidden)
			return
		}
		if !g.action(r.PathValue("action")) {
			http.Error(w, "job action unavailable", http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

func (g *galleryJobs) action(action string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	switch action {
	case "start":
		if g.finish != nil {
			return false
		}
		advance, finish := make(chan struct{}), make(chan struct{})
		g.advance, g.finish = advance, finish
		g.queue.Enqueue(jobs.Job{
			Title: "Index project files", Source: "Project index",
			Run: func(ctx context.Context, progress *jobs.Progress) error {
				progress.Log(jobs.LevelOutput, "Scanned 12 project files")
				progress.Set(0.25, "Scanning files")
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-advance:
				}
				progress.Log(jobs.LevelOutput, "Indexed 12 project files")
				progress.Set(0.75, "Writing index")
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-finish:
					return nil
				}
			},
		})
	case "advance":
		if g.advance == nil {
			return false
		}
		close(g.advance)
		g.advance = nil
	case "finish":
		if g.advance != nil || g.finish == nil {
			return false
		}
		close(g.finish)
		g.finish = nil
	case "clear":
		g.queue.ClearConsole()
	default:
		return false
	}
	return true
}
