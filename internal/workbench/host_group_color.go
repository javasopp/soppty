package workbench

import (
	"strings"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"github.com/javasopp/soppty/internal/workbench/icons"
)

// groupColorDialogWidth holds the six presets, the pipette and the row's own
// padding in one line at the default type size.
const groupColorDialogWidth float32 = 420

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

// groupAccent is the ink a group's own colour gives its row, and the zero colour
// when it has none, which is what the theme's own text colour is.
func groupAccent(group hostGroup) gfx.Color {
	return hostAccent(group.Color)
}

// clickHostGroupColor handles the presses of the dialog: a swatch marks the
// group at once and keeps the dialog open, and Close leaves it.
func (state *State) clickHostGroupColor(id gfx.ID) {
	if id == hitGroupColorClose || id == hitGroupColorPick {
		state.modal = modalNone
		return
	}
	at, ok := id.In(hitGroupColors)
	if !ok || at < 0 || at >= len(hostColors) {
		return
	}
	state.setHostGroupColor(hostColors[at])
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
	labels := [...]string{m.ColorNone, m.ColorGreen, m.ColorYellow, m.ColorOrange, m.ColorRed, m.ColorBlue, m.ColorPurple}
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
			for at := range hostColors {
				color := hostColors[at]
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
