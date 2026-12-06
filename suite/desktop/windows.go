package desktop

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"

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
	closed       bool
	closePending bool
}

// Open opens a role window with optional JSON data in its URL's role query.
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
	entry := &roleWindow{name: fmt.Sprintf("role-%d", d.nextID), role: role, key: key}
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
		}
	}()
	page, err := roleURL(d.baseURL, data)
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

func roleURL(base url.URL, data any) (string, error) {
	encoded, err := json.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("encode window role: %w", err)
	}
	if string(encoded) != "null" && string(encoded) != "{}" {
		query := base.Query()
		query.Set("role", string(encoded))
		base.RawQuery = query.Encode()
	}
	return base.String(), nil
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
	d.mu.Lock()
	entry := d.opened[window.Name()]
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
