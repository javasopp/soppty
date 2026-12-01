//go:build !windows

package selfupdate

import "errors"

func activatePackagedApp(string) error {
	return errors.New("selfupdate: packaged application activation is only supported on Windows")
}
