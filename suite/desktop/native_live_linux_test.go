//go:build integration && linux && cgo && !gtk3 && !server

package desktop

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func TestMain(m *testing.M) {
	mode := os.Getenv("SUITE_NATIVE_FIXTURE")
	if mode == "" {
		os.Exit(m.Run())
	}
	if err := runNativeFixture(mode == "maximize"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runNativeFixture(csd bool) error {
	if csd {
		observeTitlebarDecision = func(x, y float64, draggable bool, action string) {
			fmt.Printf("DECISION %.0f %.0f %t %s\n", x, y, draggable, action)
		}
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Native window fixture</title>
			<style>body {margin:0} header {height:46px; --wails-draggable:drag}
			main {height:180px; --wails-draggable:no-drag}</style>
			<header>Native window fixture</header><main>Content</main>`)
	})
	d, err := New(Options{
		ID: "org.example.suitenativeprobe", CSD: csd,
		Assets: application.AssetOptions{Handler: handler},
		Roles:  []Role{{Name: "probe", Title: "Suite Native Probe", Width: 440, Height: 280}},
	})
	if err != nil {
		return err
	}
	window, err := d.Open("probe", "", nil)
	if err != nil {
		return err
	}
	var ready sync.Once
	window.OnWindowEvent(events.Linux.WindowLoadFinished, func(*application.WindowEvent) {
		ready.Do(func() { fmt.Println("READY") })
	})
	go func() {
		defer d.app.Quit()
		commands := bufio.NewScanner(os.Stdin)
		for commands.Scan() {
			if commands.Text() == "frame" {
				decorated, titlebar, err := nativeFrame(window)
				if err != nil {
					fmt.Printf("FRAME error: %v\n", err)
				} else {
					fmt.Printf("FRAME decorated=%t titlebar=%t\n", decorated, titlebar)
				}
				continue
			}
			if commands.Text() != "menu" || csd {
				continue
			}
			ctx, cancel := context.WithTimeout(d.lifetime, 8*time.Second)
			answer, err := popupMenu(ctx, window, []menuEntry{{id: "picked", label: "Pick this"}}, 30, 65,
				func() { fmt.Println("MENU READY") })
			cancel()
			fmt.Printf("CHOICE %q %v\n", answer, err)
		}
	}()
	return d.App().Run()
}
