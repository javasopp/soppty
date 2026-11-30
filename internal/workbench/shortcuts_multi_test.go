package workbench

import (
	"slices"
	"strings"
	"testing"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/keymap"
)

// altCopy is the second chord the multi-binding tests give Copy: what a user
// coming from a Mac reaches for on Windows.
func altCopy() keymap.Chord { return keymap.Chord{Modifiers: gfx.ModifierAlt, Char: 'c'} }

func TestAnActionRunsEveryShortcutItWasGiven(t *testing.T) {
	state := newTestState(t, freshOptions(t))
	primary := state.shortcuts.chords.Chord(shortcutCopy)
	added := altCopy()
	if conflict, ok := state.shortcuts.addBinding(shortcutCopy, added); !ok || conflict != shortcutNone {
		t.Fatalf("adding a second copy shortcut: conflict=%v ok=%v", conflict, ok)
	}
	if got, want := state.shortcuts.bindings(shortcutCopy), []keymap.Chord{primary, added}; !slices.Equal(got, want) {
		t.Fatalf("copy answers to %+v, want %+v", got, want)
	}
	for _, chord := range []keymap.Chord{primary, added} {
		if got := state.shortcuts.actionFor(chord); got != shortcutCopy {
			t.Fatalf("chord %+v runs %v, want copy", chord, got)
		}
	}
	label := state.shortcuts.labels[shortcutCopy]
	if !strings.Contains(label, chordLabel(primary)) || !strings.Contains(label, chordLabel(added)) {
		t.Fatalf("the row reads %q, want %q and %q", label, chordLabel(primary), chordLabel(added))
	}
}

func TestTheShortcutsOfAnActionSurviveARestart(t *testing.T) {
	options := freshOptions(t)
	state := newTestState(t, options)
	primary := state.shortcuts.chords.Chord(shortcutCopy)
	added := altCopy()
	state.shortcuts.addBinding(shortcutCopy, added)
	state.save()

	restored := newTestState(t, options)
	if got, want := restored.shortcuts.bindings(shortcutCopy), []keymap.Chord{primary, added}; !slices.Equal(got, want) {
		t.Fatalf("restored copy shortcuts = %+v, want %+v", got, want)
	}
	for _, chord := range []keymap.Chord{primary, added} {
		if got := restored.shortcuts.actionFor(chord); got != shortcutCopy {
			t.Fatalf("restored chord %+v runs %v, want copy", chord, got)
		}
	}
}

func TestRemovingAShortcutKeepsTheOtherAndPromotesIt(t *testing.T) {
	state := newTestState(t, freshOptions(t))
	primary := state.shortcuts.chords.Chord(shortcutCopy)
	added := altCopy()
	state.shortcuts.addBinding(shortcutCopy, added)

	if !state.shortcuts.removeBinding(shortcutCopy, primary) {
		t.Fatal("removing the primary shortcut was refused")
	}
	if got := state.shortcuts.chords.Chord(shortcutCopy); got != added {
		t.Fatalf("primary = %+v, want the one that is left %+v", got, added)
	}
	if got := state.shortcuts.actionFor(primary); got == shortcutCopy {
		t.Fatal("the removed shortcut still runs copy")
	}
	if got := state.shortcuts.actionFor(added); got != shortcutCopy {
		t.Fatalf("the remaining shortcut runs %v, want copy", got)
	}
	if got := state.shortcuts.labels[shortcutCopy]; strings.Contains(got, chordLabel(primary)) || !strings.Contains(got, chordLabel(added)) {
		t.Fatalf("the row reads %q, want only %q", got, chordLabel(added))
	}
}

func TestAddingAShortcutAnotherActionOwnsIsRefused(t *testing.T) {
	state := newTestState(t, freshOptions(t))
	taken := state.shortcuts.chords.Chord(shortcutFind)
	conflict, ok := state.shortcuts.addBinding(shortcutCopy, taken)
	if ok || conflict != shortcutFind {
		t.Fatalf("adding a chord Find owns: conflict=%v ok=%v", conflict, ok)
	}
	if got := state.shortcuts.bindings(shortcutCopy); len(got) != 1 {
		t.Fatalf("a refused chord changed the table: copy = %+v", got)
	}
}

func TestDeletingAnActionRemovesEveryShortcutItHas(t *testing.T) {
	state := newTestState(t, freshOptions(t))
	state.shortcuts.addBinding(shortcutCopy, altCopy())
	state.openShortcutCapture(shortcutCopy)
	state.Click(hitShortcutCaptureDelete)

	if got := state.shortcuts.bindings(shortcutCopy); len(got) != 0 {
		t.Fatalf("a cleared action still answers to %+v", got)
	}
	if label := state.shortcuts.labels[shortcutCopy]; label != shortcutUnboundLabel {
		t.Fatalf("a cleared action reads %q, want %q", label, shortcutUnboundLabel)
	}
}

func TestTheDialogAddsASecondShortcutBesideTheFirst(t *testing.T) {
	options := freshOptions(t)
	state := newTestState(t, options)
	showShortcutSettings(state)
	primary := state.shortcuts.chords.Chord(shortcutCopy)

	state.Click(hitShortcutRowList.At(int(shortcutCopy - 1)))
	if state.modal != modalShortcutCapture || state.shortcutCapture != shortcutCopy {
		t.Fatalf("the copy row did not open capture: modal=%d action=%d", state.modal, state.shortcutCapture)
	}
	state.Click(hitShortcutCaptureAdd)
	if !state.shortcutCaptureAdd {
		t.Fatal("Add shortcut did not ask for the key to add")
	}
	added := altCopy()
	result := state.Key(gfx.KeyEvent{Modifiers: added.Modifiers, Text: string([]byte{added.Char})})
	if !result.Handled || state.modal != modalNone {
		t.Fatalf("adding the chord: result=%+v modal=%d", result, state.modal)
	}
	if got, want := state.shortcuts.bindings(shortcutCopy), []keymap.Chord{primary, added}; !slices.Equal(got, want) {
		t.Fatalf("copy answers to %+v, want %+v", got, want)
	}

	restored := newTestState(t, options)
	if got := restored.shortcuts.actionFor(added); got != shortcutCopy {
		t.Fatalf("the added shortcut runs %v after a restart, want copy", got)
	}
	if got := restored.shortcuts.actionFor(primary); got != shortcutCopy {
		t.Fatalf("the original shortcut runs %v after a restart, want copy", got)
	}
}

func TestTheDialogRemovesOneShortcutOfAnAction(t *testing.T) {
	state := newTestState(t, freshOptions(t))
	primary := state.shortcuts.chords.Chord(shortcutCopy)
	state.shortcuts.addBinding(shortcutCopy, altCopy())
	state.openShortcutCapture(shortcutCopy)

	state.Click(hitShortcutBindingRemoveList.At(1))
	if state.modal != modalShortcutCapture {
		t.Fatalf("removing a chord closed the dialog: modal=%d", state.modal)
	}
	if got := state.shortcuts.bindings(shortcutCopy); len(got) != 1 || got[0] != primary {
		t.Fatalf("copy answers to %+v, want only %+v", got, primary)
	}
}

func TestCapturingWithoutAddStillReplacesTheShortcuts(t *testing.T) {
	state := newTestState(t, freshOptions(t))
	state.shortcuts.addBinding(shortcutCopy, altCopy())
	state.openShortcutCapture(shortcutCopy)

	custom := keymap.Chord{Modifiers: keymap.Primary | gfx.ModifierAlt, Char: 'y'}
	state.Key(gfx.KeyEvent{Modifiers: custom.Modifiers, Text: string([]byte{custom.Char})})
	if got := state.shortcuts.bindings(shortcutCopy); len(got) != 1 || got[0] != custom {
		t.Fatalf("a capture without Add left %+v, want only %+v", got, custom)
	}
}
