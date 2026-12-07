//go:build linux && cgo && !gtk3 && !server

package desktop

import (
	"math"
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestAccentHex(t *testing.T) {
	for _, tc := range []struct {
		value any
		want  string
	}{
		{dbus.MakeVariant(dbus.MakeVariant([]float64{0.5, 0, 1})), "#8000ff"},
		{[]any{0.1, 0.6, 0.7}, "#1a99b3"},
		{[]any{0.5, "0", 1.0}, ""},
		{[]float64{0, 1}, ""},
		{[]float64{0.1, 1.1, 0}, ""},
		{[]float64{0, math.NaN(), 0}, ""},
	} {
		if got := accentHex(tc.value); got != tc.want {
			t.Errorf("portal accent for %v = %q, want %q", tc.value, got, tc.want)
		}
	}
}
