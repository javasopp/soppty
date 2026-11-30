package workbench

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vivaui/viva/app"
)

// An export carries its passwords in readable text, so the import asks before
// keeping them: the hosts are added either way, the vault only when told to.
func TestImportingXterminalExportAddsGroupsAndReadablePasswords(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "xterminal.json")
	body := `{
  "groups": [
    {"name":"123","_id":"g1"},
    {"parentId":"g1","name":"333","_id":"g2"}
  ],
  "servers": [
    {"groupId":"g2","title":"inner","host":"10.0.0.5","port":2222,"username":"root","password":"pa ss",
     "connectionConfig":{"init":{"bash":"cd /srv"}}},
    {"groupId":"g1","title":"top","host":"10.0.0.6","port":22,"username":"deploy"},
    {"groupId":"g1","title":"desk","host":"10.0.0.8","port":3389,"protocol":"rdp"}
  ]
}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	options := freshOptions(t)
	options.Keystore = &memKeys{}
	var request app.OpenFileOptions
	options.OpenFiles = func(asked app.OpenFileOptions) ([]string, error) {
		request = asked
		return []string{path}, nil
	}
	state := newTestState(t, options)
	state.Click(hitImportMenu)
	clickPageMenuRow(t, state, state.messages.Tools.ImportSessions)
	if _, texts := paintedTexts(state); !contains(texts, "Xterminal JSON") {
		t.Fatal("the import chooser has no Xterminal JSON button")
	}
	state.Click(hitImportXterminalExport)
	if !strings.Contains(request.Title, "Xterminal JSON") {
		t.Fatalf("OpenFiles request = %+v", request)
	}
	if state.modal != modalSessionImportPreview || len(state.sessionImport.passwords) != 1 {
		t.Fatalf("modal %d, password candidates %d", state.modal, len(state.sessionImport.passwords))
	}
	state.Click(hitImportSavePasswords)

	if state.modal != modalHostImportResult || len(state.hosts) != 2 {
		t.Fatalf("modal %d, hosts %d", state.modal, len(state.hosts))
	}
	inner := state.hosts[0]
	if inner.Label != "inner" || inner.Group != "123/333" || inner.Address != "10.0.0.5" ||
		inner.User != "root" || inner.Port != 2222 || inner.LoginCommand != "cd /srv" {
		t.Fatalf("inner = %+v", inner)
	}
	if top := state.hosts[1]; top.Label != "top" || top.Group != "123" || top.Address != "10.0.0.6" {
		t.Fatalf("top = %+v", top)
	}
	name, ok := hostPasswordSecretName(inner)
	if !ok {
		t.Fatal("the imported host cannot hold a password")
	}
	if value, found, err := state.secrets.vault.Get(name); err != nil || !found || value != "pa ss" {
		t.Fatalf("the export's password was not stored: found=%v err=%v", found, err)
	}
	warnings := strings.Join(state.hostImportResult.warnings[:state.hostImportResult.visible], "\n")
	if strings.Contains(warnings, "pa ss") {
		t.Fatal("an imported password appeared in the result warnings")
	}
}
