package frostui

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
)

// TODO(mygo 1.0): ui.Handle is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)
// paletteOverEditor draws a shell around build with a table whose Editing
// is the handle bound to the editor, or nil without one.
func paletteOverEditor(s *Shell, h *ui.Handle, build func() ui.Element) *ui.Tester {
	table := NewCommandTable()
	if h != nil {
		table.Editing = func() bool {
			c := ui.Current()
			// TODO(mygo 1.0): c.FocusWithin(h) is gone: el.FocusWithin() in a binding, on the ui.Element itself
			return c.FocusWithin(*h)
		}
	}
	return ui.NewTester(func() {
		s.View(Frame{Table: table, Content: func() {
			e := build().Height(200).AutoFocus()
			if h != nil {
				// TODO(mygo 1.0): Bind reads ui.Current() itself in 1.0, where this call gave it a context taken elsewhere: call it while that window's view, handlers or effects run, or keep the context in a parameter of another type
				e.Bind()
			}
		}})
	}, 1000, 700)
}

func TestCtrlKYieldsToTheRichTextEditor(t *testing.T) {
	for _, named := range []bool{true, false} {
		var s Shell
		// TODO(mygo 1.0): ui.Handle is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)
		var h ui.Handle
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
		if s.Palette.Open || linked != 1 {
			t.Errorf("named %v: Ctrl K: palette %v, link command ran %d times", named, s.Palette.Open, linked)
		}
		tt.Key(ui.Cmd|ui.Shift, ui.KeyP)
		if !s.Palette.Open {
			t.Errorf("named %v: Ctrl+Shift+P did not open the palette", named)
		}
	}
}

func TestCtrlKYieldsToTheCodeEditor(t *testing.T) {
	for _, named := range []bool{true, false} {
		var s Shell
		// TODO(mygo 1.0): ui.Handle is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)
		var h ui.Handle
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
		if s.Palette.Open || st.Buffer.String() == "x" {
			t.Errorf("named %v: Ctrl K: palette %v, buffer %q", named, s.Palette.Open, st.Buffer.String())
		}
		tt.Key(ui.Cmd|ui.Shift, ui.KeyP)
		if !s.Palette.Open {
			t.Errorf("named %v: Ctrl+Shift+P did not open the palette", named)
		}
	}
}
