package frostui

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
)

// paletteOverEditor draws a shell around build with a table whose Editing
// asks the editor's element, kept in h, or nil without one.
func paletteOverEditor(s *Shell, h *ui.Element, build func() ui.Element) *ui.Tester {
	table := NewCommandTable()
	if h != nil {
		table.Editing = func() bool { return h.FocusWithin() }
	}
	return ui.NewTester(func() {
		s.View(Frame{Table: table, Content: func() {
			e := build().Style(style.Height(200)).AutoFocus()
			if h != nil {
				e.Ref(h)
			}
		}})
	}, 1000, 700)
}

func TestCtrlKYieldsToTheRichTextEditor(t *testing.T) {
	for _, named := range []bool{true, false} {
		var s Shell
		var h ui.Element
		handle := &h
		if !named {
			handle = nil
		}
		linked := 0
		doc := richtext.NewDocument(richtext.NewText("Hello"))
		tt := paletteOverEditor(&s, handle, func() ui.Element {
			return richtext.Editor(doc, richtext.EditorOptions{OnLinkCommand: func() { linked++ }})
		})
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyK)
		if s.Palette.Showing() || linked != 1 {
			t.Errorf("named %v: Ctrl K: palette %v, link command ran %d times", named, s.Palette.Showing(), linked)
		}
		tt.Key(ui.Cmd|ui.Shift, ui.KeyP)
		if !s.Palette.Showing() {
			t.Errorf("named %v: Ctrl+Shift+P did not open the palette", named)
		}
	}
}

func TestCtrlKYieldsToTheCodeEditor(t *testing.T) {
	for _, named := range []bool{true, false} {
		var s Shell
		var h ui.Element
		handle := &h
		if !named {
			handle = nil
		}
		st := &editor.State{Buffer: editor.NewBuffer("x"), Bindings: []editor.Binding{
			{Mods: ui.Cmd, Key: ui.KeyK, Command: editor.DuplicateSelection},
		}}
		tt := paletteOverEditor(&s, handle, func() ui.Element { return editor.View(st) })
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyK)
		tt.Frame()
		if s.Palette.Showing() || st.Buffer.String() == "x" {
			t.Errorf("named %v: Ctrl K: palette %v, buffer %q", named, s.Palette.Showing(), st.Buffer.String())
		}
		tt.Key(ui.Cmd|ui.Shift, ui.KeyP)
		if !s.Palette.Showing() {
			t.Errorf("named %v: Ctrl+Shift+P did not open the palette", named)
		}
	}
}
