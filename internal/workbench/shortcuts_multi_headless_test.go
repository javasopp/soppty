//go:build darwin || windows || linux

package workbench

import (
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
	"github.com/vivaui/viva/keymap"
)

// The dialog shows each chord the action answers to as a pill with a round cross
// inside it, and the pill that adds one beside them: every one of them has to be
// inside the body, or a control the user needs is clipped away.
func TestHeadlessCaptureListsEveryShortcutAndTheWayToAddOne(t *testing.T) {
	state := newTestState(t, freshOptions(t))
	showShortcutSettings(state)
	primary := state.shortcuts.chords.Chord(shortcutCopy)
	state.shortcuts.addBinding(shortcutCopy, altCopy())
	state.openShortcutCapture(shortcutCopy)

	session, err := headless.Open(app.Config{
		Title: "shortcuts", Width: 1060, Height: 700,
		Paint: state.Paint, OnPointer: state.Pointer,
		OnKey: state.Key, OnShortcut: state.Shortcut, OnResize: state.Resize,
	}, nil, headless.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	var add, first, second gfx.Rect
	for _, hit := range session.Snapshot().Hits {
		switch {
		case hit.ID == hitShortcutCaptureAdd:
			add = hit.Bounds
		case hit.ID == hitShortcutBindingRemoveList.At(0):
			first = hit.Bounds
		case hit.ID == hitShortcutBindingRemoveList.At(1):
			second = hit.Bounds
		}
	}
	if add.Width == 0 || first.Width == 0 || second.Width == 0 {
		t.Fatalf("the dialog paints both crosses and Add shortcut: first=%v second=%v add=%v", first, second, add)
	}
	if !onOneLine(first, second) || second.X <= first.X {
		t.Fatalf("the two chords are not one line in order: first=%v second=%v", first, second)
	}
	if !onOneLine(add, second) || add.X <= second.X {
		t.Fatalf("Add shortcut is not on the chords' line after them: add=%v second=%v", add, second)
	}
	if err := session.Click(first.X+first.Width/2, first.Y+first.Height/2); err != nil {
		t.Fatal(err)
	}
	if got := state.shortcuts.bindings(shortcutCopy); len(got) != 1 || got[0] != altCopy() {
		t.Fatalf("pressing the cross of %+v left %+v, want only %+v", chordLabel(primary), got, chordLabel(altCopy()))
	}
	if state.modal != modalShortcutCapture {
		t.Fatalf("removing a chord closed the dialog: modal=%d", state.modal)
	}
}

// A row given more keys than fit keeps them inside the body by wrapping, and the
// dialog grows with them rather than clipping the last one.
func TestHeadlessCaptureWrapsManyShortcutsInsideTheDialog(t *testing.T) {
	state := newTestState(t, freshOptions(t))
	showShortcutSettings(state)
	state.shortcuts.setBindings(shortcutCopy, []keymap.Chord{
		{Modifiers: gfx.ModifierControl, Char: 'c'},
		{Modifiers: gfx.ModifierAlt, Char: 'c'},
		{Modifiers: gfx.ModifierShift | gfx.ModifierAlt, Char: 'c'},
		{Key: gfx.KeyF5},
		{Modifiers: gfx.ModifierControl, Key: gfx.KeyF5},
	})
	state.openShortcutCapture(shortcutCopy)

	session, err := headless.Open(app.Config{
		Title: "shortcuts", Width: 1060, Height: 700,
		Paint: state.Paint, OnPointer: state.Pointer,
		OnKey: state.Key, OnShortcut: state.Shortcut, OnResize: state.Resize,
	}, nil, headless.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	crosses := 0
	var add, first, last gfx.Rect
	for _, hit := range session.Snapshot().Hits {
		switch {
		case hit.ID == hitShortcutCaptureAdd:
			add = hit.Bounds
		case hit.ID.Scope() == hitShortcutBindingRemoveList:
			crosses++
			if crosses == 1 {
				first = hit.Bounds
			}
			if hit.Bounds.Y >= last.Y {
				last = hit.Bounds
			}
		}
	}
	if crosses != 5 {
		t.Fatalf("the dialog painted %d crosses, want 5", crosses)
	}
	if onOneLine(first, last) {
		t.Fatalf("five chords stayed on one line: first=%v last=%v", first, last)
	}
	if add.Width == 0 || !onOneLine(add, last) || add.X <= last.X {
		t.Fatalf("Add shortcut = %v, want it after the last chord %v", add, last)
	}
}

// onOneLine reports whether two controls share a line: what a pill and the cross
// inside it do, with the pill a few pixels taller.
func onOneLine(a, b gfx.Rect) bool {
	return a.Y < b.Y+b.Height && b.Y < a.Y+a.Height
}
