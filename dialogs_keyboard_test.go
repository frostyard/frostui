package frostui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestEscapeCancelsConfirmation(t *testing.T) {
	for _, tc := range []struct {
		name        string
		destructive bool
	}{
		{name: "ordinary"},
		{name: "destructive", destructive: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d Dialogs
			confirmed, canceled := 0, 0
			d.Ask(Confirm{
				Title:       "Apply this change?",
				Action:      "Apply",
				Destructive: tc.destructive,
				OnConfirm:   func() { confirmed++ },
				OnCancel:    func() { canceled++ },
			})
			tt := ui.NewTester(d.View, 800, 600)
			if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Apply this change?"); !ok {
				t.Fatal("confirmation did not open")
			}

			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if confirmed != 0 || canceled != 1 {
				t.Errorf("Escape called OnConfirm %d times and OnCancel %d times; want 0 and 1", confirmed, canceled)
			}
			if d.Showing() {
				t.Error("confirmation stayed open after Escape")
			}
		})
	}
}

func TestCodeDialogEnterDoesNotSendByDefault(t *testing.T) {
	shown := ui.NewSignal[*CodeText](nil)
	sent := 0
	tt := ui.NewTester(func() {
		CodeDialog(shown, func(*CodeText) { sent++ }, nil)
	}, 900, 700)
	shown.Set(&CodeText{Title: "Report this problem?", Text: "kind: crash", Action: "Send"})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Send"); !ok {
		t.Fatal("report preview did not show a Send button")
	}

	// No click or Tab before Enter: this is the freshly opened preview.
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if sent != 0 {
		t.Errorf("Enter sent the report %d times; want 0", sent)
	}
}
