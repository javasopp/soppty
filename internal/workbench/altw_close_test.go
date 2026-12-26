package workbench

import (
	"path/filepath"
	"testing"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/keymap"
)

// A user upgrading from a build before Alt+W had a saved table that recorded
// only the old primary-only Close Tab binding. Defaults are filled only for
// actions a file does not mention, so that old table looked user-chosen and
// never got Alt+W: in a terminal, where Ctrl+W belongs to the shell, there was
// no close key at all. Starting the new build must add it once.
func TestAltWIsAddedToTablesSavedBeforeItExisted(t *testing.T) {
	options := freshOptions(t)
	options.StatePath = filepath.Join(filepath.Dir(options.KnownHostsPath), "config.db")
	primary := keymap.Primary
	saveReleaseState(t, options.StatePath, savedState{
		HostCatalogVersion:         hostCatalogSchemaVersion,
		ShortcutVersion:            shortcutSchemaVersion,
		ShortcutDefaultsGeneration: 1,
		Shortcuts: []savedShortcut{
			{Action: shortcutCloseTab.String(), Key: "w", Modifiers: uint8(primary)},
		},
	})

	state := newTestState(t, options)
	alt := keymap.Chord{Modifiers: gfx.ModifierAlt, Char: 'w'}
	if got := state.shortcuts.actionFor(alt); got != shortcutCloseTab {
		t.Fatalf("Alt+W action = %v, want close tab (bindings %v)", got, state.shortcuts.bindings(shortcutCloseTab))
	}
	if got := state.shortcuts.chords.Chord(shortcutCloseTab); got != (keymap.Chord{Modifiers: primary, Char: 'w'}) {
		t.Fatalf("primary close chord = %s, want the unchanged primary", chordLabel(got))
	}

	// Once reconciled, a user who removes Alt+W afterwards keeps it removed on
	// every later start.
	if !state.shortcuts.removeBinding(shortcutCloseTab, alt) {
		t.Fatal("Alt+W was not present to remove")
	}
	state.save()
	restarted := newTestState(t, options)
	if got := restarted.shortcuts.actionFor(alt); got != shortcutNone {
		t.Fatalf("Alt+W came back after the user removed it: %v", got)
	}
}

func TestAltWMigrationLeavesACustomCloseChordAlone(t *testing.T) {
	options := freshOptions(t)
	options.StatePath = filepath.Join(filepath.Dir(options.KnownHostsPath), "config.db")
	custom := keymap.Chord{Modifiers: keymap.Primary | gfx.ModifierShift, Char: 'w'}
	saveReleaseState(t, options.StatePath, savedState{
		HostCatalogVersion:         hostCatalogSchemaVersion,
		ShortcutVersion:            shortcutSchemaVersion,
		ShortcutDefaultsGeneration: 1,
		Shortcuts: []savedShortcut{
			{Action: shortcutCloseTab.String(), Key: "w", Modifiers: uint8(custom.Modifiers)},
		},
	})

	state := newTestState(t, options)
	bindings := state.shortcuts.bindings(shortcutCloseTab)
	if len(bindings) != 1 || bindings[0] != custom {
		t.Fatalf("a custom close chord was changed: %v, want only %s", bindings, chordLabel(custom))
	}
	if got := state.shortcuts.actionFor(keymap.Chord{Modifiers: gfx.ModifierAlt, Char: 'w'}); got != shortcutNone {
		t.Fatalf("Alt+W was added on top of a custom close chord: %v", got)
	}
}

// With the legacy table restored, Alt+W in a running terminal must reach the
// close flow instead of being forwarded to the shell as a meta key.
func TestAltWClosesTheRunningTerminalAfterLegacyMigration(t *testing.T) {
	state, _, _, shell := liveSession(t)
	state.shortcuts = restoreShortcuts([]savedShortcut{{
		Action: shortcutCloseTab.String(), Key: "w", Modifiers: uint8(keymap.Primary),
	}})
	state.shortcuts.migrateChangedDefaults(func(chord keymap.Chord) bool { return state.snippetNamed(chord) != "" })

	target := terminalTestHit(state, &state.sessions[0])
	shell.input = nil
	result := state.Shortcut(gfx.KeyEvent{Target: target, Text: "w", Modifiers: gfx.ModifierAlt})
	if !result.Handled || state.modal != modalCloseTabs {
		t.Fatalf("Alt+W in terminal: handled=%v repaint=%v modal=%v sessions=%d", result.Handled, result.Repaint, state.modal, len(state.sessions))
	}
	if len(shell.input) != 0 {
		t.Fatalf("Alt+W leaked into the shell: %q", shell.input)
	}
}
