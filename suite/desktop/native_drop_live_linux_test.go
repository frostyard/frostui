//go:build integration && linux && cgo && !gtk3 && !server

package desktop

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func runDropReceiver() error {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/", "/preview":
			fmt.Fprint(w, `<!doctype html><script type="module" src="/drop.js"></script>`)
		case "/drop.js":
			w.Header().Set("Content-Type", "text/javascript")
			fmt.Fprint(w, `
				import "/wails/runtime.js";
				const report = (event) => fetch("/drop-report?" + new URLSearchParams({ event }));
				const drops = [];
				window.addEventListener("frostui:file-drop", (event) => drops.push(event.detail));
				window.addEventListener("suite:inspect-drops", () =>
					report("DROP STATE " + location.pathname + " " + JSON.stringify(drops)));
				await report("DROP READY " + location.pathname);
			`)
		case "/drop-report":
			fmt.Println(r.URL.Query().Get("event"))
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	})
	d, err := New(Options{
		ID: "org.example.suitedrop", Assets: application.AssetOptions{Handler: handler},
		Roles: []Role{
			{Name: "editor", Title: "Suite Drop Receiver", Width: 380, Height: 240, FileDrop: true},
			{Name: "preview", Title: "Suite Drop Preview", Width: 380, Height: 240, Path: "/preview"},
		},
	})
	if err != nil {
		return err
	}
	receiver, err := d.Open("editor", "", nil)
	if err != nil {
		return err
	}
	preview, err := d.Open("preview", "", nil)
	if err != nil {
		return err
	}
	go func() {
		defer d.App().Quit()
		commands := bufio.NewScanner(os.Stdin)
		var closeSource func()
		defer func() {
			if closeSource != nil {
				closeSource()
			}
		}()
		for commands.Scan() {
			switch commands.Text() {
			case "inspect":
				optedIn, inErr := inspectNativeDrop(receiver, true)
				optedOut, outErr := inspectNativeDrop(preview, false)
				if inErr != nil || outErr != nil {
					fmt.Printf("DROP TARGETS errors %v %v\n", inErr, outErr)
				} else {
					fmt.Printf("DROP TARGETS %d %d\n", optedIn, optedOut)
				}
			case "local":
				closeSource = openLocalDropSource()
			case "close-local":
				closeSource()
				closeSource = nil
				fmt.Println("DROP SOURCE CLOSED")
			case "read-editor":
				receiver.ExecJS(`window.dispatchEvent(new Event("suite:inspect-drops"))`)
			case "read-preview":
				preview.ExecJS(`window.dispatchEvent(new Event("suite:inspect-drops"))`)
			}
		}
	}()
	return d.App().Run()
}

func TestNativeFileDropWiring(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	start := func(mode string) (io.WriteCloser, *bufio.Scanner) {
		t.Helper()
		cmd := exec.CommandContext(ctx, exe)
		cmd.Env = append(os.Environ(), "SUITE_NATIVE_FIXTURE="+mode)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		input, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		output, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_ = input.Close()
			_ = cmd.Wait()
			if t.Failed() {
				t.Log(stderr.String())
			}
		})
		return input, bufio.NewScanner(output)
	}
	read := func(events *bufio.Scanner, prefix string) string {
		t.Helper()
		for events.Scan() {
			got := events.Text()
			if strings.HasPrefix(got, prefix) {
				return got
			}
		}
		t.Fatalf("waiting for %q: scanner=%v context=%v", prefix, events.Err(), ctx.Err())
		return ""
	}
	expect := func(events *bufio.Scanner, prefix, want string) {
		t.Helper()
		if got := read(events, prefix); got != want {
			t.Fatalf("want %q, got %q", want, got)
		}
	}
	xdo := func(args ...string) string {
		t.Helper()
		out, err := exec.CommandContext(ctx, "xdotool", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("xdotool %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	window := func(title string) string {
		return xdo("search", "--sync", "--onlyvisible", "--limit", "1", "--name", "^"+title+"$")
	}
	input, receiver := start("drop-receiver")
	ready := make(map[string]bool)
	for len(ready) < 2 && receiver.Scan() {
		if path, ok := strings.CutPrefix(receiver.Text(), "DROP READY "); ok {
			ready[path] = true
		}
	}
	if !ready["/"] || !ready["/preview"] {
		t.Fatalf("file drop pages not ready: %v (context: %v)", ready, ctx.Err())
	}
	send := func(command string) {
		if _, err := fmt.Fprintln(input, command); err != nil {
			t.Fatal(err)
		}
	}
	send("inspect")
	expect(receiver, "DROP TARGETS", "DROP TARGETS 1 0")
	destination := window("Suite Drop Receiver")
	xdo("windowmove", window("Suite Drop Preview"), "440", "460")
	xdo("windowmove", destination, "440", "100")
	drag := func(sourceEvents *bufio.Scanner, accept string) string {
		t.Helper()
		source := window("Suite Drop Source")
		xdo("windowmove", source, "40", "100", "windowactivate", "--sync", source)
		xdo("mousemove", "--sync", "--window", source, "30", "48", "mousedown", "1")
		// Release the button even if an assertion fails before the drop.
		defer func() { _ = exec.Command("xdotool", "mouseup", "1").Run() }()
		expect(sourceEvents, "DRAG STARTED", "DRAG STARTED")
		xdo("mousemove", "--sync", "--window", destination, "120", "115")
		expect(receiver, "DROP ACCEPT", accept)
		xdo("mouseup", "1")
		return read(sourceEvents, "DRAG FINISHED")
	}
	send("local")
	drag(receiver, "DROP ACCEPT local=1 accepted=0")
	send("read-editor")
	expect(receiver, "DROP STATE", "DROP STATE / []")
	// Close the fixture's local source before looking for the other process.
	send("close-local")
	expect(receiver, "DROP SOURCE CLOSED", "DROP SOURCE CLOSED")
	_, remote := start("drop-source")
	outcome := drag(remote, "DROP ACCEPT local=0 accepted=1")
	// GTK has finished the drop and queued its WebKit script before the source
	// reports completion. Query both views even when no drop event was sent.
	send("read-editor")
	editorState := read(receiver, "DROP STATE / ")
	send("read-preview")
	previewState := read(receiver, "DROP STATE /preview ")
	const wantEditor = `DROP STATE / [{"paths":["/suite-inert-drop.txt","/suite-inert-second.txt"]}]`
	if editorState != wantEditor || previewState != "DROP STATE /preview []" {
		t.Fatalf("delivered drop state: editor=%q preview=%q; want editor=%q preview empty", editorState, previewState, wantEditor)
	}
	if outcome != "DRAG FINISHED accepted=1" {
		t.Fatalf("external drag did not complete successfully: %s", outcome)
	}
}
