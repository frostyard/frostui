// Package desktop builds a Wails application and manages its windows by role.
package desktop

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Options supplies the application identity, assets and desktop choices.
type Options struct {
	ID          string
	Name        string
	Description string
	Assets      application.AssetOptions
	CSD         bool
	// DevelopmentURL replaces the built-in asset URL in a development build.
	DevelopmentURL string
	WebKit         WebKitWorkarounds
	// AdditionalCSP is enforced alongside the app-source CSP.
	AdditionalCSP string
	// AppRoutes mounts policy-bearing routes on the Wails asset server.
	AppRoutes []AppRoute
	// OpenSchemes adds schemes to the system opener's default allow-list.
	OpenSchemes []string
	// SinkObserver lets tests read accepted connections before the sink closes
	// them. Calls may run concurrently. Each call should return after reading
	// the bytes it needs. Shutdown closes the connections and waits for calls
	// to return. Development URL mode opens no sink.
	SinkObserver func(io.Reader)
	// WindowStatePath is the caller-chosen path for the role with KeepSize.
	WindowStatePath string
	Roles           []Role
	// OnSecondLaunch receives Wails' complete argument list for each subsequent launch.
	OnSecondLaunch func([]string)

	// QuitParticipants is reserved; a role opts into page negotiation with MayRefuseClose.
	QuitParticipants map[string]func(context.Context) bool
	// QuitTimeout bounds close negotiation. Nonpositive values use ten seconds.
	QuitTimeout   time.Duration
	Tray          TrayCallbacks
	Notifications NotificationCallbacks
	// LaunchIDs lists exact Linux desktop entry IDs, including ".desktop".
	LaunchIDs []string
	// Scheme is the app's initial override: "light", "dark", or "" for the desktop's.
	Scheme string
}

// WebKitWorkarounds enables selected WebKitGTK CPU rendering paths on Linux.
type WebKitWorkarounds struct {
	DisableDMABUFRenderer  bool
	EnableSKIACPURendering bool
}

// TrayCallbacks supplies the app's tray menu, count and click handling.
type TrayCallbacks struct {
	// Icon is the app's PNG tray icon. Without an icon there is no tray.
	Icon  []byte
	Menu  func() *application.Menu
	Count func() int
	Click func()
}

// NotificationCallbacks supplies the app's notification identity and click handling.
type NotificationCallbacks struct {
	AppID func(id string) string
	Click func(appID, id string)
}

// Role defines a kind of window.
type Role struct {
	Name      string
	Title     string
	Width     int
	Height    int
	MinWidth  int
	MinHeight int
	Many      bool
	// Path selects an app-relative page. An empty Path uses the asset root
	// or the exact development URL.
	Path string
	// ClosesWith names the owner role. All open instances of this role
	// receive a dependent close when a window of the owner role closes.
	ClosesWith string
	// KeepSize selects the one singleton role whose size is saved at
	// Options.WindowStatePath. Other platforms also save maximized state.
	KeepSize bool
	// FileDrop opts the role into native file drops.
	FileDrop bool
	// CloseToTray hides the role window instead of closing it when its tray is hosted.
	CloseToTray bool
	// MayRefuseClose lets the role's page decide whether it can close.
	MayRefuseClose bool
}

type roleConfig struct {
	Role
	page string
}

// windowMutex lets the lock fixtures synchronize a blocked acquisition
// while retaining the same mutex used by real window work.
type windowMutex struct {
	sync.Mutex
	beforeLock func()
}

func (m *windowMutex) Lock() {
	if m.beforeLock != nil {
		m.beforeLock()
	}
	m.Mutex.Lock()
}

// Desktop owns the role windows of one Wails application.
type Desktop struct {
	app        *application.App
	options    Options
	roles      map[string]roleConfig
	keeper     *windowKeeper
	policy     windowPolicy
	attach     func(application.Window, windowPolicy)
	sink       *connectionSink
	presses    sync.Map
	lifetime   context.Context
	launchIDs  map[string]struct{}
	tray       trayPresentation
	trayHosted func() bool
	trayCount  atomic.Int64
	quit       func()
	notify     notificationSender

	mu             windowMutex
	scheme         string
	nextID         uint64
	opened         map[string]*roleWindow
	pagePolicies   map[uint]*viewPolicy
	taskbarOwner   *roleWindow
	create         func(application.WebviewWindowOptions) application.Window
	invoke         func(func())
	fitInitialSize func(int, int) (int, int)
	closeID        uint64
	closeVotes     map[*roleWindow]*closeVote
	quitRound      *quitRound
	quitCommitted  bool
	closeTimer     func(time.Duration, func()) func() bool

	systemQuitPending bool
}

// New constructs the process's Wails application. Call it before App.Run.
func New(options Options) (*Desktop, error) {
	return startDesktop(options, nativePagePlatform(), openSink, func(d *Desktop) error {
		return d.startWails(application.New)
	})
}

func startDesktop(
	options Options,
	platform pagePlatform,
	listen func(func(io.Reader)) (*connectionSink, error),
	start func(*Desktop) error,
) (*Desktop, error) {
	d, err := newDesktop(options)
	if err != nil {
		return nil, err
	}
	d.options.AppRoutes, err = prepareRoutes(options.AppRoutes, platform)
	if err != nil {
		return nil, err
	}
	if strings.ContainsAny(options.AdditionalCSP, "\r\n") {
		return nil, errors.New("additional CSP must be a valid header value")
	}
	d.policy.opener, err = newOpener(options.OpenSchemes)
	if err != nil {
		return nil, err
	}
	d.policy.appOrigin, err = url.Parse(platform.origin)
	if err != nil {
		return nil, fmt.Errorf("parse platform origin: %w", err)
	}
	d.attach = platform.attach
	if options.DevelopmentURL != "" {
		if !developmentBuild {
			return nil, errors.New("development URL requires a development build")
		}
		d.policy.devOrigin, _ = url.Parse(options.DevelopmentURL)
	} else {
		d.sink, err = listen(options.SinkObserver)
		if err != nil {
			return nil, fmt.Errorf("open desktop network sink: %w", err)
		}
		d.policy.proxy = d.sink.proxy()
	}

	started := false
	defer func() {
		if !started && d.sink != nil {
			d.sink.close()
		}
	}()
	if err := start(d); err != nil {
		return nil, err
	}
	started = true
	return d, nil
}

func (d *Desktop) startWails(newApp func(application.Options) *application.App) error {
	if application.Get() != nil {
		return errors.New("a Wails application already exists")
	}
	if runtime.GOOS == "linux" {
		if err := d.options.WebKit.apply(os.Setenv); err != nil {
			return err
		}
	}
	d.initializeWails(newApp(d.wailsConfiguration()))
	if err := installNative(d); err != nil {
		return err
	}
	d.startTray()
	d.watchWindowsChrome()
	d.notify = nativeNotifications(d)
	d.startSystemQuitMonitor()
	return nil
}

func (d *Desktop) initializeWails(app *application.App) {
	d.app = app
	d.lifetime = app.Context()
	d.quit = app.Quit
	if d.sink != nil {
		// Wails cancels this context even if App.Run fails before shutdown.
		context.AfterFunc(d.app.Context(), d.sink.close)
	}
	d.policy.opener.launch = d.app.Browser.OpenURL
	d.invoke = application.InvokeSync
	if windowsChrome {
		d.fitInitialSize = fitScreen
	}
	d.app.Window.OnCreate(d.windowCreated)
	d.create = func(options application.WebviewWindowOptions) application.Window {
		return d.app.Window.NewWithOptions(options)
	}
	if d.keeper != nil {
		d.keeper.warn = func(err error) { d.app.Logger.Warn("keeping window size", "err", err) }
		d.app.OnShutdown(d.keeper.flush)
	}
}

func (d *Desktop) wailsConfiguration() application.Options {
	options := wailsOptions(d.options)
	desktopOptions(&options, d.options, os.UserCacheDir)
	options.ShouldQuit = d.shouldQuit
	service := newPageDesktop(d)
	if d.options.CSD && nativePolicyProven {
		service.decorations = decorationSettings
	}
	options.Services = append(options.Services, application.NewServiceWithOptions(
		service, application.ServiceOptions{Name: "Desktop"},
	))
	options.Assets.Middleware = application.ChainMiddleware(
		func(next http.Handler) http.Handler {
			return d.policyMiddleware(next)
		},
		func(next http.Handler) http.Handler {
			if middleware := d.options.Assets.Middleware; middleware != nil {
				return middleware(next)
			}
			return next
		},
		func(next http.Handler) http.Handler {
			if nativePolicyProven {
				return d.browserRuntime(next)
			}
			return next
		},
	)
	if d.sink != nil {
		options.OnShutdown = d.sink.close
	}
	return options
}

// App returns the Wails application for registering app services and running it.
func (d *Desktop) App() *application.App {
	return d.app
}

func newDesktop(options Options) (*Desktop, error) {
	if options.ID == "" {
		return nil, errors.New("desktop ID is required")
	}
	base := &url.URL{Path: "/"}
	basePage := "/"
	if options.DevelopmentURL != "" {
		var err error
		base, err = url.Parse(options.DevelopmentURL)
		if err != nil {
			return nil, fmt.Errorf("parse development URL: %w", err)
		}
		if (base.Scheme != "http" && base.Scheme != "https") || base.Hostname() == "" ||
			base.User != nil || strings.Contains(options.DevelopmentURL, "\\") {
			return nil, errors.New("development URL must be an absolute HTTP or HTTPS URL")
		}
		basePage = options.DevelopmentURL
	}

	roles := make(map[string]roleConfig, len(options.Roles))
	var keptRole Role
	for _, role := range options.Roles {
		if role.Name == "" {
			return nil, errors.New("desktop role name is required")
		}
		if _, exists := roles[role.Name]; exists {
			return nil, fmt.Errorf("duplicate desktop role %q", role.Name)
		}
		if role.KeepSize {
			if role.Many || keptRole.KeepSize {
				return nil, errors.New("only one singleton desktop role may keep its size")
			}
			keptRole = role
		}
		page := basePage
		if role.Path != "" {
			var err error
			page, err = resolveRolePath(base, role.Path)
			if err != nil {
				return nil, fmt.Errorf("role %q: %w", role.Name, err)
			}
		}
		roles[role.Name] = roleConfig{Role: role, page: page}
	}
	for _, role := range options.Roles {
		if _, exists := roles[role.ClosesWith]; role.ClosesWith != "" && !exists {
			return nil, fmt.Errorf("role %q closes with unknown role %q", role.Name, role.ClosesWith)
		}
	}
	d := &Desktop{
		options: options, roles: roles, lifetime: context.Background(),
		opened: make(map[string]*roleWindow), pagePolicies: make(map[uint]*viewPolicy),
	}
	if err := validateScheme(options.Scheme); err != nil {
		return nil, err
	}
	d.scheme = options.Scheme
	if len(options.Tray.Icon) != 0 {
		if _, err := png.Decode(bytes.NewReader(options.Tray.Icon)); err != nil {
			return nil, fmt.Errorf("invalid desktop tray icon: %w", err)
		}
		d.options.Tray.Icon = slices.Clone(options.Tray.Icon)
	}
	d.launchIDs = make(map[string]struct{}, len(options.LaunchIDs))
	for _, id := range options.LaunchIDs {
		if !validLaunchID(id) {
			return nil, fmt.Errorf("invalid desktop entry ID %q", id)
		}
		d.launchIDs[id] = struct{}{}
	}
	if keptRole.KeepSize && options.WindowStatePath != "" {
		d.keeper = newWindowKeeper(options.WindowStatePath, keptRole)
		d.keeper.sizeOnly = windowsChrome
		if windowsChrome {
			d.keeper.state.Maximised = false
		}
	}
	return d, nil
}

func wailsOptions(options Options) application.Options {
	return application.Options{
		Name:        options.Name,
		Description: options.Description,
		Assets:      options.Assets,
		Linux:       application.LinuxOptions{ApplicationID: options.ID, ProgramName: options.ID},
		Windows:     application.WindowsOptions{WndClass: options.ID},
		Mac:         application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: options.ID,
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				if options.OnSecondLaunch != nil {
					options.OnSecondLaunch(data.Args)
				}
			},
		},
	}
}

func (options WebKitWorkarounds) apply(setenv func(string, string) error) error {
	for _, setting := range []struct {
		key     string
		enabled bool
	}{
		{"WEBKIT_DISABLE_DMABUF_RENDERER", options.DisableDMABUFRenderer},
		{"WEBKIT_SKIA_ENABLE_CPU_RENDERING", options.EnableSKIACPURendering},
	} {
		if setting.enabled {
			if err := setenv(setting.key, "1"); err != nil {
				return fmt.Errorf("enable WebKit workaround %s: %w", setting.key, err)
			}
		}
	}
	return nil
}
