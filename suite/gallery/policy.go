package main

import (
	"fmt"
	"html"
	"io"
	"net/http"
	"strings"
)

const (
	appPath         = "/app/gallery/"
	frostmailPolicy = "default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; " +
		"font-src 'self' data:; connect-src 'self'; frame-src 'self'; script-src 'self'; " +
		"object-src 'none'; base-uri 'none'; form-action 'none'"
)

// lodgePolicy is AppPolicy with content and remoteImages disabled.
func lodgePolicy(origin string) string {
	base := origin + appPath
	assets := base + "assets/"
	socket := "ws" + strings.TrimPrefix(origin, "http") + appPath + "api"
	return "default-src 'none'; script-src " + assets + " 'wasm-unsafe-eval'; style-src " + assets + " 'unsafe-inline'; " +
		"img-src 'self' data:; media-src 'self'; font-src " + base + " data:; connect-src " + base + " " + socket + "; " +
		"frame-src " + base + "; manifest-src 'none'; worker-src 'none'; object-src 'none'; base-uri 'none'; " +
		"form-action 'none'; frame-ancestors 'self'"
}

func galleryAssets(assets http.Handler, policy string, events io.Writer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", policy)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.URL.Path != "/gallery-event" {
			assets.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		event, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 512))
		if err != nil || len(event) == 0 || strings.ContainsAny(string(event), "\r\n") {
			http.Error(w, "invalid gallery event", http.StatusBadRequest)
			return
		}
		if _, err := fmt.Fprintln(events, string(event)); err != nil {
			http.Error(w, "could not record gallery event", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

// The outer page reproduces a same-origin app iframe. AppPolicy is applied
// to the iframe response, with bundle files served below the app prefix.
func lodgeFrame(assets http.Handler, origin, query string, events io.Writer) http.Handler {
	mux := http.NewServeMux()
	mux.Handle(appPath, http.StripPrefix(strings.TrimSuffix(appPath, "/"), galleryAssets(assets, lodgePolicy(origin), events)))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprintf(w, `<!doctype html><html lang="en"><meta charset="utf-8"><title>Suite Gallery</title>
<style>html,body{width:100%%;height:100%%;margin:0;overflow:hidden}iframe{display:block;width:100%%;height:100%%;border:0}</style>
<script src="%sassets/lodge-events.js"></script>
<iframe title="Suite Gallery" src="%s?%s"></iframe></html>`, appPath, appPath, html.EscapeString(query))
	})
	return mux
}
