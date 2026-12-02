package workbench

import "testing"

func TestCopyHostDuplicatesIntoItsCurrentFolder(t *testing.T) {
	state := newTestState(t, testOptions(t))
	target := state.hosts[1]
	state.selectedHostID = target.ID
	state.hostSelections = []uint32{target.ID}
	state.captureHostActionIDs()
	before := len(state.hosts)
	if !state.copyHostsInPlace() {
		t.Fatalf("copy in place made nothing (modal %v error %q)", state.modal, state.dialogError)
	}
	if len(state.hosts) != before+1 {
		t.Fatalf("copy in place left %d hosts, want %d", len(state.hosts), before+1)
	}
	copied := state.hosts[len(state.hosts)-1]
	if copied.Group != target.Group || copied.ID == target.ID {
		t.Fatalf("copy = %+v, want a new host in %q", copied, target.Group)
	}
	if state.modal != modalNone {
		t.Fatalf("copy opened %v instead of copying in place", state.modal)
	}
}

func TestDraggingSelectedHostsCarriesEverySelection(t *testing.T) {
	state := newTestState(t, testOptions(t))
	if len(state.hosts) < 3 {
		t.Fatalf("fixture has %d hosts", len(state.hosts))
	}
	first, second := state.hosts[0], state.hosts[1]
	state.hostSelections = []uint32{first.ID, second.ID}
	ids := state.hostDragIDs(first.ID)
	if len(ids) != 2 {
		t.Fatalf("drag carried %v, want both selected hosts", ids)
	}
	destination := ""
	for _, group := range state.hostGroups {
		if group.Name != "" && group.Name != first.Group && group.Name != second.Group {
			destination = group.Name
			break
		}
	}
	if destination == "" {
		t.Skip("no third group in the fixture")
	}
	if !state.moveHostsToGroup(ids, destination) {
		t.Fatalf("batch move failed: %q", state.status)
	}
	for _, id := range ids {
		host, ok := state.hostByID(id)
		if !ok || host.Group != destination {
			t.Fatalf("host %d = %+v, want group %q", id, host, destination)
		}
	}
}
