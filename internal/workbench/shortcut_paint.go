package workbench

import (
	"fmt"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/keymap"
	"github.com/vivaui/viva/ui"
)

func (state *State) shortcutActionLabel(action shortcutAction) string {
	messages := state.messages
	switch action {
	case shortcutCommandPalette:
		return messages.ShortcutCommandPalette
	case shortcutNewWindow:
		return messages.NewWindow
	case shortcutFind:
		return messages.ShortcutFind
	case shortcutCopy:
		return messages.ShortcutCopy
	case shortcutPaste:
		return messages.ShortcutPaste
	case shortcutNewTab:
		return messages.ShortcutNewTab
	case shortcutDuplicateTab:
		return messages.MenuDuplicateTab
	case shortcutDuplicateTerminal:
		return messages.ShortcutDuplicateTerminal
	case shortcutTerminalFolder:
		return messages.ShortcutTerminalFolder
	case shortcutLocalTerminal:
		return messages.ShortcutLocalTerminal
	case shortcutCloseTab:
		return messages.ShortcutCloseTab
	case shortcutNextTab:
		return messages.ShortcutNextTab
	case shortcutPreviousTab:
		return messages.ShortcutPreviousTab
	case shortcutTabNumber:
		return messages.ShortcutTabNumber
	case shortcutPanePrevious:
		return messages.PanePrevious
	case shortcutPaneNext:
		return messages.PaneNext
	case shortcutPaneSplitHorizontal:
		return messages.PaneSplitHorizontal
	case shortcutPaneSplitVertical:
		return messages.PaneSplitVertical
	case shortcutPaneMaximize:
		return messages.PaneMaximizeToggle
	case shortcutPaneClose:
		return messages.PaneClose
	case shortcutFilesPath:
		return messages.ShortcutFilesPath
	case shortcutSFTP:
		return messages.SFTPFiles
	case shortcutAssistant:
		return messages.AIPanel.Toggle
	case shortcutHostsPanel:
		return messages.HostsPanel.Toggle
	case shortcutZoomIn:
		return messages.Tools.ZoomIn
	case shortcutZoomOut:
		return messages.Tools.ZoomOut
	case shortcutZoomReset:
		return messages.Tools.ZoomReset
	case shortcutHistory:
		return messages.History.Title
	case shortcutClearScreen:
		return messages.ShortcutClearScreen
	case shortcutCompletion:
		return messages.Completion.Open
	case shortcutSnippetPicker:
		return messages.Tools.SnippetsTitle
	case shortcutAcceptSuggestion:
		return messages.Completion.AcceptHintAction
	case shortcutSettings:
		return messages.NavSettings
	case shortcutBroadcast:
		return messages.Tools.BroadcastStart
	case shortcutBroadcastAll:
		return messages.Tools.BroadcastAllStart
	case shortcutAppLock:
		return messages.AppLock.Lock
	default:
		return ""
	}
}

func (state *State) openShortcutCapture(action shortcutAction) {
	if action <= shortcutNone || action >= shortcutActionCount {
		return
	}
	state.shortcutCapture = action
	state.shortcutCaptureAdd = false
	state.shortcutError = ""
	state.modal = modalShortcutCapture
}

func (state *State) clickShortcutCapture(id gfx.ID) {
	switch {
	case id == hitShortcutCaptureReset:
		// Reset gives back the default chord alone, which is what "defaults" means.
		state.shortcutCaptureAdd = false
		defaults := defaultShortcuts()
		state.captureShortcut(gfx.KeyEvent{}, defaults.chords.Chord(state.shortcutCapture))
	case id == hitShortcutCaptureDelete:
		state.clearShortcut(state.shortcutCapture)
	case id == hitShortcutCaptureAdd:
		state.shortcutCaptureAdd = true
		state.shortcutError = ""
	case id.Scope() == hitShortcutBindingRemoveList:
		state.removeShortcutBinding(item(id))
	case id == hitShortcutCaptureDismiss, id == hitShortcutCaptureClose, id == hitShortcutCaptureCancel:
		state.dismissShortcutCapture()
	}
}

// dismissShortcutCapture closes the dialog and forgets the action it was open on.
func (state *State) dismissShortcutCapture() {
	state.modal = modalNone
	state.shortcutCapture = shortcutNone
	state.shortcutCaptureAdd = false
	state.shortcutError = ""
}

// removeShortcutBinding takes the chord the dialog lists at index away from the
// action it is capturing for and leaves the dialog open on what is left, so a
// second chord is one more press away. Removing the last one leaves the action
// reading "—" with its row still there.
func (state *State) removeShortcutBinding(index int) {
	bindings := state.shortcuts.bindings(state.shortcutCapture)
	if index < 0 || index >= len(bindings) {
		return
	}
	if !state.shortcuts.removeBinding(state.shortcutCapture, bindings[index]) {
		return
	}
	state.shortcutError = ""
	state.save()
}

// shortcutRowHeight leaves room for each action and its chord.
const shortcutRowHeight = float32(54)

type completionKeyHelp struct {
	label, description, keys string
}

// The list navigation keys are fixed terminal behavior, shared by the page and
// its search index so each result leads to the explanation the user can see.
// The whole-line key is the configurable binding, so its row is asked for each
// time rather than written out here.
func (state *State) completionKeys() [6]completionKeyHelp {
	m := state.messages.Completion
	return [6]completionKeyHelp{
		{m.KeysAccept, "", state.acceptSuggestionKeyLabel()},
		{m.KeysAcceptWord, "", "Alt+→ / Ctrl+→"},
		{m.KeysSelect, "", "↑/↓ · PgUp/PgDn · Home/End"},
		{m.KeysInsert, m.KeysInsertDescription, "Enter"},
		{m.KeysClose, "", "Esc"},
		{m.KeysShell, m.KeysShellDescription, "Tab"},
	}
}

// acceptSuggestionKeyLabel is the keys column of the accept row: the configured
// chord, End while the default arrow keeps its alias, or a dash when the user
// removed the binding. The text is kept with the shortcut labels, so painting
// the page joins no strings.
func (state *State) acceptSuggestionKeyLabel() string { return state.shortcuts.acceptKeys }

// paintShortcutSettings is the Keyboard shortcuts category: one row per action
// with its chord on a button that opens the capture dialog. The page header
// holds the way back to the defaults.
func (state *State) paintShortcutSettings(page *settingsPage) {
	messages := state.messages
	page.rowHeight = shortcutRowHeight
	page.groups(func() {
		page.group("", func() {
			for action := shortcutAction(1); action < shortcutActionCount; action++ {
				page.actionRow(state.shortcutActionLabel(action), "", false,
					components.ButtonAction{ID: hitShortcutRowList.At(int(action - 1)), Label: state.shortcuts.labels[action], Variant: components.ButtonOutline})
			}
		})
		page.group(messages.Completion.KeysGroup, func() {
			for _, help := range state.completionKeys() {
				page.line(help.label, help.description, 180).Children(func() {
					ui.Text(page.c, help.keys).FontSize(metrics.FontSizeS).Color(state.pal.muted).LineHeight(21)
				})
			}
		})
	})
}

// The capture dialog shows each chord the action answers to as a pill with a
// round cross inside it, the shape the assistant panel gives an attachment: a
// thing a user takes away looks the same wherever it is taken away from. The
// pills wrap onto another line when the action answers to several keys.
const (
	shortcutChipHeight = float32(26)
	shortcutChipGap    = float32(8)
	// shortcutChipCross is the round cross's button, and shortcutChipInner the
	// room between it and the words before it.
	shortcutChipCross = float32(18)
	shortcutChipInner = float32(6)
	// shortcutChipLeading and shortcutChipTrailing are the pill's own padding: a
	// chord reads at its left edge, a cross keeps to its right one.
	shortcutChipLeading  = float32(13)
	shortcutChipTrailing = float32(4)
	// shortcutChipSlack is room the words keep inside their measured width, so a
	// rounded pill never crowds the last glyph.
	shortcutChipSlack = float32(2)
	// shortcutAddLeading and shortcutAddTrailing pad the pill that adds a chord,
	// which starts with a plus rather than words.
	shortcutAddLeading  = float32(9)
	shortcutAddTrailing = float32(12)

	shortcutChipTop = float32(8) // between the action's name and its pills
	// shortcutBodyEdge is the room the pills keep from the body's sides, on the
	// left where the action's name starts and on the right where the next one
	// would run into the dialog.
	shortcutBodyEdge = float32(8)
	// shortcutAddingHintHeight keeps the room the pill takes, so the dialog does
	// not change size when Add shortcut turns the pill into its own request for a
	// key.
	shortcutAddingHintHeight = shortcutChipHeight + shortcutChipGap
	shortcutErrorHeight      = float32(54)
)

// shortcutChip is one pill of the capture dialog: a chord the action answers to,
// or the one that adds another when chord is invalid. row is the line it wraps
// onto.
type shortcutChip struct {
	chord keymap.Chord
	label string
	width float32
	row   int
}

// shortcutChips lays the chords out as pills that wrap against the room the body
// gives them, the packing the assistant panel uses for its attachments. add is
// the words of the pill that gives the action one more chord, or "" for none.
func shortcutChips(canvas *gfx.Canvas, chords []keymap.Chord, width float32, add string) []shortcutChip {
	chips := make([]shortcutChip, 0, len(chords)+1)
	row, used := 0, float32(0)
	place := func(chip shortcutChip) {
		if used > 0 && used+shortcutChipGap+chip.width > width {
			row++
			used = 0
		}
		if used > 0 {
			used += shortcutChipGap
		}
		used += chip.width
		chip.row = row
		chips = append(chips, chip)
	}
	for _, chord := range chords {
		label := chordLabel(chord)
		text := canvas.TextWidthWeight(label, metrics.FontSizeS, gfx.WeightMedium)
		place(shortcutChip{
			chord: chord, label: label,
			width: shortcutChipLeading + text + shortcutChipSlack + shortcutChipInner + shortcutChipCross + shortcutChipTrailing,
		})
	}
	if add != "" {
		text := canvas.TextWidthWeight(add, metrics.FontSizeS, gfx.WeightMedium)
		place(shortcutChip{
			label: add,
			width: shortcutAddLeading + shortcutChipCross + shortcutChipInner + text + shortcutChipSlack + shortcutAddTrailing,
		})
	}
	return chips
}

// shortcutCaptureWidth is the room the capture dialog's surface takes.
const shortcutCaptureWidth = float32(480)

func (state *State) declareShortcutCaptureDialog(c ui.C) {
	messages, viewport := state.messages, dialogViewport(c)
	// The pills wrap against the room the body actually gives them. That width is
	// the dialog's, whatever its height turns out to be, so the body is measured
	// once before it is sized.
	bodyWidth := dialogContentRect(c.Canvas(), *c.Theme(), viewport, shortcutCaptureWidth, messages.ShortcutsCaptureDescription, 0).Body.Width
	add := messages.ShortcutsAdd
	if state.shortcutCaptureAdd {
		add = "" // the line that asks for a key stands in its place
	}
	// The pills wrap against the room they are given, which is the body less the
	// edge they keep on both sides.
	chips := shortcutChips(c.Canvas(), state.shortcuts.bindings(state.shortcutCapture), bodyWidth-2*shortcutBodyEdge, add)
	rows := 0
	for _, chip := range chips {
		rows = chip.row + 1
	}
	// The name of the action, its pills, the line that asks for a key and the
	// reason one was refused.
	body := float32(34)
	if rows > 0 {
		body += shortcutChipTop + float32(rows)*shortcutChipHeight + float32(rows-1)*shortcutChipGap
	}
	if state.shortcutCaptureAdd {
		body += shortcutAddingHintHeight
	}
	if state.shortcutError != "" {
		body += shortcutErrorHeight
	}
	height := dialogContentHeight(c.Canvas(), *c.Theme(), viewport, shortcutCaptureWidth, messages.ShortcutsCaptureDescription, body)
	dialog := ui.Dialog(c, ui.DialogSpec{
		Title: messages.ShortcutsCaptureTitle, Description: messages.ShortcutsCaptureDescription,
		Width: shortcutCaptureWidth, Height: height, Layer: dialogLayer,
		Scope: dialogScope, DismissID: hitShortcutCaptureDismiss, CloseID: hitShortcutCaptureClose,
	})
	dialog.Body(func() {
		ui.Column(c).Fill().PadX(4).Children(func() {
			ui.Text(c, state.shortcutActionLabel(state.shortcutCapture)).FontSize(metrics.FontSizeM).Bold().Color(state.pal.text).LineHeight(24).MarginSides(8, 0, 0, 0)
			if rows > 0 {
				ui.Column(c).Gap(shortcutChipGap).MarginSides(shortcutChipTop, shortcutBodyEdge, 0, shortcutBodyEdge).Children(func() {
					for start := 0; start < len(chips); {
						end := start
						for end < len(chips) && chips[end].row == chips[start].row {
							end++
						}
						line := chips[start:end]
						ui.Row(c).Height(shortcutChipHeight).Gap(shortcutChipGap).Children(func() {
							for index, chip := range line {
								if chip.chord.Valid() {
									state.declareShortcutChordChip(c, start+index, chip)
								} else {
									state.declareShortcutAddChip(c, chip)
								}
							}
						})
						start = end
					}
				})
			}
			if state.shortcutCaptureAdd {
				ui.Text(c, messages.ShortcutsAdding).FontSize(metrics.FontSizeS).Color(state.pal.muted).LineHeight(20).MarginSides(shortcutChipTop, 0, 0, 10)
			}
			if state.shortcutError != "" {
				ui.Text(c, state.shortcutError).FontSize(metrics.FontSizeS).Weight(gfx.WeightMedium).Color(state.pal.danger).LineHeight(40).MarginSides(14, 0, 0, 0)
			}
		})
	})
	dialog.Footer(func() {
		var actions [3]components.ButtonAction
		actions[0] = components.ButtonAction{ID: hitShortcutCaptureReset, Label: messages.ShortcutsReset, Variant: components.ButtonOutline}
		count := 1
		if bound := state.shortcuts.bindings(state.shortcutCapture); len(bound) > 0 {
			actions[count] = components.ButtonAction{ID: hitShortcutCaptureDelete, Label: messages.ShortcutsDelete, Variant: components.ButtonOutline}
			count++
		}
		actions[count] = components.ButtonAction{ID: hitShortcutCaptureCancel, Label: messages.Cancel, Variant: components.ButtonSecondary}
		count++
		state.dialogActionFooter(c, actions[:count]...)
	})
}

// declareShortcutChordChip declares one chord as a pill: its words, and the round
// cross that takes it away from the action.
func (state *State) declareShortcutChordChip(c ui.C, position int, chip shortcutChip) {
	pal := state.pal
	remove := hitShortcutBindingRemoveList.At(position)
	label := fmt.Sprintf(state.messages.ShortcutsRemoveFmt, chip.label)
	fill := gfx.Color{}
	if canvas := c.Canvas(); canvas != nil && (canvas.Pressed() == remove || canvas.Hovered() == remove) {
		fill = pal.surfaceHot
	}
	ui.Row(c).Width(chip.width).Height(shortcutChipHeight).PadSides(0, shortcutChipTrailing, 0, shortcutChipLeading).
		Gap(shortcutChipInner).Shrink(0).Items(ui.Center).
		Background(pal.surfaceSoft).Radius(shortcutChipHeight / 2).Children(func() {
		ui.Text(c, chip.label).FontSize(metrics.FontSizeS).Weight(gfx.WeightMedium).Color(pal.text).LineHeight(18).Ellipsis().Shrink(1)
		ui.Column(c).Size(shortcutChipCross, shortcutChipCross).Shrink(0).Center().Background(fill).Radius(shortcutChipCross/2).
			HitWith(remove, label, gfx.HitOptions{Role: gfx.RoleButton, Hint: label}).Children(func() {
			ui.Icon(c, lucideIcons[iconClose]).Size(11, 11).Color(pal.muted)
		})
	})
}

// declareShortcutAddChip declares the pill that gives the action one more chord.
// It is unfilled until the pointer is on it, so the chords it would join stay the
// only things with weight.
func (state *State) declareShortcutAddChip(c ui.C, chip shortcutChip) {
	pal, label := state.pal, state.messages.ShortcutsAdd
	fill, foreground := gfx.Color{}, pal.muted
	if canvas := c.Canvas(); canvas != nil {
		switch {
		case canvas.Pressed() == hitShortcutCaptureAdd:
			fill, foreground = pal.surfaceHot, pal.text
		case canvas.Hovered() == hitShortcutCaptureAdd:
			fill, foreground = pal.surfaceSoft, pal.text
		}
	}
	ui.Row(c).Width(chip.width).Height(shortcutChipHeight).PadSides(0, shortcutAddTrailing, 0, shortcutAddLeading).
		Gap(shortcutChipInner).Shrink(0).Items(ui.Center).Background(fill).Radius(shortcutChipHeight/2).
		HitWith(hitShortcutCaptureAdd, label, gfx.HitOptions{Role: gfx.RoleButton, Hint: label}).Children(func() {
		ui.Icon(c, lucideIcons[iconPlus]).Size(12, 12).Color(foreground).Shrink(0)
		ui.Text(c, label).FontSize(metrics.FontSizeS).Weight(gfx.WeightMedium).Color(foreground).LineHeight(18).Ellipsis().Shrink(1)
	})
}
