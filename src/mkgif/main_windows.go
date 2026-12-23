// Create GIF for Windows: opened from Send to, with the selected images as arguments.
package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"unicode"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

const (
	title = "Create GIF (beta)"
	lossy = 30 // 0 = lossless and larger, higher = smaller and rougher
)

func main() {
	runtime.LockOSThread()
	paths := append([]string{}, os.Args[1:]...)
	if len(paths) < 2 {
		walk.MsgBox(nil, title, "Select at least two images in File Explorer, then right-click and choose Send to > Create GIF.", walk.MsgBoxIconInformation)
		return
	}
	// Explorer does not keep the click order, so start in name order and let people move frames
	sort.SliceStable(paths, func(a, b int) bool { return naturalLess(filepath.Base(paths[a]), filepath.Base(paths[b])) })

	var dlg *walk.Dialog
	var list *walk.ListBox
	var secs *walk.LineEdit
	var ok, cancel, up, down *walk.PushButton
	var status *walk.Label

	names := func() []string {
		n := make([]string, len(paths))
		for i, p := range paths {
			n[i] = fmt.Sprintf("%d.  %s", i+1, filepath.Base(p))
		}
		return n
	}
	move := func(by int) {
		i := list.CurrentIndex()
		j := i + by
		if i < 0 || j < 0 || j >= len(paths) {
			return
		}
		paths[i], paths[j] = paths[j], paths[i]
		list.SetModel(names())
		list.SetCurrentIndex(j)
	}
	create := func() {
		delay, err := parseSeconds(secs.Text())
		if err != nil {
			walk.MsgBox(dlg, title, err.Error(), walk.MsgBoxIconWarning)
			secs.SetFocus()
			return
		}
		saveSeconds(secs.Text())
		for _, w := range []walk.Widget{ok, cancel, up, down, list, secs} {
			w.SetEnabled(false)
		}
		status.SetText("Creating the GIF...")
		go func() {
			out, size, err := makeGIF(paths, delay)
			dlg.Synchronize(func() {
				if err != nil {
					walk.MsgBox(dlg, title, err.Error(), walk.MsgBoxIconWarning)
					for _, w := range []walk.Widget{ok, cancel, up, down, list, secs} {
						w.SetEnabled(true)
					}
					status.SetText("")
					return
				}
				walk.MsgBox(dlg, title, fmt.Sprintf("GIF created: %s\n%d frames, %s", filepath.Base(out), len(paths), size), walk.MsgBoxIconInformation)
				dlg.Accept()
			})
		}()
	}

	_, err := Dialog{
		AssignTo:      &dlg,
		Title:         title,
		MinSize:       Size{Width: 440, Height: 420},
		DefaultButton: &ok,
		CancelButton:  &cancel,
		Font:          Font{Family: "Segoe UI", PointSize: 10},
		Layout:        VBox{},
		Children: []Widget{
			Label{Text: "Frame order. Select an image, then move it up or down."},
			Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{
				ListBox{AssignTo: &list, Model: names(), MinSize: Size{Width: 290, Height: 200}},
				Composite{Layout: VBox{MarginsZero: true}, Children: []Widget{
					PushButton{AssignTo: &up, Text: "Move up", OnClicked: func() { move(-1) }},
					PushButton{AssignTo: &down, Text: "Move down", OnClicked: func() { move(1) }},
					VSpacer{},
				}},
			}},
			Label{Text: "Seconds per frame (decimals are fine, for example 0.75)"},
			LineEdit{AssignTo: &secs, Text: loadSeconds()},
			Label{AssignTo: &status},
			Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{
				HSpacer{},
				PushButton{AssignTo: &cancel, Text: "Cancel", OnClicked: func() { dlg.Cancel() }},
				PushButton{AssignTo: &ok, Text: "Create GIF", OnClicked: create},
			}},
		},
	}.Run(nil)
	if err != nil {
		walk.MsgBox(nil, title, "Create GIF could not start: "+err.Error(), walk.MsgBoxIconError)
	}
}

func parseSeconds(s string) (int, error) {
	v, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(s), ",", "."), 64)
	d := math.Round(v * 100)
	if err != nil || !(d >= 2 && d <= 65535) {
		return 0, fmt.Errorf("Please enter a number of seconds from 0.02 to 655.")
	}
	return int(d), nil
}

func makeGIF(paths []string, delay int) (out, size string, err error) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	tmp, err := os.MkdirTemp("", "creategif")
	if err != nil {
		return
	}
	defer os.RemoveAll(tmp)
	raw, small := filepath.Join(tmp, "raw.gif"), filepath.Join(tmp, "out.gif")
	if err = build(paths, delay, raw); err != nil {
		return
	}
	c := exec.Command(filepath.Join(filepath.Dir(exe), "gifsicle.exe"), "--no-warnings", "-O3", fmt.Sprintf("--lossy=%d", lossy), "--loopcount=forever", raw, "-o", small)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if msg, e := c.CombinedOutput(); e != nil {
		err = fmt.Errorf("Could not compress the GIF: %v %s", e, msg)
		return
	}
	data, err := os.ReadFile(small)
	if err != nil {
		return
	}
	stem := strings.TrimSuffix(paths[0], filepath.Ext(paths[0])) + "_animation"
	for n := 1; ; n++ { // never overwrite a file
		out = stem + ".gif"
		if n > 1 {
			out = fmt.Sprintf("%s_%d.gif", stem, n)
		}
		f, e := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if os.IsExist(e) {
			continue
		}
		if e != nil {
			err = fmt.Errorf("Could not save to that folder: %v", e)
			return
		}
		_, err = f.Write(data)
		if e := f.Close(); err == nil {
			err = e
		}
		break
	}
	size = fmt.Sprintf("%d KB", (len(data)+999)/1000)
	if len(data) >= 1000000 {
		size = fmt.Sprintf("%.1f MB", float64(len(data))/1e6)
	}
	return
}

func secondsFile() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "MATES", "Create GIF", "seconds.txt")
}

func loadSeconds() string {
	if b, err := os.ReadFile(secondsFile()); err == nil {
		if s := strings.TrimSpace(string(b)); s != "" && len(s) < 10 {
			return s
		}
	}
	return "0.5"
}

func saveSeconds(s string) { os.WriteFile(secondsFile(), []byte(strings.TrimSpace(s)), 0o644) }

// naturalLess sorts image-2 before image-10.
func naturalLess(a, b string) bool {
	x, y := []rune(strings.ToLower(a)), []rune(strings.ToLower(b))
	i, j := 0, 0
	for i < len(x) && j < len(y) {
		if unicode.IsDigit(x[i]) && unicode.IsDigit(y[j]) {
			p, q := i, j
			for i < len(x) && unicode.IsDigit(x[i]) {
				i++
			}
			for j < len(y) && unicode.IsDigit(y[j]) {
				j++
			}
			m, n := strings.TrimLeft(string(x[p:i]), "0"), strings.TrimLeft(string(y[q:j]), "0")
			if len(m) != len(n) {
				return len(m) < len(n)
			}
			if m != n {
				return m < n
			}
			continue
		}
		if x[i] != y[j] {
			return x[i] < y[j]
		}
		i, j = i+1, j+1
	}
	return len(x)-i < len(y)-j
}
