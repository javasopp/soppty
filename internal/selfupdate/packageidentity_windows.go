//go:build windows

package selfupdate

import (
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// getCurrentPackageFullName is in kernel32 and answers whether this process
// runs with MSIX package identity. A zero-length buffer is enough: a packaged
// process asks for the buffer it needs, an unpackaged one reports no package.
var (
	getCurrentPackageFullName   = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetCurrentPackageFullName")
	getCurrentPackageFamilyName = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetCurrentPackageFamilyName")
)

const errorInsufficientBuffer = 122

func packagedApp() bool {
	var length uint32
	result, _, _ := getCurrentPackageFullName.Call(uintptr(unsafe.Pointer(&length)), 0)
	return result == errorInsufficientBuffer
}

// currentPackageAUMID names the running package's application so the update
// helper can start it after the package manager has replaced it.
func currentPackageAUMID() (string, error) {
	var length uint32
	result, _, _ := getCurrentPackageFamilyName.Call(uintptr(unsafe.Pointer(&length)), 0)
	if result != errorInsufficientBuffer && result != 0 {
		return "", fmt.Errorf("selfupdate: package family name %#x", uint32(result))
	}
	if length == 0 {
		return "", errors.New("selfupdate: the package has no family name")
	}
	buffer := make([]uint16, length)
	result, _, _ = getCurrentPackageFamilyName.Call(uintptr(unsafe.Pointer(&length)), uintptr(unsafe.Pointer(&buffer[0])))
	if result != 0 {
		return "", fmt.Errorf("selfupdate: package family name %#x", uint32(result))
	}
	return windows.UTF16ToString(buffer) + "!Soppty", nil
}
