package frostui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBannerCloseNamesItsButton(t *testing.T) {
	closed := false
	tt := ui.NewTester(func() {
		BannerClose(Warning, "dialog-warning", "Deleted elsewhere", "", "Close", nil, func() { closed = true })
		ui.Text("after")
	}, 600, 200)
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	if !closed {
		t.Error("the close button did not report")
	}
	tt2 := ui.NewTester(func() {
		BannerClose(Warning, "dialog-warning", "A notice", "", "", nil, func() {})
		Banner(Warning, "dialog-warning", "Another", "", nil, func() {})
	}, 600, 200)
	if _, ok := tt2.Find("Close"); ok {
		t.Error("an empty label drew a close button")
	}
	if _, ok := tt2.Find("Dismiss"); !ok {
		t.Error("Banner's button is no longer Dismiss")
	}
}
