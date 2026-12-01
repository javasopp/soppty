// Command releasefeed writes the signed latest.json an installed Soppty reads
// before it downloads an update. The feed has no signature of its own: every
// file it names carries the minisign signature of the release key over the
// versioned package, so a changed feed cannot substitute different bytes.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"aead.dev/minisign"

	"github.com/javasopp/soppty/internal/updatesign"
)

const defaultRepo = "https://github.com/javasopp/soppty"

var versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

type feedFile struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	SHA256    string `json:"sha256"`
	Signature string `json:"signature,omitempty"`
	URL       string `json:"url"`
}

type feed struct {
	Version     string     `json:"version"`
	Tag         string     `json:"tag"`
	PublishedAt string     `json:"publishedAt"`
	Source      string     `json:"source"`
	Mirror      string     `json:"mirror"`
	Notes       string     `json:"notes"`
	Files       []feedFile `json:"files"`
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "releasefeed:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("releasefeed", flag.ContinueOnError)
	dir := flags.String("dir", "", "directory holding the versioned packages")
	version := flags.String("version", "", "release version, for example 0.3.0")
	repo := flags.String("repo", defaultRepo, "repository root URL")
	keyPath := flags.String("key", "", "plain minisign private key (the SOPPTY_UPDATE_SIGNING_KEY secret)")
	notesPath := flags.String("notes", "", "release notes Markdown")
	out := flags.String("out", "", "latest.json to write")
	signaturesPath := flags.String("signatures", "", "optional SIGNATURES manifest to write")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *dir == "" || *version == "" || *keyPath == "" || *out == "" {
		return errors.New("usage: releasefeed -dir DIR -version X.Y.Z -key KEY -out latest.json [-notes FILE -repo URL]")
	}
	if !versionPattern.MatchString(*version) {
		return fmt.Errorf("%q is not a version like 0.3.0", *version)
	}
	keyText, err := os.ReadFile(*keyPath)
	if err != nil {
		return err
	}
	if minisign.IsEncrypted(keyText) {
		return errors.New("the signing key is encrypted; this tool takes the plain release key")
	}
	var privateKey minisign.PrivateKey
	if err := privateKey.UnmarshalText(keyText); err != nil {
		return fmt.Errorf("reading the signing key: %w", err)
	}
	notes := ""
	if *notesPath != "" {
		body, err := os.ReadFile(*notesPath)
		if err != nil {
			return err
		}
		notes = string(body)
	}
	base := strings.TrimSuffix(*repo, "/")
	tag := "v" + *version
	result := feed{
		Version: *version, Tag: tag, PublishedAt: time.Now().UTC().Format(time.RFC3339),
		Source: base + "/releases/tag/" + tag, Mirror: base + "/releases/latest/download", Notes: notes,
	}
	var signatures strings.Builder
	for _, stable := range []string{
		"soppty-windows-amd64.zip", "soppty-windows-arm64.zip",
		"soppty-windows-amd64.msix", "soppty-windows-arm64.msix",
	} {
		versioned := strings.Replace(stable, "soppty-", "soppty-"+*version+"-", 1)
		path := filepath.Join(*dir, versioned)
		info, err := os.Stat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s is not a regular file", path)
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		sum := sha256.New()
		if _, err := io.Copy(sum, file); err != nil {
			file.Close()
			return err
		}
		file.Close()
		packageFile, err := os.Open(path)
		if err != nil {
			return err
		}
		signature, signErr := updatesign.Sign(privateKey, packageFile, *version, versioned, time.Now())
		packageFile.Close()
		if signErr != nil {
			return signErr
		}
		result.Files = append(result.Files, feedFile{
			Name: stable, Size: info.Size(), SHA256: hex.EncodeToString(sum.Sum(nil)), Signature: signature,
			URL: base + "/releases/download/" + tag + "/" + versioned,
		})
		fmt.Fprintf(&signatures, "%s\t%s\n", versioned, signature)
	}
	if len(result.Files) == 0 {
		return fmt.Errorf("no soppty-%s-windows-*.zip or .msix found in %s", *version, *dir)
	}
	body, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, byte(10))
	if *signaturesPath != "" {
		if err := os.WriteFile(*signaturesPath, []byte(signatures.String()), 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(*out, body, 0o644)
}
