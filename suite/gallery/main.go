package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"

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
	probe := flag.String("probe", "", "test probe: csp or not-ready")
	flag.Parse()
	if *scheme != "light" && *scheme != "dark" {
		return errors.New("scheme must be light or dark")
	}
	if *probe != "" && *probe != "csp" && *probe != "not-ready" {
		return errors.New("unknown gallery probe")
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
	assets := http.FileServer(http.Dir(*dist))
	options := application.Options{Name: windowTitle, Assets: application.AssetOptions{DisableLogging: true}}
	start := "/?" + query.Encode()
	switch *policy {
	case "frostmail":
		options.Assets.Handler = galleryAssets(assets, frostmailPolicy, eventWriter)
	case "lodge":
		listener, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			return err
		}
		origin := "http://" + listener.Addr().String()
		server := &http.Server{
			Handler:           lodgeFrame(assets, origin, query.Encode(), eventWriter),
			ReadHeaderTimeout: 5 * time.Second,
		}
		defer func() { _ = server.Close() }()
		go func() { _ = server.Serve(listener) }()
		start = origin + "/"
	default:
		return errors.New("policy must be frostmail or lodge")
	}

	app := application.New(options)
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: windowTitle, URL: start, Width: 800, Height: 380,
		Frameless: true, DisableResize: true, Zoom: 1,
		DevToolsEnabled: false,
	})
	return app.Run()
}
