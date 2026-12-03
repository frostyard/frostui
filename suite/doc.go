// Package suite is the Go side of frostyard's kit for apps on Wails v3: a
// window's desktop integration, the line bridge to a daemon, and the
// command center's job queue. It is the module
// github.com/frostyard/frostui/suite, released with the web package in
// suite/web under one tag, suite/vX.Y.Z (ADR-0015).
//
// The module imports only the standard library, Wails v3, godbus and its
// own packages. It never imports the MyGo kit at the repository root,
// workspaceui or NSGo, and none of them imports it.
//
// It exports nothing yet: the first part moves in with its own change, and
// api.txt pins every export from then on.
package suite
