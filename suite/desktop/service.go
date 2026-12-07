package desktop

import (
	"context"
	"errors"
	"fmt"
	"math"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Keep the bindable methods separate from the Go-only desktop API.
type pageDesktop struct{ desktop *Desktop }

type pageChrome struct {
	Platform    string       `json:"platform"`
	Layout      buttonLayout `json:"layout"`
	Maximized   bool         `json:"maximized"`
	DoubleClick *string      `json:"doubleClick"`
	WindowMenu  bool         `json:"windowMenu"`
	Accent      string       `json:"accent,omitempty"`
	Scheme      string       `json:"scheme,omitempty"`
}

type buttonLayout struct {
	Left  []string `json:"left"`
	Right []string `json:"right"`
}

type windowCommand struct {
	Kind string  `json:"kind"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
}

type popupRequest struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Items []struct {
		ID       string `json:"id"`
		Label    string `json:"label"`
		Disabled bool   `json:"disabled"`
	} `json:"items"`
}

type fileRequest struct {
	Title     string `json:"title"`
	Directory string `json:"directory"`
	Filename  string `json:"filename"`
}

type dialogRequest struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	ConfirmLabel string `json:"confirmLabel"`
	CancelLabel  string `json:"cancelLabel"`
}

type dialogAnswer string

const (
	affirm dialogAnswer = "affirm"
	cancel dialogAnswer = "cancel"
)

func (s *pageDesktop) owner(ctx context.Context) (application.Window, context.Context, error) {
	window, _ := ctx.Value(application.WindowKey).(application.Window)
	lifetime, ok := s.desktop.AwaitWindowContext(ctx, window)
	if !ok {
		return nil, nil, errors.New("desktop call requires an open role window")
	}
	return window, lifetime, nil
}

func (s *pageDesktop) Chrome(ctx context.Context) (pageChrome, error) {
	window, _, err := s.owner(ctx)
	if err != nil {
		return pageChrome{}, err
	}
	chrome := pageChrome{Platform: runtime.GOOS, Layout: buttonLayout{[]string{}, []string{}}}
	if chrome.Platform == "darwin" {
		chrome.Platform = "macos"
	}
	s.desktop.invoke(func() { chrome.Maximized = window.IsMaximised() })
	if s.desktop.options.CSD && nativePolicyProven {
		layout, click := decorationSettings()
		chrome.Layout.Left, chrome.Layout.Right = buttonsFromLayout(layout)
		if action := doubleClickSetting(click); action != "none" {
			chrome.DoubleClick = &action
		}
		chrome.WindowMenu = true
	}
	accent, scheme := portalAppearance(ctx)
	chrome.Accent = accent
	switch scheme {
	case 1:
		chrome.Scheme = "dark"
	case 2:
		chrome.Scheme = "light"
	}
	return chrome, nil
}

func (s *pageDesktop) Window(ctx context.Context, command windowCommand) error {
	window, lifetime, err := s.owner(ctx)
	if err != nil {
		return err
	}
	switch command.Kind {
	case "minimize":
		window.Minimise()
	case "toggleMaximize":
		s.desktop.invoke(window.ToggleMaximise)
	case "close":
		window.Close()
	case "windowMenu":
		if err := checkPoint(command.X, command.Y); err != nil {
			return err
		}
		if lifetime.Err() == nil && s.desktop.options.CSD {
			windowMenu(window)
		}
	default:
		return fmt.Errorf("unknown desktop window command %q", command.Kind)
	}
	return nil
}

func checkPoint(x, y float64) error {
	if x < 0 || y < 0 || x > math.MaxInt32 || y > math.MaxInt32 {
		return errors.New("desktop menu point is outside the viewport coordinate range")
	}
	return nil
}

func (s *pageDesktop) PopupMenu(ctx context.Context, request popupRequest) (*string, error) {
	window, lifetime, err := s.owner(ctx)
	if err != nil {
		return nil, err
	}
	if err := checkPoint(request.X, request.Y); err != nil {
		return nil, err
	}
	entries := make([]menuEntry, 0, len(request.Items))
	ids := make(map[string]bool, len(request.Items))
	for _, item := range request.Items {
		if item.ID == "" || ids[item.ID] || strings.ContainsAny(item.ID+item.Label, "\x00") {
			return nil, errors.New("desktop menu requires unique, nonempty IDs and NUL-free labels and IDs")
		}
		ids[item.ID] = true
		entries = append(entries, menuEntry{id: item.ID, label: item.Label, disabled: item.Disabled})
	}
	ctx, stop := withWindowLifetime(ctx, lifetime)
	defer stop()
	answer, err := popupMenu(ctx, window, entries, int(request.X), int(request.Y), nil)
	return pickedPath(answer, err)
}

func withWindowLifetime(ctx, lifetime context.Context) (context.Context, func()) {
	ctx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(lifetime, cancel)
	return ctx, func() { stop(); cancel() }
}

func pickedPath(value string, err error) (*string, error) {
	if value == "" || err != nil {
		return nil, err
	}
	return &value, nil
}

func (s *pageDesktop) Print(ctx context.Context) (bool, error) {
	_, _, err := s.owner(ctx)
	return false, err
}

func (s *pageDesktop) OpenFile(ctx context.Context, request fileRequest) (*string, error) {
	window, _, err := s.owner(ctx)
	if err != nil {
		return nil, err
	}
	dialog := s.desktop.app.Dialog.OpenFile().AttachToWindow(window).
		SetTitle(request.Title).SetDirectory(request.Directory)
	return pickedPath(dialog.PromptForSingleSelection())
}

func (s *pageDesktop) SaveFile(ctx context.Context, request fileRequest) (*string, error) {
	window, _, err := s.owner(ctx)
	if err != nil {
		return nil, err
	}
	dialog := s.desktop.app.Dialog.SaveFile()
	dialog.SetOptions(&application.SaveFileDialogOptions{
		Title: request.Title, Directory: request.Directory, Filename: request.Filename,
		CanCreateDirectories: true, Window: window,
	})
	return pickedPath(dialog.PromptForSingleSelection())
}

func (s *pageDesktop) Ask(ctx context.Context, request dialogRequest) (dialogAnswer, error) {
	return s.confirm(ctx, request, false)
}

func (s *pageDesktop) Warn(ctx context.Context, request dialogRequest) (dialogAnswer, error) {
	return s.confirm(ctx, request, true)
}

func (s *pageDesktop) confirm(ctx context.Context, request dialogRequest, warning bool) (dialogAnswer, error) {
	window, lifetime, err := s.owner(ctx)
	if err != nil {
		return cancel, err
	}
	if strings.ContainsRune(request.Title+request.Description+request.ConfirmLabel+request.CancelLabel, 0) {
		return cancel, errors.New("desktop dialog text must not contain NUL")
	}
	if request.ConfirmLabel == "" {
		request.ConfirmLabel = "OK"
	}
	if request.CancelLabel == "" {
		request.CancelLabel = "Cancel"
	}
	ctx, stop := withWindowLifetime(ctx, lifetime)
	defer stop()
	return confirmNative(ctx, window, request, warning)
}
