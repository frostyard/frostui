package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"time"

	"github.com/frostyard/frostui/suite/desktop"
	"github.com/frostyard/frostui/suite/jobs"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const windowTitle = "Suite Controls Gallery"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	policy := flag.String("policy", "frostmail", "frostmail or lodge")
	scheme := flag.String("scheme", "light", "light or dark")
	base := flag.Bool("base", false, "include the optional base.css layer")
	dist := flag.String("dist", "web/dist", "built gallery web assets")
	eventPath := flag.String("events", "", "capture runner event pipe")
	probe := flag.String("probe", "", "test probe: csp, not-ready, wizard-close or windows-window")
	flag.Parse()
	if *scheme != "light" && *scheme != "dark" {
		return errors.New("scheme must be light or dark")
	}
	if *probe != "" && *probe != "csp" && *probe != "not-ready" && *probe != "wizard-close" && *probe != "windows-window" {
		return errors.New("unknown gallery probe")
	}
	if *probe == "windows-window" && runtime.GOOS != "windows" {
		return errors.New("the windows-window probe needs Windows")
	}
	if _, err := os.Stat(*dist + "/index.html"); err != nil {
		return fmt.Errorf("build the gallery web assets first: %w", err)
	}

	eventWriter := io.Discard
	if *eventPath != "" {
		file, err := os.OpenFile(*eventPath, os.O_WRONLY, 0)
		if err != nil {
			return err
		}
		defer func() { _ = file.Close() }()
		eventWriter = file
	}

	query := url.Values{"scheme": {*scheme}, "probe": {*probe}}
	if *base {
		query.Set("base", "1")
	}
	if *eventPath != "" {
		query.Set("capture", "1")
	}
	demo := &galleryJobs{}
	distFS := os.DirFS(*dist)
	assets := demo.routes(http.FileServer(http.FS(distFS)))
	if *probe == "wizard-close" {
		return runWizardClose(galleryAssets(assets, frostmailPolicy, eventWriter), query)
	}
	if *probe == "windows-window" {
		return runWindowsWindow(galleryAssets(assets, frostmailPolicy, eventWriter), "/?"+query.Encode())
	}
	options := application.Options{Name: windowTitle, Assets: application.AssetOptions{DisableLogging: true}}
	start := "/?" + query.Encode()
	var serveLodge func()
	switch *policy {
	case "frostmail":
		options.Assets.Handler = galleryAssets(assets, frostmailPolicy, eventWriter)
	case "lodge":
		listener, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			return err
		}
		origin := "http://" + listener.Addr().String()
		mux := http.NewServeMux()
		mux.Handle("GET /wails/runtime.js", application.BundledAssetFileServer(distFS))
		mux.Handle("/", lodgeFrame(assets, origin, query.Encode(), eventWriter))
		server := &http.Server{
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
		}
		defer func() { _ = server.Close() }()
		defer func() { _ = listener.Close() }()
		serveLodge = func() { go func() { _ = server.Serve(listener) }() }
		start = origin + "/"
	default:
		return errors.New("policy must be frostmail or lodge")
	}

	app := application.New(options)
	demo.queue = jobs.New(jobs.Options{Emitter: jobs.WailsEmitter(app.Event.Emit)})
	defer demo.queue.CancelAll()
	if serveLodge != nil {
		serveLodge()
	}
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: windowTitle, URL: start, Width: 800, Height: 380,
		Frameless: true, DisableResize: true, Zoom: 1,
		DevToolsEnabled: false,
	})
	return app.Run()
}

func runWindowsWindow(assets http.Handler, path string) error {
	d, err := desktop.New(desktop.Options{
		ID: "org.frostyard.frostui.windows", Name: windowTitle, CSD: true,
		Assets: application.AssetOptions{Handler: assets, DisableLogging: true},
		Roles: []desktop.Role{{
			Name: "main", Title: windowTitle, Path: path,
			Width: 800, Height: 380, MinWidth: 316, MinHeight: 240,
		}},
		Tray: desktop.TrayCallbacks{Count: func() int { return 42 }},
	})
	if err != nil {
		return err
	}
	if _, err := d.Open("main", "", nil); err != nil {
		return err
	}
	return d.App().Run()
}

func runWizardClose(assets http.Handler, query url.Values) error {
	options := desktop.Options{
		ID: "org.frostyard.frostui.wizard", Name: windowTitle, CSD: true,
		Assets: application.AssetOptions{Handler: assets, DisableLogging: true},
	}
	if runtime.GOOS == "linux" {
		query.Set("scriptless-frame", "1")
		options.AppRoutes = []desktop.AppRoute{{
			Path: "/scriptless-frame", CSP: "default-src 'none'", Untrusted: true,
			Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_, _ = io.WriteString(w, "<!doctype html><body>Scriptless gallery frame</body>")
			}),
		}}
	}
	options.Roles = []desktop.Role{{Name: "wizard", Title: "Gallery Wizard", Path: "/?" + query.Encode(), Width: 800, Height: 380, MayRefuseClose: true}}
	d, err := desktop.New(options)
	if err != nil {
		return err
	}
	d.App().Logger = slog.New(slog.NewTextHandler(os.Stdout, nil))
	if _, err := d.Open("wizard", "", nil); err != nil {
		return err
	}
	return d.App().Run()
}
