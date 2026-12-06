package desktop

import (
	"errors"
	"slices"
	"testing"
)

func TestOpenerRefusesUnlistedSchemes(t *testing.T) {
	p := windowPolicyFixture(t, Options{OpenSchemes: []string{"Fixture+App"}})
	var dispatched []string
	launchErr := errors.New("fixture launch failure")
	p.opener.launch = func(raw string) error {
		dispatched = append(dispatched, raw)
		return launchErr
	}

	for _, url := range []string{"file:///fixture", "data:text/plain,fixture", "other:target", "/relative", "https:opaque"} {
		allowed, err := p.allowNewWindow(url, true)
		if allowed || err == nil || errors.Is(err, launchErr) {
			t.Errorf("opener accepted unlisted or invalid target %q: allowed=%v err=%v", url, allowed, err)
		}
	}

	want := []string{"http://example.test/a", "https://example.test/b", "mailto:fixture@example.test", "fixture+app:target"}
	for _, url := range want {
		if allowed, err := p.allowNewWindow(url, true); allowed || !errors.Is(err, launchErr) {
			t.Errorf("opener did not dispatch %q: allowed=%v err=%v", url, allowed, err)
		}
	}
	if !slices.Equal(dispatched, want) {
		t.Errorf("unexpected external dispatch: got %q, want %q", dispatched, want)
	}
}
