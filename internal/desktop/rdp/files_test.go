package rdp

import (
	"testing"

	"github.com/javasopp/soppty/internal/desktop"
	"github.com/javasopp/soppty/internal/rdpcore/protocol/cliprdr"
)

// A session can give the remote files, and the limit the workbench tells the user
// is the one the protocol layer enforces.
func TestSessionIsAFileClipboardWithTheProtocolsLimit(t *testing.T) {
	var _ desktop.FileClipboard = (*Session)(nil)
	if desktop.MaxOfferFiles != cliprdr.MaxOfferEntries {
		t.Fatalf("desktop.MaxOfferFiles = %d, but an offer holds %d entries", desktop.MaxOfferFiles, cliprdr.MaxOfferEntries)
	}
}
