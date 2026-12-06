package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// ErrWindowOpening is returned when the requested instance is still being created.
var ErrWindowOpening = errors.New("desktop window is opening")

type roleWindow struct {
	name         string
	role         Role
	key          string
	window       application.Window
	owner        application.Window
	context      context.Context
	cancel       context.CancelFunc
	closed       bool
	closePending bool
}

// Open opens a window at the role's page with optional JSON in its role query.
// Singleton roles always raise their existing window. For a Many role,
// matching nonempty keys raise the existing window and an empty key opens a
// new one. Raising a window leaves its page and its original data intact.
// A request for an instance still being created returns ErrWindowOpening.
func (d *Desktop) Open(roleName, key string, data any) (application.Window, error) {
	role, exists := d.roles[roleName]
	if !exists {
		return nil, fmt.Errorf("unknown desktop role %q", roleName)
	}

	d.mu.Lock()
	for _, entry := range d.opened {
		if entry.role.Name == roleName && (!role.Many || (key != "" && key == entry.key)) {
			window := entry.window
			d.mu.Unlock()
			if window == nil {
				return nil, ErrWindowOpening
			}
			window.UnMinimise()
			window.Show()
			window.Focus()
			return window, nil
		}
	}
	d.nextID++
	entry := &roleWindow{name: fmt.Sprintf("role-%d", d.nextID), role: role.Role, key: key}
	d.opened[entry.name] = entry
	d.mu.Unlock()

	// The encoder and Wails' synchronous OnCreate callbacks can call Open
	// again. Keep the reservation without holding the registry lock, and
	// release it if encoding fails or an app callback panics.
	defer func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		if entry.window == nil {
			delete(d.opened, entry.name)
			if entry.cancel != nil {
				entry.cancel()
			}
		}
	}()
	page, err := roleURL(role.page, data)
	if err != nil {
		return nil, err
	}
	window := d.create(d.windowOptions(entry, page))
	d.mu.Lock()
	entry.window = window
	closePending := entry.closePending && !entry.closed
	d.mu.Unlock()
	if closePending {
		window.Close()
	}
	return window, nil
}

// WindowContext returns the lifetime context of an open role window.
// It reports false for a nil, foreign or closed window.
func (d *Desktop) WindowContext(window application.Window) (context.Context, bool) {
	if window == nil {
		return nil, false
	}
	name := window.Name()
	d.mu.Lock()
	defer d.mu.Unlock()
	entry := d.opened[name]
	if entry == nil || entry.owner != window || entry.context.Err() != nil {
		return nil, false
	}
	return entry.context, true
}

func resolveRolePath(base *url.URL, path string) (string, error) {
	ref, err := url.Parse(path)
	if err != nil {
		return "", fmt.Errorf("parse role path: %w", err)
	}
	if ref.IsAbs() || ref.Host != "" || strings.HasPrefix(path, "//") || strings.Contains(ref.Path, "\\") {
		return "", fmt.Errorf("role path %q must be app-relative", path)
	}
	page := base.ResolveReference(ref)
	// An embedded URL reaches Wails as a relative URL again. A cleaned
	// path starting with two slashes would be read there as a host.
	if strings.HasPrefix(page.Path, "//") {
		return "", fmt.Errorf("role path %q resolves to an ambiguous path", path)
	}
	return page.String(), nil
}

func roleURL(page string, data any) (string, error) {
	encoded, err := json.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("encode window role: %w", err)
	}
	if string(encoded) == "null" || string(encoded) == "{}" {
		return page, nil
	}
	target, err := url.Parse(page)
	if err != nil {
		return "", fmt.Errorf("parse role page: %w", err)
	}
	query := target.Query()
	query.Set("role", string(encoded))
	target.RawQuery = query.Encode()
	return target.String(), nil
}

func (d *Desktop) windowOptions(entry *roleWindow, page string) application.WebviewWindowOptions {
	role := entry.role
	options := application.WebviewWindowOptions{
		Name:      entry.name,
		Title:     role.Title,
		Width:     role.Width,
		Height:    role.Height,
		MinWidth:  role.MinWidth,
		MinHeight: role.MinHeight,
		Frameless: d.options.CSD,
		URL:       page,
	}
	if role.KeepSize && d.keeper != nil {
		state := d.keeper.kept()
		if role.acceptsSize(state.Width, state.Height) {
			options.Width, options.Height = state.Width, state.Height
		}
		if state.Maximised {
			options.StartState = application.WindowStateMaximised
		}
	}
	return options
}

// Wails calls this before it runs the new window.
func (d *Desktop) windowCreated(window application.Window) {
	if d.attach != nil {
		d.attach(window, d.policy)
	}

	parent := context.Background()
	if d.app != nil {
		parent = d.app.Context()
	}
	name := window.Name()
	d.mu.Lock()
	entry := d.opened[name]
	if entry != nil && entry.owner == nil {
		entry.owner = window
		entry.context, entry.cancel = context.WithCancel(parent)
	} else {
		entry = nil
	}
	d.mu.Unlock()
	if entry == nil {
		return
	}

	window.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) {
		d.windowClosed(entry)
	})
	if entry.role.KeepSize && d.keeper != nil {
		observe := func(*application.WindowEvent) {
			d.invoke(func() {
				width, height := window.Size()
				if width <= 0 || height <= 0 {
					return
				}
				maximised := window.IsMaximised()
				d.mu.Lock()
				defer d.mu.Unlock()
				if !entry.closed {
					d.keeper.observe(width, height, maximised)
				}
			})
		}
		for _, event := range []events.WindowEventType{
			events.Linux.WindowDidResize, events.Common.WindowDidResize,
			events.Common.WindowMaximise, events.Common.WindowUnMaximise,
		} {
			window.OnWindowEvent(event, observe)
		}
	}
}

func (d *Desktop) windowClosed(entry *roleWindow) {
	d.mu.Lock()
	if entry.closed {
		d.mu.Unlock()
		return
	}
	entry.closed = true
	delete(d.opened, entry.name)
	entry.cancel()
	var dependents []application.Window
	for _, other := range d.opened {
		if other.role.ClosesWith != entry.role.Name {
			continue
		}
		if other.window == nil {
			other.closePending = true
			continue
		}
		dependents = append(dependents, other.window)
	}
	d.mu.Unlock()
	if entry.role.KeepSize && d.keeper != nil {
		d.keeper.flush()
	}
	for _, dependent := range dependents {
		dependent.Close()
	}
}
