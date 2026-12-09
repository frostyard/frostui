package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// ErrWindowOpening is returned when the requested instance is still being created.
var ErrWindowOpening = errors.New("desktop window is opening")

type roleWindow struct {
	name             string
	role             Role
	key              string
	window           application.Window
	lifetime         *windowLifetime
	creating         map[application.Window]*windowLifetime
	ready            chan struct{}
	closed           bool
	closingWithOwner bool
}

type windowLifetime struct {
	ctx           context.Context
	cancel        context.CancelFunc
	closed        bool
	closeApproved bool
	closePending  closeKind
	sizeObserved  bool
	keptSize      windowState
	taskbarReady  bool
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
	if d.quitCommitted {
		d.mu.Unlock()
		return nil, errors.New("desktop is quitting")
	}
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
	entry := &roleWindow{name: fmt.Sprintf("role-%d", d.nextID), role: role.Role, key: key, ready: make(chan struct{})}
	d.opened[entry.name] = entry
	d.mu.Unlock()

	// The encoder and Wails' synchronous OnCreate callbacks can call Open
	// again. Keep the reservation without holding the registry lock, and
	// release it if encoding fails or an app callback panics.
	defer func() {
		d.mu.Lock()
		if entry.window == nil {
			delete(d.opened, entry.name)
			entry.finishCreation(nil)
		}
		d.mu.Unlock()
		d.advanceQuit()
	}()
	page, err := roleURL(role.page, data)
	if err != nil {
		return nil, err
	}
	d.mu.Lock()
	entry.creating = make(map[application.Window]*windowLifetime)
	d.mu.Unlock()
	window := d.create(d.windowOptions(entry, page))
	d.mu.Lock()
	entry.finishCreation(window)
	closed := entry.lifetime != nil && entry.lifetime.closed
	if entry.lifetime != nil && entry.lifetime.sizeObserved {
		size := entry.lifetime.keptSize
		if size.Width != 0 {
			d.keeper.observe(size.Width, size.Height, false)
		}
		if size.Maximised || size.Width == 0 {
			d.keeper.observe(0, 0, size.Maximised)
		}
	}
	var pending closeKind
	if entry.closingWithOwner {
		pending = closeDependent
	} else if entry.lifetime != nil {
		pending = entry.lifetime.closePending
	}
	d.mu.Unlock()
	if closed {
		d.windowClosed(entry, window, entry.lifetime)
	} else if pending != "" {
		d.closeWindow(entry, window, pending, false)
	}
	d.updateTaskbarCount()
	return window, nil
}

// Confirm ownership using the exact window returned by NewWithOptions. A
// creation hook may have seen other windows with the reserved name.
func (entry *roleWindow) finishCreation(window application.Window) {
	entry.window = window
	entry.lifetime = entry.creating[window]
	for candidate, lifetime := range entry.creating {
		if candidate != window {
			lifetime.cancel()
		}
	}
	entry.creating = nil
	close(entry.ready)
}

// WindowContext returns the lifetime context of an open role window.
// It reports false for a nil, foreign, still opening or closed window.
func (d *Desktop) WindowContext(window application.Window) (context.Context, bool) {
	if window == nil {
		return nil, false
	}
	name := window.Name()
	d.mu.Lock()
	defer d.mu.Unlock()
	entry := d.opened[name]
	if entry == nil || entry.window != window || entry.lifetime == nil || entry.lifetime.ctx.Err() != nil {
		return nil, false
	}
	return entry.lifetime.ctx, true
}

// AwaitWindowContext returns the owning role context for a stream that may
// arrive while Wails is still returning the window from creation. Cancellation
// or an unowned or closed window returns false.
func (d *Desktop) AwaitWindowContext(ctx context.Context, window application.Window) (context.Context, bool) {
	if window == nil {
		return nil, false
	}
	name := window.Name()
	d.mu.Lock()
	var ready <-chan struct{}
	var candidate context.Context
	if entry := d.opened[name]; entry != nil {
		if lifetime := entry.creating[window]; lifetime != nil {
			ready, candidate = entry.ready, lifetime.ctx
		}
	}
	d.mu.Unlock()
	if ready != nil {
		select {
		case <-ready:
		case <-ctx.Done():
			return nil, false
		case <-candidate.Done():
			return nil, false
		}
	}
	if ctx.Err() != nil {
		return nil, false
	}
	return d.WindowContext(window)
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
		if state.Maximised && !d.keeper.sizeOnly {
			options.StartState = application.WindowStateMaximised
		}
	}
	if d.fitInitialSize != nil {
		// Fit Wails' normal defaults too when a role leaves a dimension unset.
		if options.Width == 0 {
			options.Width = 800
		}
		if options.Height == 0 {
			options.Height = 600
		}
		options.Width, options.Height = d.fitInitialSize(options.Width, options.Height)
		options.Width = max(options.Width, options.MinWidth)
		options.Height = max(options.Height, options.MinHeight)
	}
	return options
}

// The GTK view is attached while Wails may still be returning the new role
// window. Both the reserved candidate and the confirmed window own its frame.
func (d *Desktop) nativeRole(w application.Window) (Role, bool) {
	name := w.Name()
	d.mu.Lock()
	defer d.mu.Unlock()
	entry := d.opened[name]
	if entry != nil && (entry.window == w || entry.creating[w] != nil) {
		return entry.role, true
	}
	return Role{}, false
}

// Wails calls this before it runs the new window.
func (d *Desktop) windowCreated(window application.Window) {
	id, name := window.ID(), window.Name()
	d.mu.Lock()
	var view *viewPolicy
	if id != 0 && d.pagePolicies[id] == nil {
		view = &viewPolicy{window: window, state: policyPending, changed: make(chan struct{})}
		d.pagePolicies[id] = view
	}
	entry := d.opened[name]
	var lifetime *windowLifetime
	if entry != nil && entry.creating != nil && entry.creating[window] == nil {
		ctx, cancel := context.WithCancel(d.lifetime)
		lifetime = &windowLifetime{ctx: ctx, cancel: cancel}
		entry.creating[window] = lifetime
	}
	d.mu.Unlock()

	if view != nil || lifetime != nil {
		window.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) {
			if view != nil {
				d.dropPagePolicy(id, view)
			}
			if lifetime != nil {
				d.windowClosed(entry, window, lifetime)
			}
		})
	}
	if d.attach != nil {
		d.attach(window, d.policy)
	}
	if lifetime == nil {
		return
	}
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if !d.closeWindow(entry, window, closeCompositor, true) {
			event.Cancel()
		}
	})
	for _, event := range []events.WindowEventType{
		events.Common.WindowFocus, events.Common.WindowMaximise, events.Common.WindowUnMaximise,
		events.Linux.WindowDidResize,
	} {
		window.OnWindowEvent(event, func(*application.WindowEvent) {
			d.chromeChanged(window)
		})
	}
	if windowsChrome {
		window.OnWindowEvent(events.Common.WindowDidResize, func(*application.WindowEvent) {
			d.chromeChanged(window)
		})
		if d.options.Tray.Count != nil {
			ready := func(*application.WindowEvent) {
				d.mu.Lock()
				lifetime.taskbarReady = true
				d.mu.Unlock()
				d.updateTaskbarCount()
			}
			window.OnWindowEvent(events.Common.WindowShow, ready)
			window.OnWindowEvent(events.Common.WindowRuntimeReady, ready)
		}
	}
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
				switch {
				case lifetime.closed:
				case entry.window == window:
					d.keeper.observe(width, height, maximised)
				case entry.creating[window] == lifetime:
					lifetime.sizeObserved = true
					if !maximised && entry.role.acceptsSize(width, height) {
						lifetime.keptSize.Width, lifetime.keptSize.Height = width, height
					}
					lifetime.keptSize.Maximised = maximised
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

func (d *Desktop) chromeChanged(window application.Window) {
	if _, owned := d.WindowContext(window); owned {
		window.ExecJS(`window.dispatchEvent(new Event("frostui:chrome-change"))`)
	}
}

// Drop paths can only come from native code, not the page-facing service.
func (d *Desktop) fileDropped(window application.Window, paths []string) bool {
	d.mu.Lock()
	entry := d.opened[window.Name()]
	optedIn := entry != nil && entry.window == window && entry.role.FileDrop &&
		entry.lifetime != nil && entry.lifetime.ctx.Err() == nil
	d.mu.Unlock()
	if !optedIn {
		return false
	}
	var local []string
	for _, path := range paths {
		if path != "" && utf8.ValidString(path) {
			local = append(local, path)
		}
	}
	if len(local) == 0 {
		return false
	}
	payload, _ := json.Marshal(struct {
		Paths []string `json:"paths"`
	}{local})
	window.ExecJS(`window.dispatchEvent(new CustomEvent("frostui:file-drop",{detail:` + string(payload) + `}))`)
	return true
}

func (d *Desktop) windowClosed(entry *roleWindow, window application.Window, lifetime *windowLifetime) {
	d.mu.Lock()
	lifetime.closed = true
	lifetime.cancel()
	if entry.window != window || entry.closed {
		d.mu.Unlock()
		return
	}
	entry.closed = true
	delete(d.opened, entry.name)
	if d.taskbarOwner == entry {
		d.taskbarOwner = nil
	}
	if vote := d.closeVotes[entry]; vote != nil {
		d.removeCloseVote(entry, vote)
	}
	dependents := make(map[*roleWindow]application.Window)
	if d.quitRound == nil && !d.quitCommitted {
		for _, other := range d.opened {
			if other.role.ClosesWith != entry.role.Name {
				continue
			}
			if other.window == nil {
				other.closingWithOwner = true
			} else {
				dependents[other] = other.window
			}
		}
	}
	d.mu.Unlock()
	if entry.role.KeepSize && d.keeper != nil {
		d.keeper.flush()
	}
	d.updateTaskbarCount()
	for other, dependent := range dependents {
		d.closeWindow(other, dependent, closeDependent, false)
	}
	d.advanceQuit()
}
