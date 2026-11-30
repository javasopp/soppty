//go:build windows

package workbench

import (
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
)

// The dialog is used with a mouse: a press lands on a swatch's own pixels, not
// on an identity the test made up.
func TestAPressOnASwatchPixelMarksTheGroup(t *testing.T) {
	state := newTestState(t, testOptions(t))
	state.activeSection = sectionHosts
	path := state.hostGroups[0].Name
	state.openHostGroupActions(path, gfx.Point{X: 620, Y: 300})
	state.chooseHostGroupAction(hitGroupColor)
	if state.modal != modalGroupColor {
		t.Fatalf("the dialog did not open: modal %v", state.modal)
	}
	session, err := headless.Open(app.Config{
		Title: "soppty", Width: 1180, Height: 780,
		Paint: state.Paint, OnPointer: state.Pointer,
		OnKey: state.Key, OnShortcut: state.Shortcut, OnResize: state.Resize,
	}, nil, headless.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if err := session.Frame(); err != nil {
		t.Fatal(err)
	}
	hit, ok := session.Hit(state.messages.ColorBlue)
	if !ok {
		t.Fatal("the blue swatch is not on screen")
	}
	bounds := hit.Bounds
	if err := session.Click(bounds.X+bounds.Width/2, bounds.Y+bounds.Height/2); err != nil {
		t.Fatal(err)
	}
	if err := session.Frame(); err != nil {
		t.Fatal(err)
	}
	index := state.hostGroupIndex(path)
	if state.hostGroups[index].Color != "#3b82f6" {
		t.Fatalf("colour after a real press = %q", state.hostGroups[index].Color)
	}
}
