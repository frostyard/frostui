package desktop

import "github.com/wailsapp/wails/v3/pkg/application"

// NewWailsBridgeFixture initializes the real Wails router without a native
// run loop or the desktop single-instance bus.
func NewWailsBridgeFixture(transport application.AssetServerTransport) (*Desktop, error) {
	d, err := newDesktop(Options{ID: "org.example.bridge", Roles: []Role{{Name: "editor", Many: true}}})
	if err != nil {
		return nil, err
	}
	options := d.wailsConfiguration()
	options.SingleInstance = nil
	options.Transport = transport
	d.initializeWails(application.New(options))
	return d, nil
}
