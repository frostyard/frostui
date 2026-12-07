//go:build !linux

package desktop

func (*Desktop) startSystemQuitMonitor() {}
