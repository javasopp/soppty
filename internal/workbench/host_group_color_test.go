package workbench

import (
	"math"
	"testing"

	"github.com/vivaui/viva/gfx"
)

// A group's colour is the group's own: it survives the tree being rebuilt from
// the hosts, and it is saved with the group like its pin and its order.
func TestAHostGroupKeepsItsColour(t *testing.T) {
	_, options := newWorld(t)
	state := newTestState(t, options)
	state.hostGroups = append(state.hostGroups, hostGroup{Name: "Prod", Expanded: true, Explicit: true})
	state.refreshHostGroups()

	state.openHostGroupActions("Prod", gfx.Point{})
	state.chooseHostGroupAction(hitGroupColor)
	if state.modal != modalGroupColor {
		t.Fatalf("the colour action opened modal %v", state.modal)
	}
	state.setHostGroupColor("#EF4444")

	index := state.hostGroupIndex("Prod")
	if index < 0 || state.hostGroups[index].Color != "#ef4444" {
		t.Fatalf("colour = %q", state.hostGroups[index].Color)
	}
	if state.modal != modalGroupColor {
		t.Fatal("picking a colour closed the dialog the user is choosing in")
	}

	// The tree is rebuilt from the hosts on every change; the colour is not part
	// of that derivation and must not fall out of it.
	state.refreshHostGroups()
	if got := state.hostGroups[state.hostGroupIndex("Prod")].Color; got != "#ef4444" {
		t.Fatalf("colour after a rebuild = %q", got)
	}

	restarted := newTestState(t, options)
	if got := restarted.hostGroups[restarted.hostGroupIndex("Prod")].Color; got != "#ef4444" {
		t.Fatalf("colour after a restart = %q", got)
	}
}

// Clearing the colour is a choice of its own, and it is saved as one.
func TestAGroupsColourCanBeCleared(t *testing.T) {
	_, options := newWorld(t)
	state := newTestState(t, options)
	state.hostGroups = append(state.hostGroups, hostGroup{Name: "Prod", Expanded: true, Explicit: true, Color: "#3b82f6"})
	state.save()

	state.groupColor.path = "Prod"
	state.setHostGroupColor("")
	if got := state.hostGroups[state.hostGroupIndex("Prod")].Color; got != "" {
		t.Fatalf("colour after clearing = %q", got)
	}
	if restarted := newTestState(t, options); restarted.hostGroups[restarted.hostGroupIndex("Prod")].Color != "" {
		t.Fatal("a cleared colour came back after a restart")
	}
}

// A value that is not a colour leaves the group alone rather than painting it
// with something the renderer cannot read.
func TestAHostGroupRefusesAColourItCannotRead(t *testing.T) {
	state := newTestState(t, freshOptions(t))
	state.hostGroups = append(state.hostGroups, hostGroup{Name: "Prod", Expanded: true, Explicit: true, Color: "#22c55e"})
	state.refreshHostGroups()
	state.groupColor.path = "Prod"
	state.setHostGroupColor("rebeccapurple")
	if got := state.hostGroups[state.hostGroupIndex("Prod")].Color; got != "#22c55e" {
		t.Fatalf("colour = %q", got)
	}
}

// The swatches are the way in: a press marks the group and leaves the dialog
// open, so the next colour is one more press away.
func TestASwatchMarksTheGroup(t *testing.T) {
	state := newTestState(t, testOptions(t))
	state.activeSection = sectionHosts
	path := state.hostGroups[0].Name
	state.openHostGroupActions(path, gfx.Point{X: 500, Y: 300})
	state.chooseHostGroupAction(hitGroupColor)

	var canvas gfx.Canvas
	state.Paint(&canvas, gfx.Size{Width: 1180, Height: 780})
	state.Click(hitGroupColors.At(5))
	canvas = gfx.Canvas{}
	state.Paint(&canvas, gfx.Size{Width: 1180, Height: 780})

	index := state.hostGroupIndex(path)
	if state.hostGroups[index].Color != hostGroupColors[5] {
		t.Fatalf("colour = %q, want %q", state.hostGroups[index].Color, hostGroupColors[5])
	}
	if state.modal != modalGroupColor {
		t.Fatal("a press on a swatch closed the dialog")
	}
	if _, ok := hitByID(&canvas, hitGroupColors.At(5)); !ok {
		t.Fatal("the dialog is no longer painted after a press")
	}
}

// A colour is an accent, not a promise the theme keeps: the row has to read on
// the ground it is painted on, including a custom black on the dark look and a
// bright yellow on the light one.
func TestAGroupAccentReadsOnBothLooks(t *testing.T) {
	cases := append([]string{"#000000", "#ffffff"}, hostGroupColors[1:]...)
	for _, look := range []struct {
		name   string
		ground gfx.Color
	}{
		{"dark", darkPalette.workspace},
		{"light", lightPalette.workspace},
	} {
		for _, value := range cases {
			accent := groupAccent(hostGroup{Color: value}, look.ground)
			if accent.Alpha != 1 {
				t.Fatalf("%s %s: alpha = %v, want 1", look.name, value, accent.Alpha)
			}
			if got := colorContrast(colorLuminance(accent), colorLuminance(look.ground)); got < groupAccentMinContrast-0.01 {
				t.Fatalf("%s %s: contrast = %.2f, want at least %.1f", look.name, value, got, groupAccentMinContrast)
			}
		}
	}
}

// A colour that already reads is left exactly as the user chose it.
func TestAReadableGroupAccentIsNotChanged(t *testing.T) {
	for _, test := range []struct {
		accent gfx.Color
		ground gfx.Color
	}{
		{gfx.RGB(0, 0, 0), lightPalette.workspace},
		{gfx.RGB(255, 255, 255), darkPalette.workspace},
	} {
		got := readableGroupAccent(test.accent, test.ground)
		if math.Abs(float64(got.Red-test.accent.Red)) > 1e-6 ||
			math.Abs(float64(got.Green-test.accent.Green)) > 1e-6 ||
			math.Abs(float64(got.Blue-test.accent.Blue)) > 1e-6 {
			t.Fatalf("a readable colour moved: %#v to %#v", test.accent, got)
		}
	}
}

// The tinted folder cache is a paint cache, not a record of every colour ever
// tried: the pipette can produce a new colour on every press.
func TestTheTintedFolderCacheIsBounded(t *testing.T) {
	groupFolderIcons = map[groupFolderKey]gfx.Icon{}
	t.Cleanup(func() { groupFolderIcons = map[groupFolderKey]gfx.Icon{} })
	for i := 0; i < groupFolderIconCacheLimit*3; i++ {
		groupFolder(i%2 == 0, gfx.RGB(uint8(i%256), uint8((i*7)%256), uint8((i*13)%256)))
	}
	if len(groupFolderIcons) > groupFolderIconCacheLimit {
		t.Fatalf("cache holds %d icons, want at most %d", len(groupFolderIcons), groupFolderIconCacheLimit)
	}
}

// The ungrouped bucket is where hosts without a group sit, not a group of the
// user's, so it has no colour to set.
func TestTheColourActionIsOffForTheUngroupedBucket(t *testing.T) {
	state := newTestState(t, freshOptions(t))
	state.openHostGroupActions("", gfx.Point{})
	state.chooseHostGroupAction(hitGroupColor)
	if state.modal != modalNone {
		t.Fatalf("the colour dialog opened on the ungrouped bucket: modal %v", state.modal)
	}
}
