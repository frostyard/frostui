//go:build integration && windows

package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

const windowsLiveChild = "FROSTUI_WINDOWS_LIVE_CHILD"
const windowsLivePassed = "WebView2 reader verified"

func TestMain(m *testing.M) {
	// Wails locks the initial OS thread. Run each fixture there, outside
	// the goroutine used for a regular Go test.
	switch os.Getenv(windowsLiveChild) {
	case "1":
		if err := runWindowsLiveFixture(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(windowsLivePassed)
	case windowsPressChild:
		if err := runWindowsPressFixture(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(windowsPressPassed)
	default:
		os.Exit(m.Run())
	}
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

const windowsPressChild = "press"
const windowsPressPassed = "WebView2 press probe completed"

func TestWhatTheWindowHearsOfAPress(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	child := exec.CommandContext(ctx, exe)
	child.Env = append(os.Environ(), windowsLiveChild+"="+windowsPressChild)
	child.WaitDelay = 5 * time.Second
	out, err := child.CombinedOutput()
	if err != nil || !strings.Contains(string(out), windowsPressPassed) {
		t.Fatalf("Windows press fixture failed: process=%v context=%v\n%s", err, ctx.Err(), out)
	}
	t.Logf("%s", out)
}

const windowsPressPage = `<!doctype html>
<title>Windows Press Probe</title>
<style>
  body { user-select: none }
  button { position: fixed; left: 30%; top: 30%; width: 40%; height: 40%; }
</style>
<button type="button">Probe</button>
<script>
const button = document.querySelector("button");
let reports = Promise.resolve();
function report(event) {
  reports = reports.then(() => fetch("/press-report", {
    method: "POST", body: JSON.stringify(event),
  }));
}
for (const kind of ["click", "pointerdown", "pointermove", "pointerup", "keydown", "keyup"]) {
  document.addEventListener(kind, event => {
    if (kind === "pointermove" && event.buttons !== 1) return;
    report({
      kind, trusted: event.isTrusted, onButton: event.target === button,
      button: event.button, key: event.key, x: event.clientX * devicePixelRatio,
    });
    if (kind === "pointerup" && event.isTrusted && event.button === 2 && event.target === button) {
      button.focus();
      report({kind: "focus", onButton: document.activeElement === button && document.hasFocus()});
    }
  });
}
document.addEventListener("contextmenu", event => event.preventDefault());
requestAnimationFrame(() => report({kind: "ready"}));
</script>`

type windowsPressEvent struct {
	Kind     string
	Trusted  bool
	OnButton bool
	Button   int
	Key      string
	X        float64
}

type windowsPressNotice struct {
	hwnd  uintptr
	event uintptr
	point image.Point
}

func runWindowsPressFixture() error {
	data, err := os.MkdirTemp("", "suite-press-")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	page := make(chan windowsPressEvent, 32)
	assets := http.NewServeMux()
	assets.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, windowsPressPage)
	})
	assets.HandleFunc("POST /press-report", func(w http.ResponseWriter, r *http.Request) {
		var event windowsPressEvent
		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		select {
		case page <- event:
			w.WriteHeader(http.StatusNoContent)
		case <-ctx.Done():
			http.Error(w, ctx.Err().Error(), http.StatusServiceUnavailable)
		}
	})
	// The interceptor and notice snapshots run on the same Wails UI thread.
	var notices []windowsPressNotice
	app := application.New(application.Options{
		Name:   "Windows Press Probe",
		Assets: application.AssetOptions{Handler: assets, DisableLogging: true},
		Windows: application.WindowsOptions{
			WebviewUserDataPath: data,
			WndProcInterceptor: func(hwnd uintptr, msg uint32, wParam, lParam uintptr) (uintptr, bool) {
				if msg == w32.WM_PARENTNOTIFY {
					notices = append(notices, windowsPressNotice{
						hwnd: hwnd, event: wParam & 0xffff,
						point: image.Pt(int(int16(lParam)), int(int16(lParam>>16))),
					})
				}
				return 0, false
			},
		},
	})
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Windows Press Probe", Width: 440, Height: 280,
	})
	result := make(chan error, 1)
	go func() {
		result <- observeWindowsPresses(ctx, win, page, &notices)
		app.Quit()
	}()
	if err := app.Run(); err != nil {
		return err
	}
	select {
	case err := <-result:
		return err
	default:
		return errors.New("the press window closed before the probe completed")
	}
}

func observeWindowsPresses(ctx context.Context, win *application.WebviewWindow, page <-chan windowsPressEvent, notices *[]windowsPressNotice) error {
	var seen []windowsPressEvent
	await := func(kind string, matches func(windowsPressEvent) bool) (windowsPressEvent, error) {
		for {
			select {
			case event := <-page:
				seen = append(seen, event)
				if event.Kind == kind && matches(event) {
					return event, nil
				}
			case <-ctx.Done():
				return windowsPressEvent{}, fmt.Errorf("waiting for %s: %w; foreground=%#x page events=%+v",
					kind, ctx.Err(), w32.GetForegroundWindow(), seen)
			}
		}
	}
	if _, err := await("ready", func(windowsPressEvent) bool { return true }); err != nil {
		return err
	}
	var hwnd w32.HWND
	application.InvokeSync(func() {
		hwnd = w32.HWND(uintptr(win.NativeWindow()))
		win.Focus()
	})
	if hwnd == 0 {
		return errors.New("press fixture did not get its window handle")
	}
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for w32.GetForegroundWindow() != hwnd {
		select {
		case <-tick.C:
		case <-ctx.Done():
			return fmt.Errorf("window %#x did not come to the foreground (foreground=%#x): %w",
				hwnd, w32.GetForegroundWindow(), ctx.Err())
		}
	}

	// Wails' framed window resizes the WebView2 controller to its client rect.
	rect := w32.GetClientRect(hwnd)
	bounds := image.Rect(int(rect.Left), int(rect.Top), int(rect.Right), int(rect.Bottom))
	left, top := w32.ClientToScreen(hwnd, 0, 0)
	origin := image.Pt(left, top)
	center := origin.Add(image.Pt(bounds.Dx()/2, bounds.Dy()/2))
	dragStart := origin.Add(image.Pt(bounds.Dx()/8, bounds.Dy()/2))
	dragEnd := origin.Add(image.Pt(bounds.Dx()*7/8, bounds.Dy()/2))
	dragDistance := w32.GetSystemMetrics(w32.SM_CXDRAG)
	if dragDistance <= 0 || dragEnd.X-dragStart.X <= dragDistance {
		return fmt.Errorf("cannot cross system drag distance %d inside web view %v", dragDistance, bounds)
	}
	move, err := absolutePressMove(dragEnd)
	if err != nil {
		return err
	}

	const leftDown, leftUp, rightDown, rightUp = 0x0002, 0x0004, 0x0008, 0x0010
	primaryDown, primaryUp := mousePressInput(leftDown), mousePressInput(leftUp)
	secondaryDown, secondaryUp := mousePressInput(rightDown), mousePressInput(rightUp)
	send := func(inputs ...windowsPressInput) error {
		if foreground := w32.GetForegroundWindow(); foreground != hwnd {
			return fmt.Errorf("press window %#x lost foreground to %#x", hwnd, foreground)
		}
		return sendWindowsPressInput(inputs...)
	}
	pointerUp := func(button int, onButton bool) error {
		_, err := await("pointerup", func(event windowsPressEvent) bool {
			return event.Trusted && event.Button == button && (!onButton || event.OnButton)
		})
		return err
	}
	keystroke := func(kind string) error {
		_, err := await(kind, func(event windowsPressEvent) bool {
			return event.Trusted && event.Key == "Enter" && event.OnButton
		})
		return err
	}
	place := func(point image.Point) error {
		if !w32.SetCursorPos(point.X, point.Y) {
			return fmt.Errorf("cannot place system cursor at %v", point)
		}
		return nil
	}
	run := func(label, wantEvent string, input func() error) error {
		seen = nil
		start := application.InvokeSyncWithResult(func() int { return len(*notices) })
		err := input()
		// The page acknowledgment follows system input dispatch. Read the
		// window thread's notices after the acknowledgment in each phase.
		noticeErr := checkWindowsPress(label, wantEvent, err == nil, hwnd, start, notices, bounds, origin)
		if err != nil {
			return fmt.Errorf("%s: %w", label, err)
		}
		return noticeErr
	}
	// Pin the exact notices from the first successful hosted run.
	if err := run("primary-click", "WM_LBUTTONDOWN", func() error {
		if err := place(center); err != nil {
			return err
		}
		if err := send(primaryDown, primaryUp); err != nil {
			return err
		}
		if err := pointerUp(0, true); err != nil {
			return err
		}
		_, err := await("click", func(event windowsPressEvent) bool {
			return event.Trusted && event.Button == 0 && event.OnButton
		})
		return err
	}); err != nil {
		return err
	}
	if err := run("primary-drag", "WM_LBUTTONDOWN", func() error {
		if err := place(dragStart); err != nil {
			return err
		}
		if err := send(primaryDown); err != nil {
			return err
		}
		released := false
		defer func() {
			if !released {
				_ = sendWindowsPressInput(primaryUp)
			}
		}()
		down, err := await("pointerdown", func(event windowsPressEvent) bool {
			return event.Trusted && event.Button == 0
		})
		if err != nil {
			return err
		}
		if err := send(move); err != nil {
			return err
		}
		if _, err := await("pointermove", func(event windowsPressEvent) bool {
			return event.Trusted && event.X-down.X > float64(dragDistance)
		}); err != nil {
			return err
		}
		if err := send(primaryUp); err != nil {
			return err
		}
		released = true
		return pointerUp(0, false)
	}); err != nil {
		return err
	}
	if err := run("secondary-click", "WM_RBUTTONDOWN", func() error {
		if err := place(center); err != nil {
			return err
		}
		if err := send(secondaryDown, secondaryUp); err != nil {
			return err
		}
		return pointerUp(2, true)
	}); err != nil {
		return err
	}
	return run("enter", "", func() error {
		if _, err := await("focus", func(event windowsPressEvent) bool { return event.OnButton }); err != nil {
			return err
		}
		if err := send(enterPressInput(false), enterPressInput(true)); err != nil {
			return err
		}
		if err := keystroke("keydown"); err != nil {
			return err
		}
		return keystroke("keyup")
	})
}

func checkWindowsPress(label, wantEvent string, trustedPage bool, hwnd w32.HWND, start int, notices *[]windowsPressNotice, bounds image.Rectangle, origin image.Point) error {
	const pointerDown, pointerUp = 0x0246, 0x0247
	var events, inside []string
	var release bool
	application.InvokeSync(func() {
		for _, notice := range (*notices)[start:] {
			if notice.hwnd != uintptr(hwnd) {
				continue
			}
			name := w32.WMMessageToString(notice.event)
			point := notice.point
			hasPoint := true
			switch notice.event {
			case w32.WM_LBUTTONUP, w32.WM_RBUTTONUP, w32.WM_MBUTTONUP, w32.WM_XBUTTONUP:
				release = true
			case w32.WM_LBUTTONDOWN, w32.WM_RBUTTONDOWN, w32.WM_MBUTTONDOWN, w32.WM_XBUTTONDOWN:
			case pointerDown:
				name, point = "WM_POINTERDOWN", point.Sub(origin)
			case pointerUp:
				name, point, release = "WM_POINTERUP", point.Sub(origin), true
			default:
				hasPoint = false
			}
			events = append(events, name)
			relation := "n/a"
			if hasPoint {
				relation = strconv.FormatBool(point.In(bounds))
			}
			inside = append(inside, relation)
		}
	})
	fmt.Printf("Windows press %s: notice=%t events=%v inside-webview=%v release=%t trusted-page=%t\n",
		label, len(events) != 0, events, inside, release, trustedPage)

	var wantEvents, wantInside []string
	if wantEvent != "" {
		wantEvents, wantInside = []string{wantEvent}, []string{"true"}
	}
	if !slices.Equal(events, wantEvents) || !slices.Equal(inside, wantInside) || release {
		return fmt.Errorf("%s: WM_PARENTNOTIFY changed: got events=%v inside-webview=%v release=%t, want events=%v inside-webview=%v release=false",
			label, events, inside, release, wantEvents, wantInside)
	}
	return nil
}

// INPUT is a type tag followed by a union. MOUSEINPUT is its largest
// member and supplies the native alignment.
type windowsPressInput struct {
	kind  uint32
	mouse struct {
		x, y                   int32
		data, flags, timestamp uint32
		extra                  uintptr
	}
}

func mousePressInput(flags uint32) windowsPressInput {
	var input windowsPressInput // INPUT_MOUSE is zero.
	input.mouse.flags = flags
	return input
}

func enterPressInput(up bool) windowsPressInput {
	input := windowsPressInput{kind: 1} // INPUT_KEYBOARD
	key := (*struct {
		virtualKey, scanCode uint16
		flags, timestamp     uint32
		extra                uintptr
	})(unsafe.Pointer(&input.mouse))
	key.virtualKey = w32.VK_RETURN
	if up {
		key.flags = 0x0002 // KEYEVENTF_KEYUP
	}
	return input
}

func absolutePressMove(point image.Point) (windowsPressInput, error) {
	left := w32.GetSystemMetrics(w32.SM_XVIRTUALSCREEN)
	top := w32.GetSystemMetrics(w32.SM_YVIRTUALSCREEN)
	width := w32.GetSystemMetrics(w32.SM_CXVIRTUALSCREEN)
	height := w32.GetSystemMetrics(w32.SM_CYVIRTUALSCREEN)
	if width < 2 || height < 2 || !point.In(image.Rect(left, top, left+width, top+height)) {
		return windowsPressInput{}, fmt.Errorf("drag endpoint %v is outside virtual desktop (%d,%d %dx%d)",
			point, left, top, width, height)
	}
	// MOVE | MOVE_NOCOALESCE | VIRTUALDESK | ABSOLUTE.
	input := mousePressInput(0x0001 | 0x2000 | 0x4000 | 0x8000)
	input.mouse.x = int32(int64(point.X-left) * 65535 / int64(width-1))
	input.mouse.y = int32(int64(point.Y-top) * 65535 / int64(height-1))
	return input, nil
}

func sendWindowsPressInput(inputs ...windowsPressInput) error {
	sendInput := user32.NewProc("SendInput")
	n, _, err := sendInput.Call(uintptr(len(inputs)), uintptr(unsafe.Pointer(&inputs[0])), unsafe.Sizeof(inputs[0]))
	if n != uintptr(len(inputs)) {
		if n == 1 && len(inputs) == 2 {
			// A two-input batch is a press and its release. Clean up
			// if Windows accepted just the press.
			_ = sendWindowsPressInput(inputs[1])
		}
		return fmt.Errorf("SendInput accepted %d/%d inputs: %v", n, len(inputs), err)
	}
	return nil
}
