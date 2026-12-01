package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestIcon(t *testing.T, path string) {
	t.Helper()
	icon := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			icon.SetRGBA(x, y, color.RGBA{17, 24, 34, 255})
		}
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, icon); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestManifestCarriesTheVersionPublisherAndFullTrust(t *testing.T) {
	manifest := manifestXML(options{
		version: "1.2.3", publisher: "CN=Soppty & Co", displayName: "Soppty Test",
		description: "A \"desktop\" client & more",
	})
	for _, want := range []string{
		"Version=\"1.2.3.0\"",
		"Publisher=\"CN=Soppty &amp; Co\"",
		"DisplayName=\"Soppty Test\"",
		"Description=\"A &#34;desktop&#34; client &amp; more\"",
		"Name=\"runFullTrust\"",
		"RuntimeBehavior=\"packagedClassicApp\"",
	} {
		if !strings.Contains(manifest, want) {
			t.Fatalf("manifest misses %q:\n%s", want, manifest)
		}
	}
}

func TestLayoutHasTheExecutableManifestAndEveryTile(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "built.exe")
	if err := os.WriteFile(exe, []byte("not really an executable"), 0o644); err != nil {
		t.Fatal(err)
	}
	icon := filepath.Join(dir, "icon.png")
	writeTestIcon(t, icon)
	layout := filepath.Join(dir, "layout")
	err := build(options{
		exe: exe, version: "1.2.3", icon: icon, layout: layout, layoutOnly: true,
		publisher: "CN=Soppty", displayName: "Soppty", description: "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(layout, "AppxManifest.xml")); err != nil || !strings.Contains(string(data), "Version=\"1.2.3.0\"") {
		t.Fatalf("manifest: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(layout, "soppty.exe")); err != nil || string(data) != "not really an executable" {
		t.Fatalf("executable: %v", err)
	}
	for _, tile := range tiles {
		path := filepath.Join(layout, "Assets", tile.name)
		file, err := os.Open(path)
		if err != nil {
			t.Fatalf("%s: %v", tile.name, err)
		}
		image, err := png.Decode(file)
		file.Close()
		if err != nil {
			t.Fatalf("%s: %v", tile.name, err)
		}
		bounds := image.Bounds()
		if bounds.Dx() != tile.w || bounds.Dy() != tile.h {
			t.Fatalf("%s is %dx%d, want %dx%d", tile.name, bounds.Dx(), bounds.Dy(), tile.w, tile.h)
		}
	}
}

func TestVersionMustBeThreeNumbers(t *testing.T) {
	for _, value := range []string{"1", "1.2", "1.2.3.4", "v1.2.3", "1.2.x"} {
		if versionPattern.MatchString(value) {
			t.Errorf("%q accepted", value)
		}
	}
	for _, value := range []string{"0.3.0", "10.20.30"} {
		if !versionPattern.MatchString(value) {
			t.Errorf("%q refused", value)
		}
	}
}
