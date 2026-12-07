package desktop

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// These are the pinned Wails HTTP transport's browser object and request
// limit. Its default browser handler dispatches directly to the OS.
const (
	browserObject    = 9
	runtimeBodyLimit = 64 << 20
	pressTimeout     = 500 * time.Millisecond
)

type runtimeCall struct {
	Object *int            `json:"object"`
	Method *int            `json:"method"`
	Args   json.RawMessage `json:"args"`
}

type runtimeUpload struct {
	parts   [][]byte
	bytes   int
	count   int
	expires time.Time
}

type runtimeUploads struct {
	mu      sync.Mutex
	pending map[struct{ window, id string }]*runtimeUpload
	bytes   int
}

// Wails can assemble a browser call from multiple requests. Inspect the
// assembled body once and forward it without chunk headers so every call
// takes the same path, including WebKit's empty-body query form.
func (d *Desktop) browserRuntime(next http.Handler) http.Handler {
	uploads := runtimeUploads{pending: make(map[struct{ window, id string }]*runtimeUpload)}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/wails/runtime" {
			next.ServeHTTP(w, r)
			return
		}

		limit := int64(runtimeBodyLimit)
		id := r.Header.Get("x-wails-chunk-id")
		if id != "" {
			limit = 1 << 20
		}
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
		_ = r.Body.Close()
		if err != nil {
			if _, tooLarge := err.(*http.MaxBytesError); tooLarge {
				http.Error(w, "Wails runtime request body exceeds the limit", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "unable to read Wails runtime request", http.StatusBadRequest)
			return
		}
		if id != "" {
			var status int
			raw, status = uploads.accept(r, id, raw)
			if status != 0 {
				w.WriteHeader(status)
				return
			}
			r.Header.Del("x-wails-chunk-id")
		}
		call := parseRuntimeCall(r, raw)
		if call.Object == nil || *call.Object != browserObject {
			r.Body = io.NopCloser(bytes.NewReader(raw))
			r.ContentLength = int64(len(raw))
			next.ServeHTTP(w, r)
			return
		}

		var args struct {
			URL string `json:"url"`
		}
		if call.Method == nil || *call.Method != application.BrowserOpenURL ||
			json.Unmarshal(call.Args, &args) != nil || args.URL == "" {
			http.Error(w, "invalid browser runtime request", http.StatusBadRequest)
			return
		}
		windowID, err := strconv.ParseUint(r.Header.Get("x-wails-window-id"), 10, 32)
		if err != nil {
			http.Error(w, "browser runtime request requires a web view", http.StatusBadRequest)
			return
		}
		if err := d.policy.opener.open(args.URL, d.consumePress(uint(windowID), time.Now())); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{}"))
	})
}

func (d *Desktop) consumePress(windowID uint, now time.Time) bool {
	at, pressed := d.presses.LoadAndDelete(windowID)
	if !pressed {
		return false
	}
	age := now.Sub(at.(time.Time))
	return age >= 0 && age <= pressTimeout
}

func parseRuntimeCall(r *http.Request, raw []byte) (call runtimeCall) {
	if len(raw) != 0 {
		if json.Unmarshal(raw, &call) != nil {
			return runtimeCall{}
		}
		return call
	}
	q := r.URL.Query()
	if object, err := strconv.Atoi(q.Get("object")); err == nil {
		call.Object = &object
	}
	if method, err := strconv.Atoi(q.Get("method")); err == nil {
		call.Method = &method
	}
	call.Args = json.RawMessage(q.Get("args"))
	return call
}

func (u *runtimeUploads) accept(r *http.Request, id string, raw []byte) ([]byte, int) {
	index, indexErr := strconv.Atoi(r.Header.Get("x-wails-chunk-index"))
	total, totalErr := strconv.Atoi(r.Header.Get("x-wails-chunk-total"))
	if indexErr != nil || totalErr != nil || total < 1 || total > 1024 || index < 0 || index >= total || len(id) > 256 {
		return nil, http.StatusBadRequest
	}
	now := time.Now()
	key := struct{ window, id string }{r.Header.Get("x-wails-window-id"), id}
	u.mu.Lock()
	defer u.mu.Unlock()
	for k, pending := range u.pending {
		if now.After(pending.expires) {
			u.bytes -= pending.bytes
			delete(u.pending, k)
		}
	}
	upload := u.pending[key]
	if upload == nil {
		if len(u.pending) >= 64 {
			return nil, http.StatusTooManyRequests
		}
		upload = &runtimeUpload{parts: make([][]byte, total), expires: now.Add(30 * time.Second)}
		u.pending[key] = upload
	}
	if len(upload.parts) != total || upload.parts[index] != nil {
		return nil, http.StatusBadRequest
	}
	if len(raw)+u.bytes > runtimeBodyLimit {
		return nil, http.StatusRequestEntityTooLarge
	}
	upload.parts[index] = append([]byte{}, raw...)
	upload.count++
	upload.bytes += len(raw)
	u.bytes += len(raw)
	if upload.count != total {
		return nil, http.StatusOK
	}
	delete(u.pending, key)
	u.bytes -= upload.bytes
	return bytes.Join(upload.parts, nil), 0
}
