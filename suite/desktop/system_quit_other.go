//go:build !linux

package desktop

type systemQuitStartup struct{}

func nativeSystemQuitStartup() systemQuitStartup { return systemQuitStartup{} }

func (*Desktop) startSystemQuitMonitor(systemQuitStartup) {}
