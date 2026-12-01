//go:build windows

package selfupdate

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// IApplicationActivationManager is the Windows API for starting a packaged
// application by its application user model ID. Start-Process and Explorer work
// from an interactive shell; the update helper runs detached, so it activates
// the package through COM instead.
type comGUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

var (
	ole32                = windows.NewLazySystemDLL("ole32.dll")
	coInitializeEx       = ole32.NewProc("CoInitializeEx")
	coCreateInstance     = ole32.NewProc("CoCreateInstance")
	coUninitialize       = ole32.NewProc("CoUninitialize")
	activationManagerID  = comGUID{0x45BA127D, 0x10A8, 0x46EA, [8]byte{0x8A, 0xB7, 0x56, 0xEA, 0x90, 0x78, 0x94, 0x3C}}
	activationManagerIID = comGUID{0x2E941141, 0x7F97, 0x4756, [8]byte{0xBA, 0x1D, 0x9D, 0xEC, 0xDE, 0x89, 0x4A, 0x3D}}
)

func activatePackagedApp(aumid string) error {
	if aumid == "" {
		return errors.New("selfupdate: the package application id is missing")
	}
	hr, _, _ := coInitializeEx.Call(0, 2)          // COINIT_APARTMENTTHREADED
	if int32(hr) < 0 && uint32(hr) != 0x80010106 { // RPC_E_CHANGED_MODE is fine
		return fmt.Errorf("selfupdate: CoInitializeEx %#x", uint32(hr))
	}
	defer coUninitialize.Call()

	var manager unsafe.Pointer
	hr, _, _ = coCreateInstance.Call(
		uintptr(unsafe.Pointer(&activationManagerID)), 0, 4, // CLSCTX_LOCAL_SERVER
		uintptr(unsafe.Pointer(&activationManagerIID)), uintptr(unsafe.Pointer(&manager)))
	if int32(hr) < 0 || manager == nil {
		return fmt.Errorf("selfupdate: the application activation manager %#x", uint32(hr))
	}
	defer releaseCOM(manager)

	text, err := windows.UTF16PtrFromString(aumid)
	if err != nil {
		return err
	}
	var pid uint32
	vtable := *(*unsafe.Pointer)(manager)
	method := *(*uintptr)(unsafe.Add(vtable, 3*unsafe.Sizeof(uintptr(0))))
	hr, _, _ = syscall.SyscallN(method, uintptr(manager), uintptr(unsafe.Pointer(text)), 0, 0, uintptr(unsafe.Pointer(&pid)))
	if int32(hr) < 0 {
		return fmt.Errorf("selfupdate: activating %s %#x", aumid, uint32(hr))
	}
	return nil
}

func releaseCOM(object unsafe.Pointer) {
	if object == nil {
		return
	}
	vtable := *(*unsafe.Pointer)(object)
	method := *(*uintptr)(unsafe.Add(vtable, 2*unsafe.Sizeof(uintptr(0))))
	_, _, _ = syscall.SyscallN(method, uintptr(object))
}
