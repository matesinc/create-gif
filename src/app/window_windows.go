package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

const installLine = "irm https://raw.githubusercontent.com/matesinc/create-gif/" + channel + "/windows/install.ps1 | iex"

func hide(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }

// openWindow uses Microsoft Edge without its browser controls. Edge comes with Windows.
func openWindow(url, tmp string, closed func()) func() {
	for _, v := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		edge := filepath.Join(os.Getenv(v), "Microsoft", "Edge", "Application", "msedge.exe")
		if _, err := os.Stat(edge); err != nil {
			continue
		}
		c := exec.Command(edge, "--app="+url, "--window-size=960,700", "--no-first-run", "--no-default-browser-check",
			"--disable-extensions", "--disable-sync", "--user-data-dir="+filepath.Join(tmp, "edge"))
		if c.Start() == nil {
			return func() {
				k := exec.Command("taskkill", "/T", "/F", "/PID", itoa(c.Process.Pid))
				hide(k)
				k.Run()
				c.Wait()
			}
		}
	}
	exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	return func() {}
}

func alert(msg string) {
	m, _ := syscall.UTF16PtrFromString(msg)
	t, _ := syscall.UTF16PtrFromString("Create GIF")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x30|0x10000)
}

func itoa(n int) string {
	s := ""
	for ; n > 0; n /= 10 {
		s = string(rune('0'+n%10)) + s
	}
	return s
}
