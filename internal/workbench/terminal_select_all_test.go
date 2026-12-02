package workbench

import (
	"strings"
	"testing"

	"github.com/vivaui/viva/gfx"
)

func TestControlASelectsTheWholeTerminalBuffer(t *testing.T) {
	state, session, _ := selectionState()
	session.term.write([]byte("first line\r\nsecond line\r\n"))
	hit := terminalTestHit(state, session)
	result := state.terminalKey(session, gfx.KeyEvent{
		Target: hit, Modifiers: gfx.ModifierControl, Text: "a",
	})
	if !result.Handled || !result.Repaint {
		t.Fatalf("Ctrl+A = %+v, want a handled repaint", result)
	}
	if !session.term.selection.selected {
		t.Fatal("Ctrl+A selected nothing")
	}
	text := session.term.selection.text(session.term.screen)
	if !strings.Contains(text, "first line") || !strings.Contains(text, "second line") {
		t.Fatalf("selected text = %q", text)
	}
}
