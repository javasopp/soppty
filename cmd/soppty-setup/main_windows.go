//go:build windows && setupbundle

// Command soppty-setup is the one-click Windows installer. It carries the
// signed MSIX and its code-signing certificate, asks for the one UAC prompt,
// trusts the certificate in the machine store and hands the package to the
// Windows package manager. The user never imports a certificate by hand.
package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

//go:embed payload/soppty.msix
var msixPayload []byte

//go:embed payload/soppty.cer
var certPayload []byte

const (
	appName = "Soppty"
	appID   = "dev.soppty.app"
)

func main() {
	silent := false
	for _, arg := range os.Args[1:] {
		if arg == "--silent" {
			silent = true
		}
	}
	if !windows.GetCurrentProcessToken().IsElevated() {
		if err := elevate(silent); err != nil {
			if !silent {
				messageBox("Soppty 安装失败", "需要管理员权限来安装证书和 MSIX。\n\n"+err.Error(), true)
			} else {
				writeFailure(err)
			}
		}
		return
	}
	if err := install(); err != nil {
		if !silent {
			messageBox("Soppty 安装失败", err.Error(), true)
		} else {
			writeFailure(err)
			os.Exit(1)
		}
		return
	}
	if !silent {
		messageBox("Soppty 已安装", "Soppty 已安装完成。\n\n可以从开始菜单启动。之后的版本会在应用内自动更新，不再需要安装证书。", false)
	}
}

func elevate(silent bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, _ := windows.UTF16PtrFromString(exe)
	args := "--elevated"
	if silent {
		args += " --silent"
	}
	params, _ := windows.UTF16PtrFromString(args)
	if err := windows.ShellExecute(0, verb, file, params, nil, windows.SW_SHOWNORMAL); err != nil {
		return fmt.Errorf("启动管理员安装程序失败: %w", err)
	}
	return nil
}

func install() error {
	dir, err := os.MkdirTemp("", "soppty-setup-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	msixPath := filepath.Join(dir, "soppty.msix")
	certPath := filepath.Join(dir, "soppty.cer")
	if err := os.WriteFile(msixPath, msixPayload, 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(certPath, certPayload, 0o600); err != nil {
		return err
	}

	certutil := filepath.Join(os.Getenv("SystemRoot"), "System32", "certutil.exe")
	if output, err := run(certutil, "-addstore", "-f", "Root", certPath); err != nil {
		return fmt.Errorf("把安装证书加入本机受信任根失败:\n%s", strings.TrimSpace(output))
	}
	// TrustedPeople is not required for the package manager, but it is the
	// store some Windows versions consult first for a sideloaded package.
	if output, err := run(certutil, "-addstore", "-f", "TrustedPeople", certPath); err != nil {
		return fmt.Errorf("把安装证书加入受信任的人失败:\n%s", strings.TrimSpace(output))
	}

	powershell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	script := "Add-AppxPackage -Path " + psQuote(msixPath) + " -ForceApplicationShutdown -ErrorAction Stop"
	output, err := run(powershell, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
	if err != nil {
		text := strings.TrimSpace(output)
		if strings.Contains(text, "0x80073CFB") || strings.Contains(strings.ToLower(text), "already installed") {
			return nil // the same version is already on the machine
		}
		return fmt.Errorf("安装 MSIX 失败:\n%s", text)
	}
	return nil
}

func run(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func psQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func messageBox(title, text string, isError bool) {
	user32 := windows.NewLazySystemDLL("user32.dll")
	box := user32.NewProc("MessageBoxW")
	titleText, _ := windows.UTF16PtrFromString(title)
	bodyText, _ := windows.UTF16PtrFromString(text)
	flags := uintptr(0x00000040) // MB_ICONINFORMATION
	if isError {
		flags = 0x00000010 // MB_ICONERROR
	}
	box.Call(0, uintptr(unsafe.Pointer(bodyText)), uintptr(unsafe.Pointer(titleText)), flags)
}

func writeFailure(err error) {
	path := filepath.Join(os.TempDir(), "soppty-setup-error.txt")
	_ = os.WriteFile(path, []byte(err.Error()), 0o600)
}
