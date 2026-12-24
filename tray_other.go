//go:build !linux

package frostui

// There is no freedesktop watcher to query off Linux. On js/wasm,
// NewTray fails before a close can ask.
func trayHosted() bool { return true }
