package desktop

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

type opener struct {
	schemes map[string]bool
	launch  func(string) error
}

func newOpener(extra []string) (opener, error) {
	o := opener{schemes: map[string]bool{"http": true, "https": true, "mailto": true}}
	for _, scheme := range extra {
		u, err := url.Parse(scheme + ":target")
		if err != nil || u.Scheme == "" || !strings.EqualFold(scheme, u.Scheme) || u.Opaque != "target" {
			return opener{}, fmt.Errorf("invalid opener scheme %q", scheme)
		}
		o.schemes[u.Scheme] = true
	}
	return o, nil
}

func (o opener) open(raw string, pressed bool) error {
	if !pressed {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.User != nil || strings.ContainsAny(raw, " \\") {
		return errors.New("opener requires an absolute URL")
	}
	if !o.schemes[u.Scheme] {
		return fmt.Errorf("opener refuses URL scheme %q", u.Scheme)
	}
	if (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() == "" {
		return errors.New("opener HTTP URL requires a host")
	}
	if o.launch == nil {
		return errors.New("system opener is unavailable")
	}
	return o.launch(u.String())
}
