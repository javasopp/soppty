//go:build darwin || windows || linux

package workbench

import (
	"strings"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
)

func TestDocumentAcceptsTypingWhileSaveIsInFlight(t *testing.T) {
	d := documentFixture(t)
	d.owner.fileAutoSave = false
	d.busy, d.saveInFlight = true, true
	input := d.textInput(app.TextInputContext{ID: hitDocumentInput})
	if input == nil {
		t.Fatal("editor refused input while a save was in flight")
	}
	if _, err := input.OnEvent(app.TextEvent{Kind: app.TextInsert, Text: "456"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(d.editor.String(), "456") {
		t.Fatalf("editing during save lost input: %q", d.editor.String())
	}
}

func TestFileAutoSaveSnapshotKeepsTheOffChoice(t *testing.T) {
	state := newTestState(t, testOptions(t))
	if !state.fileAutoSave {
		t.Fatal("auto-save is not on by default")
	}
	state.fileAutoSave = false
	saved := state.snapshot()
	if saved.FileAutoSave == nil || *saved.FileAutoSave {
		t.Fatalf("snapshot = %v, want an explicit off", saved.FileAutoSave)
	}
	state.restoreSFTPSettings(saved)
	if state.fileAutoSave {
		t.Fatal("the off choice did not restore")
	}
}

func TestFileAutoSaveSettingStoresOnlyTheOffChoice(t *testing.T) {
	if value := fileAutoSaveSetting(true); value != nil {
		t.Fatalf("default on stored %v instead of omitting the field", *value)
	}
	off := fileAutoSaveSetting(false)
	if off == nil || *off {
		t.Fatalf("off stored %v", off)
	}
}

func TestDocumentAutoSavesAfterQuietPeriodAndRespectsSetting(t *testing.T) {
	host := &documentTestHost{}
	app.UseApplicationRunner(func(start func(app.Host) error) error { return start(host) })
	t.Cleanup(func() {
		host.Quit()
		app.UseApplicationRunner(nil)
	})
	if err := app.RunApplication(func(application *app.Application) error {
		state, session, _, remote := openTestSFTP(t)
		state.options.OpenContentWindow = application.OpenContentWindow
		state.fileAutoSave = true
		state.openFileWindow(session.files, "/home/test/notes.txt", false)
		waitDocument := func(done func(*fileDocument) bool) *fileDocument {
			t.Helper()
			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) {
				state.pumpFileWindows()
				state.Wake()
				for _, document := range state.fileWindows.documents {
					if done(document) {
						return document
					}
				}
				time.Sleep(time.Millisecond)
			}
			t.Fatal("auto-save did not settle")
			return nil
		}
		document := waitDocument(func(d *fileDocument) bool { return d.ready && !d.busy })
		document.editor.Insert("auto saved\n")
		document.scheduleAutoSave()
		document = waitDocument(func(d *fileDocument) bool {
			remote.mu.Lock()
			actual := string(remote.files["/home/test/notes.txt"])
			remote.mu.Unlock()
			return d.ready && !d.busy && strings.Contains(actual, "auto saved")
		})
		remote.mu.Lock()
		actual := string(remote.files["/home/test/notes.txt"])
		remote.mu.Unlock()
		if !strings.Contains(actual, "auto saved") {
			t.Fatalf("auto-save wrote %q; editor=%q dirty=%t status=%q", actual, document.editor.String(), document.dirty(), document.status)
		}

		state.fileAutoSave = false
		document.editor.Insert("manual only\n")
		document.scheduleAutoSave()
		time.Sleep(fileAutoSaveDelay + 200*time.Millisecond)
		state.Wake()
		if !document.dirty() {
			t.Fatal("auto-save ran while the setting was off")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
