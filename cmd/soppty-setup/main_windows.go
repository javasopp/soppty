//go:build windows && setupbundle

// Command soppty-setup is the one-click Windows installer. It carries the
// portable application payload and starts a hidden PowerShell host for the
// installer window. The user picks the install directory; nothing is written
// to the Windows package store and no certificate has to be trusted.
package main

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

//go:embed payload/soppty.zip
var payload []byte

//go:embed install.ps1
var installScript []byte

// version is replaced by the release build with -X main.version.
var version = "0.3.3"

func main() {
	self, err := os.Executable()
	if err != nil {
		fail(err)
	}
	uninstall := hasArg("--uninstall") || strings.EqualFold(filepath.Base(self), "uninstall.exe")
	silent := hasArg("--silent")
	dir := argValue("--dir")

	temp, err := os.MkdirTemp("", "soppty-setup-")
	if err != nil {
		fail(err)
	}
	defer os.RemoveAll(temp)
	payloadDir := filepath.Join(temp, "payload")
	if err := extract(payload, payloadDir); err != nil {
		fail(err)
	}
	scriptPath := filepath.Join(temp, "install.ps1")
	if err := os.WriteFile(scriptPath, installScript, 0o600); err != nil {
		fail(err)
	}
	launchFile := filepath.Join(temp, "launch.txt")

	powershell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	args := []string{
		"-NoProfile", "-NoLogo", "-STA", "-ExecutionPolicy", "Bypass", "-WindowStyle", "Hidden",
		"-File", scriptPath,
		"-PayloadDir", payloadDir,
		"-Version", version,
		"-SetupPath", self,
		"-LaunchFile", launchFile,
	}
	if dir != "" {
		args = append(args, "-Dir", dir)
	}
	if silent {
		args = append(args, "-Silent")
	}
	if uninstall {
		args = append(args, "-Uninstall")
	}
	cmd := exec.Command(powershell, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			os.Exit(exit.ExitCode())
		}
		fail(err)
	}
	// The wizard writes the executable here only on its finish page, after the
	// user closes it. Starting the app here keeps the installer window closed
	// before the main window appears.
	if target, err := os.ReadFile(launchFile); err == nil {
		exe := strings.TrimSpace(string(target))
		if exe != "" {
			launch := exec.Command(exe)
			launch.Dir = filepath.Dir(exe)
			_ = launch.Start()
		}
	}
}

func hasArg(name string) bool {
	for _, arg := range os.Args[1:] {
		if strings.EqualFold(arg, name) {
			return true
		}
	}
	return false
}

func argValue(name string) string {
	for i, arg := range os.Args[1:] {
		if strings.EqualFold(arg, name) && i+1 < len(os.Args)-1 {
			return os.Args[i+2]
		}
		if strings.HasPrefix(strings.ToLower(arg), strings.ToLower(name)+"=") {
			return arg[len(name)+1:]
		}
	}
	return ""
}

func extract(data []byte, dir string) error {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("读取安装包失败: %w", err)
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	for _, file := range reader.File {
		name := filepath.Clean(file.Name)
		if name == "." || filepath.IsAbs(name) || name == ".." || strings.HasPrefix(name, ".."+string(os.PathSeparator)) {
			return fmt.Errorf("安装包里有非法路径: %s", file.Name)
		}
		target := filepath.Join(root, name)
		if target != root && !strings.HasPrefix(target, root+string(os.PathSeparator)) {
			return fmt.Errorf("安装包里有越界路径: %s", file.Name)
		}
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		source, err := file.Open()
		if err != nil {
			return err
		}
		mode := file.Mode().Perm()
		if mode == 0 {
			mode = 0o644
		}
		destination, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
		if err != nil {
			source.Close()
			return err
		}
		_, copyErr := io.Copy(destination, source)
		closeErr := destination.Close()
		source.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func fail(err error) {
	title, _ := windows.UTF16PtrFromString("Soppty 安装程序")
	body, _ := windows.UTF16PtrFromString(err.Error())
	user32 := windows.NewLazySystemDLL("user32.dll")
	box := user32.NewProc("MessageBoxW")
	box.Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x10)
	os.Exit(1)
}
