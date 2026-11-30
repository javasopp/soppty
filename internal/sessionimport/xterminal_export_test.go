package sessionimport

import (
	"os"
	"path/filepath"
	"testing"
)

// xtermExportFile writes JSON to a file and returns its path.
func xtermExportFile(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "xterminal.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestXterminalExportReadsConnectionsFoldersAndPasswords(t *testing.T) {
	path := xtermExportFile(t, `{
  "groups": [
    {"name":"123","_id":"g1"},
    {"parentId":"g1","name":"333","_id":"g2"}
  ],
  "servers": [
    {"groupId":"g2","title":"inner","host":"10.0.0.5","port":2222,"username":"root","password":"pa ss","authType":"password",
     "connectionConfig":{"init":{"bash":"cd /srv"}}},
    {"groupId":"g1","title":"top","host":"10.0.0.6","port":22,"username":"deploy","password":"other"},
    {"groupId":"missing","title":"orphan","host":"10.0.0.7","port":22,"username":"root"},
    {"groupId":"g1","title":"desk","host":"10.0.0.8","port":3389,"protocol":"rdp"},
    {"title":"keyed","host":"10.0.0.9","port":22,"username":"root","authType":"privateKey","privateKey":"-----BEGIN..."}
  ]
}`)

	result, err := ParseXterminalExport(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Entries) != 4 || result.Skipped != 1 || result.Keys != 1 {
		t.Fatalf("entries=%d skipped=%d keys=%d", len(result.Entries), result.Skipped, result.Keys)
	}
	inner := result.Entries[0]
	if inner.Name != "inner" || inner.Group != "123/333" || inner.Host != "10.0.0.5" || inner.Port != 2222 ||
		inner.User != "root" || inner.Password != "pa ss" || inner.Command != "cd /srv" || inner.Protocol != SSH {
		t.Fatalf("inner = %+v", inner)
	}
	if got := result.Entries[1].Group; got != "123" {
		t.Fatalf("top group = %q, want 123", got)
	}
	if got := result.Entries[2].Group; got != "" {
		t.Fatalf("a record naming a folder the export lacks was filed under %q", got)
	}
	if result.PlainSecrets != 2 {
		t.Fatalf("plain secrets = %d, want 2", result.PlainSecrets)
	}
	if len(result.Warnings) != 1 {
		t.Fatalf("warnings = %v", result.Warnings)
	}
}

func TestXterminalExportRejectsWhatIsNotAnExport(t *testing.T) {
	for name, body := range map[string]string{
		"not json":     `{"servers": [}`,
		"no servers":   `{"groups": [{"name":"a","_id":"a"}]}`,
		"empty object": `{}`,
	} {
		if _, err := ParseXterminalExport(xtermExportFile(t, body)); err == nil {
			t.Errorf("%s: parsed as an export", name)
		}
	}
}

// Folders nest through parentId, so a connection keeps the whole path it was
// filed under.
func TestXterminalExportKeepsTheWholePathOfADeepFolder(t *testing.T) {
	path := xtermExportFile(t, `{
  "groups": [
    {"name":"a","_id":"1"},
    {"parentId":"1","name":"b","_id":"2"},
    {"parentId":"2","name":"c","_id":"3"}
  ],
  "servers": [
    {"groupId":"3","title":"deep","host":"10.1.1.1","port":22,"username":"root","password":"x"}
  ]
}`)
	result, err := ParseXterminalExport(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Entries) != 1 || result.Entries[0].Group != "a/b/c" {
		t.Fatalf("entries = %+v", result.Entries)
	}
}
