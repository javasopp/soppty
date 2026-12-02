package workbench

import "testing"

func TestHostMenuCopyDuplicatesInItsGroup(t *testing.T) {
	state := newTestState(t, testOptions(t))
	target := state.hosts[1]
	before := len(state.hosts)
	rightClickHost(state, target.ID)
	chooseMenu(t, state, hitHostMenuCopy)
	if state.modal != modalNone || len(state.hosts) != before+1 {
		t.Fatalf("copy opened %v and left %d hosts, want %d", state.modal, len(state.hosts), before+1)
	}
	copied := state.hosts[len(state.hosts)-1]
	if copied.Group != target.Group || copied.Address != target.Address || copied.User != target.User || copied.Port != target.Port {
		t.Fatalf("copy = %+v, want the host's connection fields in group %q", copied, target.Group)
	}
	if copied.Label == target.Label || copied.CatalogID == target.CatalogID {
		t.Fatalf("copy kept the original identity: %q %q", copied.Label, copied.CatalogID)
	}
}

func TestCopyToDuplicatesTheHostIntoTheChosenGroup(t *testing.T) {
	state := newTestState(t, testOptions(t))
	target := state.hosts[1]
	destination := state.hostGroups[0].Name
	if destination == "" {
		destination = state.hostGroups[1].Name
	}
	rightClickHost(state, target.ID)
	chooseMenu(t, state, hitHostMenuCopyTo)
	if !state.hostGroupMenu || !state.hostGroupCopy {
		t.Fatalf("copy picker: open=%v copy=%v", state.hostGroupMenu, state.hostGroupCopy)
	}
	before := len(state.hosts)
	choice := hostMoveGroupChoice(t, state, destination)
	state.Click(choice)
	if state.hostGroupCopy {
		t.Fatal("the copy picker stayed in copy mode")
	}
	if len(state.hosts) != before+1 {
		t.Fatalf("copy to %q left %d hosts, want %d", destination, len(state.hosts), before+1)
	}
	copied := state.hosts[len(state.hosts)-1]
	if copied.Group != destination || copied.ID == target.ID {
		t.Fatalf("copy = %+v, want a new host in %q", copied, destination)
	}
}
