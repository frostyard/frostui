package frostui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// connectionTester shows the connection conn holds, anew when it changes,
// as an app shows its state.
func connectionTester(conn *ui.Signal[Connection]) *ui.Tester {
	return ui.NewTester(func() {
		ui.Row().Children(func() { ui.Dynamic(func() { ConnectionStatus(conn.Get()) }) })
	}, 400, 100)
}

// connSignal holds conn; a Connection holds funcs, so every Set counts as
// a change.
func connSignal(conn Connection) *ui.Signal[Connection] { return ui.NewSignalFunc(conn, nil) }

func TestConnectionStatusNamesThePlace(t *testing.T) {
	conn := connSignal(Connection{Daemon: "exampled"})
	tt := connectionTester(conn)
	if !tt.HasText("Local") {
		t.Errorf("no Local in %q", tt.Texts())
	}
	a, ok := tt.AccessNamed("Connection: Local")
	if !ok || a.Description != "Connected to exampled" {
		t.Errorf("access %+v, %v", a, ok)
	}
	conn.Update(func(c Connection) Connection { c.Host = "mail.example.org"; return c })
	tt.Frame()
	if !tt.HasText("mail.example.org") || tt.HasText("Local") {
		t.Errorf("with a host: %q", tt.Texts())
	}
}

func TestConnectionStatusWarnsWithTheReason(t *testing.T) {
	tt := connectionTester(connSignal(Connection{State: Reconnecting, Daemon: "exampled", Reason: "The socket closed."}))
	a, ok := tt.AccessNamed("Connection: Local")
	if !ok || a.Description != "Reconnecting to exampled… The socket closed." {
		t.Errorf("access %+v, %v", a, ok)
	}
}

func TestConnectionStatusClicks(t *testing.T) {
	clicks := 0
	tt := connectionTester(connSignal(Connection{OnClick: func() { clicks++ }}))
	if a, ok := tt.AccessByRole(ui.RoleButton, "Connection: Local"); !ok || !a.Focusable {
		t.Fatalf("not a button that takes the focus: %+v, %v", a, ok)
	}
	if err := tt.Click("Connection: Local"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if clicks != 2 {
		t.Errorf("a click and Enter ran it %d times", clicks)
	}
}

func TestConnectingScreenOffersRetryAndDetails(t *testing.T) {
	retries, details := 0, 0
	conn := Connection{State: Connecting, Daemon: "exampled", Reason: "No such file.",
		OnRetry: func() { retries++ }, OnDetails: func() { details++ }}
	tt := ui.NewTester(func() { ConnectingScreen(conn) }, 800, 600)
	for _, want := range []string{"Connecting to exampled…", "No such file.", "Retry", "Details"} {
		if !tt.HasText(want) {
			t.Errorf("no %q in %q", want, tt.Texts())
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, ""); !ok {
		t.Error("the screen's text is no status for screen readers")
	}
	if err := tt.Click("Retry"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	if retries != 1 || details != 1 {
		t.Errorf("retries %d, details %d", retries, details)
	}
}

func TestConnectingScreenDrawsOnlyWhatItCanDo(t *testing.T) {
	conn := Connection{State: Reconnecting, Daemon: "exampled", Host: "hub.example.org"}
	tt := ui.NewTester(func() { ConnectingScreen(conn) }, 800, 600)
	if !tt.HasText("Reconnecting to exampled on hub.example.org…") || tt.HasText("Retry") || tt.HasText("Details") {
		t.Errorf("%q", tt.Texts())
	}
}
