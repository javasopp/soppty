// Command msix builds the Windows MSIX package for Soppty: a layout with the
// application, its manifest and the tile images, then MakeAppx and, when a
// certificate is given, signtool.
//
//	go run ./tools/msix -exe build/soppty.exe -version 0.3.0 \
//	  -out dist/soppty-0.3.0-windows-amd64.msix -assets assets/icon.png \
//	  -publisher "CN=Soppty" -pfx cert.pfx -password secret
//
// MakeAppx and signtool come from the Windows SDK. They are found under Windows
// Kits unless -makeappx or -signtool names them.
package main

import (
	"errors"
	"flag"
	"fmt"
	"html"
	"image"
	"image/draw"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	xdraw "golang.org/x/image/draw"
)

const (
	identityName         = "dev.soppty.app"
	applicationID        = "Soppty"
	defaultPublisher     = "CN=Soppty"
	defaultDisplayName   = "Soppty"
	defaultDescription   = "Desktop SSH client: terminal, SFTP, tunnels and remote desktops in one window."
	defaultTimestampURL  = "http://timestamp.digicert.com"
	manifestFileName     = "AppxManifest.xml"
	architecture         = "x64"
	minWindowsVersion    = "10.0.17763.0"
	testedWindowsVersion = "10.0.26100.0"
)

var versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

type options struct {
	exe         string
	version     string
	out         string
	icon        string
	publisher   string
	displayName string
	description string
	layout      string
	layoutOnly  bool
	makeappx    string
	signtool    string
	pfx         string
	password    string
	timestamp   string
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "msix:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("msix", flag.ContinueOnError)
	opts := options{}
	flags.StringVar(&opts.exe, "exe", "", "the built soppty.exe")
	flags.StringVar(&opts.version, "version", "", "release version, for example 0.3.0")
	flags.StringVar(&opts.out, "out", "", "the .msix to write (optional with -layout-only)")
	flags.StringVar(&opts.icon, "assets", "assets/icon.png", "the master application icon")
	flags.StringVar(&opts.publisher, "publisher", defaultPublisher, "the certificate subject, which must match the signer")
	flags.StringVar(&opts.displayName, "display-name", defaultDisplayName, "the name shown in the Start menu")
	flags.StringVar(&opts.description, "description", defaultDescription, "the package description")
	flags.StringVar(&opts.layout, "layout", "", "build the layout here and keep it")
	flags.BoolVar(&opts.layoutOnly, "layout-only", false, "write the layout but do not pack or sign")
	flags.StringVar(&opts.makeappx, "makeappx", "", "MakeAppx.exe (default: in the Windows SDK)")
	flags.StringVar(&opts.signtool, "signtool", "", "signtool.exe (default: in the Windows SDK)")
	flags.StringVar(&opts.pfx, "pfx", "", "code-signing certificate (.pfx); without it the package is unsigned")
	flags.StringVar(&opts.password, "password", "", "the .pfx password")
	flags.StringVar(&opts.timestamp, "timestamp", defaultTimestampURL, "RFC 3161 timestamp server")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if opts.exe == "" || opts.version == "" || opts.icon == "" {
		return errors.New("usage: msix -exe SOppty.exe -version X.Y.Z -out package.msix -assets icon.png [-publisher CN=...]")
	}
	if !versionPattern.MatchString(opts.version) {
		return fmt.Errorf("%q is not a version like 0.3.0", opts.version)
	}
	if !opts.layoutOnly && opts.out == "" {
		return errors.New("msix: -out is required unless -layout-only is set")
	}
	return build(opts)
}

func build(opts options) error {
	layout := opts.layout
	remove := false
	if layout == "" {
		dir, err := os.MkdirTemp("", "soppty-msix-")
		if err != nil {
			return err
		}
		layout, remove = dir, true
	} else if err := os.MkdirAll(layout, 0o755); err != nil {
		return err
	}
	if remove {
		defer os.RemoveAll(layout)
	}
	if err := os.MkdirAll(filepath.Join(layout, "Assets"), 0o755); err != nil {
		return err
	}
	if err := copyFile(opts.exe, filepath.Join(layout, "soppty.exe")); err != nil {
		return fmt.Errorf("copying the executable: %w", err)
	}
	for _, name := range []string{"LICENSE", "NOTICE", "README.md"} {
		if _, err := os.Stat(name); err == nil {
			if err := copyFile(name, filepath.Join(layout, name)); err != nil {
				return err
			}
		}
	}
	if err := writeTiles(opts.icon, filepath.Join(layout, "Assets")); err != nil {
		return fmt.Errorf("drawing the tiles: %w", err)
	}
	if err := os.WriteFile(filepath.Join(layout, manifestFileName), []byte(manifestXML(opts)), 0o644); err != nil {
		return err
	}
	if opts.layoutOnly {
		fmt.Println(layout)
		return nil
	}
	makeappx, err := findTool(opts.makeappx, "makeappx.exe")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(opts.out), 0o755); err != nil {
		return err
	}
	if output, err := exec.Command(makeappx, "pack", "/d", layout, "/p", opts.out, "/o").CombinedOutput(); err != nil {
		return fmt.Errorf("MakeAppx: %w: %s", err, strings.TrimSpace(string(output)))
	}
	if opts.pfx != "" {
		signtool, err := findTool(opts.signtool, "signtool.exe")
		if err != nil {
			return err
		}
		args := []string{"sign", "/fd", "SHA256", "/f", opts.pfx}
		if opts.password != "" {
			args = append(args, "/p", opts.password)
		}
		if opts.timestamp != "" {
			args = append(args, "/tr", opts.timestamp, "/td", "SHA256")
		}
		args = append(args, opts.out)
		if output, err := exec.Command(signtool, args...).CombinedOutput(); err != nil {
			return fmt.Errorf("signtool: %w: %s", err, strings.TrimSpace(string(output)))
		}
	}
	info, err := os.Stat(opts.out)
	if err != nil {
		return err
	}
	fmt.Printf("%s (%d bytes)\n", opts.out, info.Size())
	return nil
}

func manifestXML(opts options) string {
	version := opts.version + ".0"
	display := html.EscapeString(opts.displayName)
	description := html.EscapeString(opts.description)
	publisher := html.EscapeString(opts.publisher)
	return `<?xml version="1.0" encoding="utf-8"?>
<Package
  xmlns="http://schemas.microsoft.com/appx/manifest/foundation/windows10"
  xmlns:uap="http://schemas.microsoft.com/appx/manifest/uap/windows10"
  xmlns:uap10="http://schemas.microsoft.com/appx/manifest/uap/windows10/10"
  xmlns:rescap="http://schemas.microsoft.com/appx/manifest/foundation/windows10/restrictedcapabilities"
  IgnorableNamespaces="uap uap10 rescap">
  <Identity Name="` + identityName + `" Publisher="` + publisher + `" Version="` + version + `" ProcessorArchitecture="` + architecture + `" />
  <Properties>
    <DisplayName>` + display + `</DisplayName>
    <PublisherDisplayName>` + display + `</PublisherDisplayName>
    <Logo>Assets\StoreLogo.png</Logo>
  </Properties>
  <Dependencies>
    <TargetDeviceFamily Name="Windows.Desktop" MinVersion="` + minWindowsVersion + `" MaxVersionTested="` + testedWindowsVersion + `" />
  </Dependencies>
  <Resources>
    <Resource Language="en-us" />
    <Resource Language="zh-cn" />
    <Resource Language="zh-tw" />
  </Resources>
  <Applications>
    <Application Id="` + applicationID + `" Executable="soppty.exe" EntryPoint="Windows.FullTrustApplication"
      uap10:RuntimeBehavior="packagedClassicApp" uap10:TrustLevel="mediumIL">
      <uap:VisualElements DisplayName="` + display + `" Description="` + description + `" BackgroundColor="#111822"
        Square150x150Logo="Assets\Square150x150Logo.png" Square44x44Logo="Assets\Square44x44Logo.png">
        <uap:DefaultTile Wide310x150Logo="Assets\Wide310x150Logo.png" Square310x310Logo="Assets\Square310x310Logo.png" ShortName="` + display + `" />
      </uap:VisualElements>
    </Application>
  </Applications>
  <Capabilities>
    <rescap:Capability Name="runFullTrust" />
  </Capabilities>
</Package>
`
}

type tile struct {
	name string
	w, h int
	wide bool
}

var tiles = []tile{
	{"StoreLogo.png", 50, 50, false},
	{"Square44x44Logo.png", 44, 44, false},
	{"Square71x71Logo.png", 71, 71, false},
	{"Square150x150Logo.png", 150, 150, false},
	{"Square310x310Logo.png", 310, 310, false},
	{"Wide310x150Logo.png", 310, 150, true},
}

func writeTiles(source, dir string) error {
	file, err := os.Open(source)
	if err != nil {
		return err
	}
	defer file.Close()
	icon, err := png.Decode(file)
	if err != nil {
		return err
	}
	background := icon.At(0, 0)
	for _, tile := range tiles {
		var canvas *image.RGBA
		if tile.wide {
			canvas = image.NewRGBA(image.Rect(0, 0, tile.w, tile.h))
			draw.Draw(canvas, canvas.Bounds(), &image.Uniform{background}, image.Point{}, draw.Src)
			side := tile.h
			scaled := scale(icon, side, side)
			x := (tile.w - side) / 2
			draw.Draw(canvas, image.Rect(x, 0, x+side, side), scaled, image.Point{}, draw.Over)
		} else {
			canvas = scale(icon, tile.w, tile.h)
		}
		out, err := os.Create(filepath.Join(dir, tile.name))
		if err != nil {
			return err
		}
		err = png.Encode(out, canvas)
		closeErr := out.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func scale(source image.Image, width, height int) *image.RGBA {
	target := image.NewRGBA(image.Rect(0, 0, width, height))
	xdraw.CatmullRom.Scale(target, target.Bounds(), source, source.Bounds(), draw.Over, nil)
	return target
}

func copyFile(source, target string) error {
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	return os.WriteFile(target, data, 0o644)
}

func findTool(explicit, name string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	if found, err := exec.LookPath(name); err == nil {
		return found, nil
	}
	var candidates []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if root := os.Getenv(env); root != "" {
			matches, _ := filepath.Glob(filepath.Join(root, "Windows Kits", "10", "bin", "*", architecture, name))
			candidates = append(candidates, matches...)
		}
	}
	if len(candidates) == 0 {
		return "", fmt.Errorf("msix: %s was not found; install the Windows SDK or pass its path", name)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(candidates)))
	return candidates[0], nil
}
