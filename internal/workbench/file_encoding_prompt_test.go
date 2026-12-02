//go:build darwin || windows || linux

package workbench

import (
	"strings"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
)

func TestDocumentEncodingPromptSavesUTF8AfterConfirmation(t *testing.T) {
	host := &documentTestHost{}
	app.UseApplicationRunner(func(start func(app.Host) error) error { return start(host) })
	t.Cleanup(func() {
		host.Quit()
		app.UseApplicationRunner(nil)
	})
	if err := app.RunApplication(func(application *app.Application) error {
		state, session, _, remote := openTestSFTP(t)
		state.options.OpenContentWindow = application.OpenContentWindow
		state.openFileWindow(session.files, "/home/test/notes.txt", false)
		waitDocument := func(done func(*fileDocument) bool) *fileDocument {
			t.Helper()
			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) {
				state.Wake()
				for _, document := range state.fileWindows.documents {
					if done(document) {
						return document
					}
				}
				time.Sleep(time.Millisecond)
			}
			t.Fatal("document did not settle")
			return nil
		}
		document := waitDocument(func(d *fileDocument) bool { return d.ready && !d.busy })
		document.format.Encoding = "GBK"
		document.editor.Insert("😀\n")
		document.requestSave(false)
		if document.confirm != "encoding" {
			t.Fatalf("save prompt = %q, want encoding", document.confirm)
		}
		document.click(hitDocumentSaveEncoding)
		document = waitDocument(func(d *fileDocument) bool { return d.ready && !d.busy && !d.dirty() })
		if document.format.Encoding != "UTF-8" {
			t.Fatalf("saved encoding = %q, want UTF-8", document.format.Encoding)
		}
		remote.mu.Lock()
		actual := string(remote.files["/home/test/notes.txt"])
		remote.mu.Unlock()
		if !strings.Contains(actual, "😀") {
			t.Fatalf("saved bytes = %q", actual)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
