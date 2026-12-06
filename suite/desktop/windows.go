package desktop

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

type roleWindow struct {
	name   string
	role   Role
	key    string
	window application.Window
	closed bool
}

// Open opens a role window with optional JSON data in its URL's role query.
// Singleton roles always raise their existing window. For a Many role,
// matching nonempty keys raise the existing window and an empty key opens a
// new one. Raising a window leaves its page and its original data intact.
func (d *Desktop) Open(roleName, key string, data any) (application.Window, error) {
	role, exists := d.roles[roleName]
	if !exists {
		return nil, fmt.Errorf("unknown desktop role %q", roleName)
	}

	d.openMu.Lock()
	defer d.openMu.Unlock()
	d.mu.Lock()
	for _, entry := range d.opened {
		if entry.role.Name == roleName && (!role.Many || (key != "" && key == entry.key)) {
			window := entry.window
			d.mu.Unlock()
			window.UnMinimise()
			window.Show()
			window.Focus()
			return window, nil
		}
	}
	d.mu.Unlock()

	page, err := roleURL(d.baseURL, data)
	if err != nil {
		return nil, err
	}
	d.nextID++
	entry := &roleWindow{name: fmt.Sprintf("role-%d", d.nextID), role: role, key: key}
	d.mu.Lock()
	d.opened[entry.name] = entry
	d.mu.Unlock()
	return d.create(d.windowOptions(entry, page)), nil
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
	if entry != nil {
		entry.window = window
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
			application.InvokeSync(func() {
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
	d.openMu.Lock()
	d.mu.Lock()
	if entry.closed {
		d.mu.Unlock()
		d.openMu.Unlock()
		return
	}
	entry.closed = true
	delete(d.opened, entry.name)
	var dependents []application.Window
	for _, other := range d.opened {
		if other.role.ClosesWith == entry.role.Name && other.window != nil {
			dependents = append(dependents, other.window)
		}
	}
	d.mu.Unlock()
	if entry.role.KeepSize && d.keeper != nil {
		d.keeper.flush()
	}
	d.openMu.Unlock()
	for _, dependent := range dependents {
		dependent.Close()
	}
}
