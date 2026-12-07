// Package bridge relays opaque lines between a Wails role window and an app's daemon.
package bridge

import (
	"context"
	"errors"
	"net"
	"sync"

	"github.com/frostyard/frostui/suite/desktop"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Dialer opens a fresh transport for the window that opened the stream.
// The context ends when the window or stream closes. The dialer must honor
// cancellation and complete any app-specific handshake before returning.
type Dialer func(context.Context, application.Window) (net.Conn, error)

// Register installs a named Wails stream for the desktop's role windows.
// Each page open dials once. The maximum is measured in payload bytes per line
// in either direction, excluding the LF delimiter.
func Register(d *desktop.Desktop, name string, maxLineBytes int, dial Dialer) error {
	// Wails v3.0.0 silently ignores names outside this range.
	if len(name) == 0 || len(name) > 256 {
		return errors.New("bridge stream name must be 1 to 256 bytes")
	}
	if maxLineBytes <= 0 {
		return errors.New("bridge maximum line length must be positive")
	}
	if dial == nil {
		return errors.New("bridge dialer is required")
	}
	if d == nil || d.App() == nil {
		return errors.New("bridge requires a running or initialized desktop")
	}
	d.App().HandleStream(name, func(c *application.StreamConn) {
		serve(c, d.AwaitWindowContext, maxLineBytes, dial)
	})
	return nil
}

type stream interface {
	Window() application.Window
	Context() context.Context
	Receive() ([]byte, error)
	Send([]byte) error
	Close() error
}

func serve(page stream, windowContext func(context.Context, application.Window) (context.Context, bool), maxLineBytes int, dial Dialer) {
	// Returning from the Wails handler closes the stream even before dialing.
	window := page.Window()
	pageContext := page.Context()
	owner, ok := windowContext(pageContext, window)
	if !ok {
		return
	}
	ctx, cancel := context.WithCancel(owner)
	defer cancel()
	stop := context.AfterFunc(pageContext, cancel)
	defer stop()
	if ctx.Err() != nil || pageContext.Err() != nil {
		return
	}

	transport, err := dial(ctx, window)
	if err != nil || transport == nil {
		return
	}

	var pumps sync.WaitGroup
	done := make(chan struct{}, 2)
	pumps.Go(func() {
		copyToDaemon(ctx, transport, page, maxLineBytes)
		done <- struct{}{}
	})
	pumps.Go(func() {
		copyToPage(ctx, page, transport, maxLineBytes)
		done <- struct{}{}
	})

	select {
	case <-ctx.Done():
	case <-done:
	}
	cancel()
	_ = transport.Close()
	_ = page.Close()
	pumps.Wait()
}
