//go:build !windows

package selfupdate

import "errors"

func packagedApp() bool { return false }

func currentPackageAUMID() (string, error) {
	return "", errors.New("selfupdate: package identity is only available on Windows")
}
