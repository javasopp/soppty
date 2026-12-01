//go:build !windows

package selfupdate

import "errors"

func (job Job) applyMSIX() error {
	return errors.New("selfupdate: MSIX installation is only supported on Windows")
}
