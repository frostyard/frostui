package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"testing/synctest"

	"github.com/frostyard/frostui/suite/jobs"
)

func TestGalleryJobsRejectsMissingActionHeader(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		queue := jobs.New(jobs.Options{})
		defer func() {
			queue.CancelAll()
			synctest.Wait()
		}()
		handler := (&galleryJobs{queue: queue}).routes(http.NotFoundHandler())
		before := queue.Snapshot()

		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/gallery-jobs/start", nil))

		if response.Code != http.StatusForbidden {
			t.Errorf("start without X-Gallery-Action returned %d, want 403", response.Code)
		}
		if after := queue.Snapshot(); !reflect.DeepEqual(after, before) {
			t.Errorf("start without X-Gallery-Action changed queue from %+v to %+v", before, after)
		}
	})
}

func TestGalleryJobsActionOrderAndSnapshot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		queue := jobs.New(jobs.Options{})
		defer func() {
			queue.CancelAll()
			synctest.Wait()
		}()
		handler := (&galleryJobs{queue: queue}).routes(http.NotFoundHandler())

		post := func(action string, want int) {
			t.Helper()
			request := httptest.NewRequest(http.MethodPost, "/gallery-jobs/"+action, nil)
			request.Header.Set("X-Gallery-Action", "jobs")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != want {
				t.Fatalf("%s returned %d, want %d", action, response.Code, want)
			}
		}
		snapshot := func() jobs.Snapshot {
			t.Helper()
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/gallery-jobs/snapshot", nil))
			if response.Code != http.StatusOK {
				t.Fatalf("snapshot returned %d, want 200", response.Code)
			}
			if cache := response.Header().Get("Cache-Control"); cache != "no-store" {
				t.Errorf("snapshot Cache-Control = %q, want no-store", cache)
			}
			if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
				t.Errorf("snapshot Content-Type = %q, want application/json", contentType)
			}
			var got jobs.Snapshot
			if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode snapshot: %v", err)
			}
			return got
		}
		checkRunning := func(wantStatus string, wantFraction float64, wantLine string) {
			t.Helper()
			// The worker has reached its next action gate when the bubble is idle.
			synctest.Wait()
			got := snapshot()
			batch := got.State.Batch
			if len(batch) != 1 || got.State.Current != batch[0].ID || batch[0].State != jobs.Running ||
				batch[0].Status != wantStatus || batch[0].Fraction != wantFraction {
				t.Fatalf("snapshot running state = %+v, want %q at %.2f", got.State, wantStatus, wantFraction)
			}
			if lines := got.Lines; len(lines) == 0 || lines[len(lines)-1].Text != wantLine {
				t.Fatalf("snapshot lines = %+v, want last line %q", lines, wantLine)
			}
		}

		post("advance", http.StatusConflict)
		post("finish", http.StatusConflict)
		post("unknown", http.StatusConflict)
		post("start", http.StatusNoContent)
		checkRunning("Scanning files", 0.25, "Scanned 12 project files")
		post("start", http.StatusConflict)
		post("finish", http.StatusConflict)
		post("advance", http.StatusNoContent)
		checkRunning("Writing index", 0.75, "Indexed 12 project files")
		post("advance", http.StatusConflict)
		post("finish", http.StatusNoContent)
		synctest.Wait()
		got := snapshot().State
		if got.Current != 0 || len(got.Batch) != 0 || len(got.History) != 1 || got.History[0].State != jobs.Done {
			t.Fatalf("finished snapshot state = %+v, want one completed job and an idle queue", got)
		}
	})
}
