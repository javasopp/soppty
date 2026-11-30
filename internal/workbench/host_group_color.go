package workbench

import (
	"math"
	"strings"

	"github.com/javasopp/soppty/internal/i18n"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"github.com/javasopp/soppty/internal/workbench/icons"
)

// groupColorDialogWidth holds the ten hues, the pipette and the row's own padding
// in one line at the default type size.
const groupColorDialogWidth float32 = 540

// hostGroupColors is the palette a group is marked with: ten hues that stay apart
// from each other and hold up on the dark and the light theme. The first entry
// clears the mark. Groups get more hues than a host does because a list of hosts
// is divided into more categories than one connection is.
var hostGroupColors = [...]string{
	"",
	"#3b82f6", // blue
	"#06b6d4", // teal
	"#10b981", // green
	"#f59e0b", // yellow
	"#f97316", // orange
	"#ef4444", // red
	"#ec4899", // pink
	"#8b5cf6", // purple
	"#6366f1", // indigo
	"#64748b", // slate
}

// groupColorLabels names the palette for a screen reader and a tooltip, in the
// same order as hostGroupColors.
func groupColorLabels(m i18n.Messages) [len(hostGroupColors)]string {
	return [len(hostGroupColors)]string{
		m.ColorNone, m.ColorBlue, m.ColorTeal, m.ColorGreen, m.ColorYellow, m.ColorOrange,
		m.ColorRed, m.ColorPink, m.ColorPurple, m.ColorIndigo, m.ColorSlate,
	}
}

// groupColorRowHeight is the row the swatches and the picker sit in. A dialog
// body measures its own height from its content, and a row that only fills would
// measure none.
const groupColorRowHeight float32 = 40

var (
	hostGroupColorHits = tree.Feature("host-group-color")
	hitGroupColors     = tree.Sub(hostGroupColorHits, tree.Name("swatch"))
	hitGroupColorClose = tree.ID(hostGroupColorHits, "close")
	hitGroupColorPick  = tree.ID(hostGroupColorHits, "custom")
)

// hostGroupColorState is the colour dialog: the group it marks and the colour
// the custom picker stages. A chosen swatch applies at once, so the dialog has
// no OK: it is closed when the colour is the one the user wanted.
type hostGroupColorState struct {
	path  string
	value gfx.Color
	state ui.ColorPickerState
}

// openHostGroupColor opens the dialog on the group the actions menu was opened
// from. The ungrouped bucket is not a group, so it has no colour to carry.
func (state *State) openHostGroupColor() {
	path := state.groupActions.path
	index := state.hostGroupIndex(path)
	if path == "" || index < 0 {
		return
	}
	state.groupActions.open = false
	state.groupColor.path = path
	state.groupColor.value = hostAccent(state.hostGroups[index].Color)
	state.groupColor.state = ui.ColorPickerState{}
	state.modal = modalGroupColor
}

// setHostGroupColor marks the group the dialog is on. An empty value clears the
// mark; anything that is not a colour leaves the group as it was.
func (state *State) setHostGroupColor(value string) {
	index := state.hostGroupIndex(state.groupColor.path)
	if index < 0 {
		return
	}
	color, ok := normalizeHostColor(value)
	if !ok {
		return
	}
	state.hostGroups[index].Color = color
	state.groupColor.value = hostAccent(color)
	state.hostGroupDataChanged()
	state.save()
}

// groupAccentMinContrast is the WCAG contrast a group's name has to keep
// against the ground it is painted on. The name is small semibold text, so it
// needs the body-text ratio rather than the 3:1 a large heading may use.
const groupAccentMinContrast = 4.5

// groupAccent is the ink a group's own colour gives its row, and the zero colour
// when it has none, which is what the theme's own text colour is. A colour the
// current ground would swallow is moved toward white or black until it reads;
// the group keeps the colour the user chose in its swatches and in the dialog.
func groupAccent(group hostGroup, ground gfx.Color) gfx.Color {
	return readableGroupAccent(hostAccent(group.Color), ground)
}

// readableGroupAccent returns accent unchanged when it already stands out from
// ground, and otherwise a shade of it with at least groupAccentMinContrast.
// Colours are lifted toward white on a dark ground and pushed toward black on a
// light one, so a custom pure black or a bright yellow still reads. The work is
// done in linear light, where a luminance mix is also a colour mix.
func readableGroupAccent(accent, ground gfx.Color) gfx.Color {
	if accent.Alpha == 0 {
		return accent
	}
	groundL := colorLuminance(ground)
	accentL := colorLuminance(accent)
	if colorContrast(accentL, groundL) >= groupAccentMinContrast {
		return accent
	}
	// A little margin keeps rounding from landing on 4.49.
	const target = groupAccentMinContrast * 1.02
	lighten := groundL < 0.5
	var want float64
	if lighten {
		want = target*(groundL+0.05) - 0.05
	} else {
		want = (groundL+0.05)/target - 0.05
	}
	if want < 0.0001 {
		want = 0.0001
	}
	if want > 0.9999 {
		want = 0.9999
	}

	red, green, blue := srgbToLinear(accent.Red), srgbToLinear(accent.Green), srgbToLinear(accent.Blue)
	current := 0.2126*red + 0.7152*green + 0.0722*blue
	if lighten {
		if 1-current < 1e-9 {
			return accent
		}
		mix := (want - current) / (1 - current)
		mix = clampFloat64(mix, 0, 1)
		red += (1 - red) * mix
		green += (1 - green) * mix
		blue += (1 - blue) * mix
	} else {
		if current < 1e-9 {
			return accent
		}
		mix := want / current
		mix = clampFloat64(mix, 0, 1)
		red *= mix
		green *= mix
		blue *= mix
	}
	return gfx.Color{
		Red:   linearToSRGB(red),
		Green: linearToSRGB(green),
		Blue:  linearToSRGB(blue),
		Alpha: accent.Alpha,
	}
}

func clampFloat64(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func srgbToLinear(value float32) float64 {
	v := float64(value)
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func linearToSRGB(value float64) float32 {
	if value <= 0.0031308 {
		return float32(12.92 * value)
	}
	return float32(1.055*math.Pow(value, 1/2.4) - 0.055)
}

// colorLuminance is the WCAG 2 relative luminance of an sRGB colour.
func colorLuminance(color gfx.Color) float64 {
	return 0.2126*srgbToLinear(color.Red) + 0.7152*srgbToLinear(color.Green) + 0.0722*srgbToLinear(color.Blue)
}

func colorContrast(a, b float64) float64 {
	if a < b {
		a, b = b, a
	}
	return (a + 0.05) / (b + 0.05)
}

// groupFolderKey names one tinted folder: the two shapes, and the colour they are
// drawn in. A paint reuses the copy a previous frame made, so a list of coloured
// groups costs one icon per hue rather than one per row per frame.
type groupFolderKey struct {
	open   bool
	accent gfx.Color
}

var groupFolderIcons = map[groupFolderKey]gfx.Icon{}

// groupFolderIconCacheLimit bounds the tinted copies. A colour chosen with the
// pipette is arbitrary, so an unbounded map would keep one bitmap per colour the
// user ever tried; the icons are cheap to rebuild, and a paint never needs more
// than a screenful.
const groupFolderIconCacheLimit = 64

// groupFolder is the mark before a group's name: the packaged folder when the
// group has no colour of its own, and a copy of the same shape drawn in its
// colour when it has. The solid folders carry their tone in the artwork, so the
// tint has to be written into the layers; an icon's own colour would be ignored.
func groupFolder(open bool, accent gfx.Color) gfx.Icon {
	icon := lucideIcons[iconFolderSolid]
	if open {
		icon = lucideIcons[iconFolderSolidOpen]
	}
	if accent.Alpha == 0 {
		return icon
	}
	key := groupFolderKey{open: open, accent: accent}
	if tinted, ok := groupFolderIcons[key]; ok {
		return tinted
	}
	layers := make([]gfx.IconLayer, len(icon.Layers))
	copy(layers, icon.Layers)
	for at := range layers {
		if layers[at].Fill.Alpha > 0 {
			layers[at].Fill = accent
		}
	}
	icon.Layers = layers
	if len(groupFolderIcons) >= groupFolderIconCacheLimit {
		clear(groupFolderIcons)
	}
	groupFolderIcons[key] = icon
	return icon
}

// clickHostGroupColor handles the presses of the dialog: a swatch marks the
// group at once and keeps the dialog open, and Close leaves it.
func (state *State) clickHostGroupColor(id gfx.ID) {
	if id == hitGroupColorClose || id == hitGroupColorPick {
		state.modal = modalNone
		return
	}
	at, ok := id.In(hitGroupColors)
	if !ok || at < 0 || at >= len(hostGroupColors) {
		return
	}
	state.setHostGroupColor(hostGroupColors[at])
}

// declareHostGroupColor declares the colour dialog: the palette a group may be
// marked with, and the picker for a colour of the user's own.
func (state *State) declareHostGroupColor(c ui.C) {
	if state.modal != modalGroupColor {
		return
	}
	index := state.hostGroupIndex(state.groupColor.path)
	if index < 0 {
		state.modal = modalNone
		return
	}
	m := state.messages
	group := state.hostGroups[index]
	labels := groupColorLabels(m)
	dialog := ui.Dialog(c, ui.DialogSpec{
		Title:       m.HostGroupActions.Color,
		Description: m.HostGroupActions.ColorDescription,
		Width:       groupColorDialogWidth,
		Layer:       dialogLayer,
		Scope:       dialogScope,
		DismissID:   hitGroupColorClose,
		CloseID:     hitGroupColorClose,
	})
	dialog.Body(func() {
		ui.Row(c).FillWidth().Height(groupColorRowHeight).Items(ui.Center).Gap(4).Children(func() {
			for at := range hostGroupColors {
				color := hostGroupColors[at]
				ui.ColorSwatch(c, hostAccent(color), strings.EqualFold(group.Color, color), labels[at]).
					Hit(hitGroupColors.At(at), labels[at]).Size(34, 34)
			}
			ui.Spacer(c).Grow(1)
			picker := ui.ColorPicker(c, &state.groupColor.state, &state.groupColor.value, m.FieldColor).
				RoundTrigger().TriggerIcon(&icons.Pipette).NoColor(group.Color == "").
				PanelLabels(components.ColorPickerLabels{
					Color: m.ColorPickerChoose, Saturation: m.ColorPickerSV, Hue: m.ColorPickerHue,
					Hex: m.FieldColorCustom, Clear: m.ColorPickerClear, Cancel: m.Cancel, Apply: m.ColorPickerApply,
				})
			_ = picker
			if state.groupColor.state.Applied() && state.groupColor.value.Alpha > 0 {
				var buf [9]byte
				hex := string(components.ColorPickerValue{}.WithColor(state.groupColor.value).AppendHex(buf[:0], false))
				c.After(func() { state.setHostGroupColor(hex) })
			}
		})
	})
	dialog.Footer(func() {
		if ui.Button(c, m.LabelWindowClose).Secondary().Shrink(0).AutoFocus().Clicked() {
			c.After(func() { state.clickHostGroupColor(hitGroupColorClose) })
		}
	})
	if dialog.Dismissed() {
		state.clickHostGroupColor(hitGroupColorClose)
	}
}
