package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aead.dev/minisign"

	"github.com/javasopp/soppty/internal/updatesign"
)

func TestFeedSignsEveryPackageItNames(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{
		"soppty-1.2.3-windows-amd64.zip",
		"soppty-1.2.3-windows-amd64.msix",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("package "+name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	public, private, err := minisign.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	keyText, err := private.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(dir, "signing.key")
	if err := os.WriteFile(keyPath, keyText, 0o600); err != nil {
		t.Fatal(err)
	}
	notes := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(notes, []byte("## Fixed"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "latest.json")
	signatures := filepath.Join(dir, "SIGNATURES")
	err = run([]string{
		"-dir", dir, "-version", "1.2.3", "-key", keyPath, "-notes", notes,
		"-repo", "https://github.com/javasopp/soppty", "-out", out, "-signatures", signatures,
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var got feed
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Version != "1.2.3" || got.Tag != "v1.2.3" || got.Notes != "## Fixed" {
		t.Fatalf("feed %+v", got)
	}
	if len(got.Files) != 2 {
		t.Fatalf("files %+v", got.Files)
	}
	manifest, err := os.ReadFile(signatures)
	if err != nil || !strings.Contains(string(manifest), "soppty-1.2.3-windows-amd64.zip\t") {
		t.Fatalf("SIGNATURES: %q, %v", manifest, err)
	}
	for _, file := range got.Files {
		versioned := "soppty-1.2.3-windows-amd64" + filepath.Ext(file.Name)
		if file.Size != int64(len("package "+versioned)) {
			t.Fatalf("%s size %d", file.Name, file.Size)
		}
		if file.Signature == "" || file.URL != "https://github.com/javasopp/soppty/releases/download/v1.2.3/"+versioned {
			t.Fatalf("%s: %+v", file.Name, file)
		}
		if err := updatesign.VerifyFile(public, filepath.Join(dir, versioned), file.Signature, "1.2.3", versioned); err != nil {
			t.Fatalf("%s signature: %v", file.Name, err)
		}
	}
}

func TestFeedRefusesAnEncryptedOrMissingKey(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "soppty-1.2.3-windows-amd64.zip"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"-dir", dir, "-version", "1.2.3", "-key", filepath.Join(dir, "missing"), "-out", filepath.Join(dir, "latest.json")}); err == nil {
		t.Fatal("a missing key was accepted")
	}
}
