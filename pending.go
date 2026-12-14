package frostui

// The kit's helpers whose callers are still parked behind the mygo1pending
// build tag in the stacked MyGo 1.0 port, named here so the linter does not
// report them unused. Each part drops the names it brings a caller for,
// and the last part removes this file.
var _ = []any{
	(*CommandTable).merged,
	(*CommandTable).provide,
	(*CommandTable).withdraw,
	(*Console).usePost,
	(*Panes).lastShown,
	choiceTheme,
	railLabel,
	selectedPill,
}
