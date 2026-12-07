package desktop

import (
	"slices"
	"testing"
)

func TestButtonsFromLayout(t *testing.T) {
	for _, tc := range []struct {
		layout      string
		left, right []string
	}{
		{"", nil, []string{"minimize", "maximize", "close"}},
		{"close, icon, maximize : minimize, close, appmenu, spacer", []string{"close", "maximize"}, []string{"minimize"}},
		{":", nil, nil},
	} {
		left, right := buttonsFromLayout(tc.layout)
		if !slices.Equal(left, tc.left) || !slices.Equal(right, tc.right) {
			t.Errorf("decoration buttons for %q = %v : %v, want %v : %v", tc.layout, left, right, tc.left, tc.right)
		}
	}
}

func TestDoubleClickSetting(t *testing.T) {
	for input, want := range map[string]string{
		"": "toggle-maximize", " toggle-maximize ": "toggle-maximize",
		"toggle-maximize-horizontally": "toggle-maximize",
		"toggle-maximize-vertically":   "toggle-maximize",
		"minimize":                     "minimize", "lower": "minimize", "none": "none", "shade": "none",
	} {
		if got := doubleClickSetting(input); got != want {
			t.Errorf("titlebar double-click %q = %q, want %q", input, got, want)
		}
	}
}
