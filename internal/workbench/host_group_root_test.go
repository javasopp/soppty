package workbench

import (
	"testing"

	"github.com/vivaui/viva/text"
)

func TestUngroupedHostsAreListedAtTheRoot(t *testing.T) {
	state := newTestState(t, testOptions(t))
	state.hosts[0].Group = ""
	state.hosts[1].Group = "Team"
	state.hostDataChanged()

	var sawHost, sawBlankGroup bool
	for _, row := range state.hostTreeRows {
		if row.Kind == hostTreeGroup {
			if state.hostGroups[row.GroupIndex].Name == "" {
				sawBlankGroup = true
			}
			continue
		}
		if row.HostIndex == 0 {
			sawHost = true
			if row.Depth != 0 {
				t.Fatalf("ungrouped host depth = %d, want root depth 0", row.Depth)
			}
		}
	}
	if !sawHost || sawBlankGroup {
		t.Fatalf("rows = %+v, host=%v blank group=%v", state.hostTreeRows, sawHost, sawBlankGroup)
	}
}

func TestNewHostCanChooseTheRootGroup(t *testing.T) {
	state := newTestState(t, testOptions(t))
	state.openHostDialog()
	picker := state.hostGroupPicker()
	for index, option := range picker.control.Options {
		if option.Value == "" {
			if option.Label != state.messages.HostGroupNone {
				t.Fatalf("root option label = %q", option.Label)
			}
			state.editor.group = text.Editor{}
			state.editor.group.Insert("Team")
			picker.control.SetValue("Team")
			state.clickHostGroupPicker(hitHostGroupChoices.At(index))
			if got := state.editor.value(fieldGroup); got != "" {
				t.Fatalf("choosing the root option left group %q", got)
			}
			return
		}
	}
	t.Fatalf("no root option in %+v", picker.control.Options)
}
