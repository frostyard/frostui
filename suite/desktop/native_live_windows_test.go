//go:build integration && windows

package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const windowsLiveChild = "FROSTUI_WINDOWS_LIVE_CHILD"
const windowsLivePassed = "WebView2 reader verified"

func TestMain(m *testing.M) {
	if os.Getenv(windowsLiveChild) != "1" {
		os.Exit(m.Run())
	}
	// Wails locks the initial OS thread. Run the app here, outside the
	// goroutine testing would use for TestTheWebViewIsFound.
	if err := runWindowsLiveFixture(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(windowsLivePassed)
}

func TestTheWebViewIsFound(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	child := exec.CommandContext(ctx, exe)
	child.Env = append(os.Environ(), windowsLiveChild+"=1")
	child.WaitDelay = 5 * time.Second
	out, err := child.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("WebView2 fixture timed out waiting for navigation or shutdown: %v\n%s", ctx.Err(), out)
	}
	if err != nil {
		t.Fatalf("WebView2 fixture failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), windowsLivePassed) {
		t.Fatalf("WebView2 fixture exited without completing the reader check:\n%s", out)
	}
	t.Logf("%s", out)
}

func runWindowsLiveFixture() error {
	data, err := os.MkdirTemp("", "suite-webview2-")
	if err != nil {
		return err
	}
	app := application.New(application.Options{
		Name:    "Suite WebView2 Fixture",
		Windows: application.WindowsOptions{WebviewUserDataPath: data},
	})
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Suite WebView2 Fixture",
		HTML:   "<!doctype html><title>WebView2 Fixture</title><p>Ready</p>",
		Width:  440,
		Height: 280,
	})
	result := make(chan error, 1)
	var firstNavigation sync.Once
	win.OnWindowEvent(events.Windows.WebViewNavigationCompleted, func(*application.WindowEvent) {
		firstNavigation.Do(func() {
			application.InvokeSync(func() {
				view, err := webViewOf(win)
				if err != nil || view == nil {
					result <- fmt.Errorf("the window's WebView2: %v, %v", view, err)
					return
				}
				_, wrong := webViewAt(win, "impl", "chromium", "webview2")
				if wrong == nil || errors.Is(wrong, errNoWebView) || !strings.Contains(wrong.Error(), `"webview2"`) {
					result <- fmt.Errorf("a field Wails does not have gave %v, want an error that names webview2", wrong)
					return
				}
				fmt.Printf("Found the window's WebView2 and verified the layout error: %v\n", wrong)
				result <- nil
			})
			app.Quit()
		})
	})
	if err := app.Run(); err != nil {
		return err
	}
	select {
	case err := <-result:
		return err
	default:
		return errors.New("the window closed before the WebView2 reader was checked")
	}
}
