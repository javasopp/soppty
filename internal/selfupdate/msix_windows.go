//go:build windows

package selfupdate

import (
	"fmt"
	"os/exec"
	"strings"
)

// applyMSIX hands the signed package to the Windows package manager. The
// running copy has quit, so the manager can replace it; the Authenticode
// signature is checked by the manager as well as by Prepare.
func (job Job) applyMSIX() error {
	script := "$ErrorActionPreference = 'Stop'; Add-AppxPackage -Path " + powerShellQuote(job.Staged) + " -ForceApplicationShutdown"
	output, err := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script).CombinedOutput()
	if err != nil {
		message := strings.TrimSpace(string(output))
		if message == "" {
			return fmt.Errorf("installing the MSIX package: %w", err)
		}
		return fmt.Errorf("installing the MSIX package: %w: %s", err, message)
	}
	return nil
}

func powerShellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}
