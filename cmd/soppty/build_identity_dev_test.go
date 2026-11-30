//go:build dev

package main

import (
	"testing"

	"github.com/javasopp/soppty/internal/buildinfo"
)

func TestDevBuildUsesDevelopmentIdentity(t *testing.T) {
	if buildinfo.ProductName != "Soppty Dev" || mainWindowTitle() != "Soppty Dev" {
		t.Fatalf("ProductName = %q, window title = %q", buildinfo.ProductName, mainWindowTitle())
	}
}
