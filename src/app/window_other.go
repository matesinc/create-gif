//go:build !windows

package main

import (
	_ "embed"
	"os"
	"os/exec"
	"runtime"
)

//go:embed window.js
var windowScript string

const installLine = "curl -fsSL https://raw.githubusercontent.com/matesinc/create-gif/" + channel + "/install.sh | bash"

func hide(*exec.Cmd) {}

// openWindow shows the page in a plain Mac window. If that fails, it uses the browser.
func openWindow(url, tmp string, closed func()) func() {
	if runtime.GOOS != "darwin" {
		return func() {}
	}
	c := exec.Command("/usr/bin/osascript", "-l", "JavaScript", "-e", windowScript, url)
	c.Stderr = os.Stderr
	if c.Start() != nil {
		exec.Command("/usr/bin/open", url).Run()
		return func() {}
	}
	go func() {
		if c.Wait() != nil {
			exec.Command("/usr/bin/open", url).Run()
			return
		}
		closed()
	}()
	return func() { c.Process.Kill() }
}

func alert(msg string) {
	os.Stderr.WriteString(msg + "\n")
	exec.Command("/usr/bin/osascript", "-e", `on run argv
tell current application to activate
display dialog (item 1 of argv) with title "Create GIF" buttons {"OK"} default button 1 with icon caution
end run`, msg).Run()
}
