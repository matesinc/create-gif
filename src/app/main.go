// Create GIF: opens a small window for the selected images and saves a looping GIF next to the first one.
// The window is a local page, served only to this computer and only while the window is open.
package main

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/image/draw"
)

const version = "2.0-test1"

//go:embed ui.html
var page []byte

type preset struct {
	Colors, Lossy int
	Dither        float32
}

// best, balanced, smallest
var presets = []preset{{256, 30, 0.8}, {128, 60, 0.5}, {64, 80, 0.15}}

type request struct {
	Order   []int
	Seconds float64
	Width   int
	Quality int // 0 best, 1 balanced, 2 smallest, 3 custom
	Colors  int
	Lossy   int
	Dither  bool
	KeepKB  int
}

type result struct {
	ID, W, H, KB, Quality int
	Over                  bool
	Data                  []byte `json:"-"`
	First                 int    `json:"-"`
}

type app struct {
	paths []string
	ims   []Image
	mu    sync.Mutex // one render at a time
	want  int64
	wmu   sync.Mutex
	raw   map[string][]byte
	last  *result
	n     int
	tmp   string
	open  int
	idle  *time.Timer
	quit  chan bool
	once  sync.Once
}

func main() {
	paths := os.Args[1:]
	serveOnly := len(paths) > 0 && paths[0] == "--serve"
	if serveOnly {
		paths = paths[1:]
	}
	if len(paths) < 2 {
		alert("Select at least two images to make a GIF.")
		return
	}
	if runtime.GOOS == "windows" {
		// Explorer does not keep the click order, so start in name order
		sort.SliceStable(paths, func(a, b int) bool { return naturalLess(filepath.Base(paths[a]), filepath.Base(paths[b])) })
	}
	a := &app{paths: paths, ims: make([]Image, len(paths)), raw: map[string][]byte{}, quit: make(chan bool)}
	errs := make([]error, len(paths))
	each(len(paths), func(i int) { a.ims[i], errs[i] = load(paths[i]) })
	for i, err := range errs {
		if err != nil {
			alert("Could not read this image: " + filepath.Base(paths[i]))
			return
		}
	}
	var err error
	if a.tmp, err = os.MkdirTemp("", "creategif"); err != nil {
		alert("Could not create a temporary folder.")
		return
	}
	defer os.RemoveAll(a.tmp)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		alert("Could not open the window: " + err.Error())
		return
	}
	b := make([]byte, 16)
	rand.Read(b)
	base := "/" + hex.EncodeToString(b) + "/"
	host := ln.Addr().String()
	go http.Serve(ln, a.routes(base, host))
	url := "http://" + host + base
	if serveOnly {
		fmt.Println(url)
	} else {
		stop := openWindow(url, a.tmp, a.close)
		defer stop()
	}
	a.idle = time.AfterFunc(60*time.Second, a.close) // the window never appeared
	<-a.quit
	time.Sleep(200 * time.Millisecond)
}

func (a *app) close() { a.once.Do(func() { close(a.quit) }) }

func (a *app) routes(base, host string) http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET "+base+"{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	m.HandleFunc("GET "+base+"info", func(w http.ResponseWriter, r *http.Request) {
		type f struct {
			Name string
			W, H int
		}
		var fs []f
		for i, p := range a.paths {
			fs = append(fs, f{filepath.Base(p), a.ims[i].Rect.Dx(), a.ims[i].Rect.Dy()})
		}
		reply(w, map[string]any{"Files": fs, "Settings": loadSettings(), "Version": version, "Windows": runtime.GOOS == "windows"})
	})
	m.HandleFunc("GET "+base+"thumb/{i}", func(w http.ResponseWriter, r *http.Request) {
		i, err := strconv.Atoi(r.PathValue("i"))
		if err != nil || i < 0 || i >= len(a.ims) {
			http.NotFound(w, r)
			return
		}
		s := a.ims[i]
		k := math.Min(1, 160/float64(max(s.Rect.Dx(), s.Rect.Dy())))
		d := image.NewNRGBA(image.Rect(0, 0, max(1, int(float64(s.Rect.Dx())*k)), max(1, int(float64(s.Rect.Dy())*k))))
		draw.ApproxBiLinear.Scale(d, d.Rect, s, s.Rect, draw.Src, nil)
		onWhite(d)
		w.Header().Set("Content-Type", "image/jpeg")
		jpeg.Encode(w, d, &jpeg.Options{Quality: 85})
	})
	m.HandleFunc("POST "+base+"render", func(w http.ResponseWriter, r *http.Request) {
		var q request
		if json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&q) != nil {
			http.Error(w, "bad request", 400)
			return
		}
		res, err := a.render(q)
		if err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		reply(w, res)
	})
	m.HandleFunc("GET "+base+"gif/{id}", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		l := a.last
		a.mu.Unlock()
		if l == nil || strconv.Itoa(l.ID) != r.PathValue("id") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/gif")
		w.Write(l.Data)
	})
	m.HandleFunc("POST "+base+"save/{id}", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		l := a.last
		a.mu.Unlock()
		if l == nil || strconv.Itoa(l.ID) != r.PathValue("id") {
			http.Error(w, "The preview changed. Please try again.", 409)
			return
		}
		b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<16))
		if json.Valid(b) {
			saveSettings(b)
		}
		name, err := save(a.paths[l.First], l.Data)
		if err != nil {
			http.Error(w, "Could not save to that folder: "+err.Error(), 500)
			return
		}
		reply(w, map[string]string{"Name": name})
	})
	m.HandleFunc("POST "+base+"close", func(w http.ResponseWriter, r *http.Request) { a.close() })
	m.HandleFunc("GET "+base+"update", func(w http.ResponseWriter, r *http.Request) { reply(w, newer()) })
	// held open by the page; when the window goes away, so do we
	m.HandleFunc("GET "+base+"alive", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		w.(http.Flusher).Flush()
		a.wmu.Lock()
		a.open++
		a.idle.Stop()
		a.wmu.Unlock()
		<-r.Context().Done()
		a.wmu.Lock()
		if a.open--; a.open == 0 {
			a.idle.Reset(2 * time.Second)
		}
		a.wmu.Unlock()
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "forbidden", 403)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		m.ServeHTTP(w, r)
	})
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func (a *app) render(q request) (*result, error) {
	a.wmu.Lock()
	a.want++
	mine := a.want
	a.wmu.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()
	stale := func() bool { a.wmu.Lock(); defer a.wmu.Unlock(); return a.want != mine }
	if stale() {
		return nil, fmt.Errorf("superseded")
	}
	delay := int(math.Round(q.Seconds * 100))
	if delay < 2 || delay > 65535 {
		return nil, fmt.Errorf("Seconds must be from 0.02 to 655.")
	}
	used := map[int]bool{}
	for _, i := range q.Order {
		if i < 0 || i >= len(a.ims) || used[i] {
			return nil, fmt.Errorf("bad order")
		}
		used[i] = true
	}
	if len(q.Order) < 2 {
		return nil, fmt.Errorf("A GIF needs at least two images.")
	}
	levels := []int{q.Quality}
	if q.KeepKB > 0 {
		levels = []int{0, 1, 2}
	}
	var out []byte
	var err error
	level := 0
	for _, level = range levels {
		p := preset{q.Colors, max(0, min(200, q.Lossy)), 0.5}
		if level >= 0 && level < len(presets) {
			p = presets[level]
		}
		if !q.Dither {
			p.Dither = 0
		}
		if out, err = a.encode(q.Order, Look{q.Width, p.Colors, p.Dither}, p.Lossy, delay); err != nil {
			return nil, err
		}
		if stale() {
			return nil, fmt.Errorf("superseded")
		}
		if len(out) <= q.KeepKB*1000 {
			break
		}
	}
	c, err := gif.DecodeConfig(bytes.NewReader(out))
	if err != nil {
		return nil, err
	}
	a.n++
	a.last = &result{ID: a.n, W: c.Width, H: c.Height, KB: (len(out) + 999) / 1000, Quality: level,
		Over: q.KeepKB > 0 && len(out) > q.KeepKB*1000, Data: out, First: q.Order[0]}
	return a.last, nil
}

func (a *app) encode(order []int, k Look, lossy, delay int) ([]byte, error) {
	key := fmt.Sprint(order, k)
	raw := a.raw[key]
	if raw == nil {
		ims := make([]Image, len(order))
		for i, o := range order {
			ims[i] = a.ims[o]
		}
		if b := ims[0].Rect; b.Dx() > 65535 || b.Dy() > 65535 {
			return nil, fmt.Errorf("The first image is too large for a GIF.")
		}
		var buf bytes.Buffer
		if err := gif.EncodeAll(&buf, frames(ims, k)); err != nil {
			return nil, err
		}
		raw = buf.Bytes()
		if len(a.raw) > 12 {
			clear(a.raw)
		}
		a.raw[key] = raw
	}
	in, out := filepath.Join(a.tmp, "raw.gif"), filepath.Join(a.tmp, "out.gif")
	if err := os.WriteFile(in, raw, 0o600); err != nil {
		return nil, err
	}
	args := []string{"--no-warnings", "-O3", "--loopcount=forever"}
	if lossy > 0 {
		args = append(args, fmt.Sprintf("--lossy=%d", lossy))
	}
	c := exec.Command(gifsicle(), append(args, "--delay", strconv.Itoa(delay), in, "-o", out)...)
	hide(c)
	if msg, err := c.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("Could not compress the GIF: %v %s", err, msg)
	}
	return os.ReadFile(out)
}

func gifsicle() string {
	exe, _ := os.Executable()
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	name := "gifsicle-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name = "gifsicle.exe"
	}
	return filepath.Join(filepath.Dir(exe), name)
}

// save writes next to the first image and never replaces a file.
func save(first string, data []byte) (string, error) {
	stem := strings.TrimSuffix(first, filepath.Ext(first)) + "_animation"
	for n := 1; ; n++ {
		out := stem + ".gif"
		if n > 1 {
			out = fmt.Sprintf("%s_%d.gif", stem, n)
		}
		f, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.Write(data)
		if e := f.Close(); err == nil {
			err = e
		}
		return filepath.Base(out), err
	}
}

func settingsFile() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "MATES", "Create GIF", "settings.json")
}

func loadSettings() json.RawMessage {
	if b, err := os.ReadFile(settingsFile()); err == nil && json.Valid(b) {
		return b
	}
	return json.RawMessage("null")
}

func saveSettings(b []byte) {
	os.MkdirAll(filepath.Dir(settingsFile()), 0o755)
	os.WriteFile(settingsFile(), b, 0o644)
}

// newer asks GitHub which version is current. It sends nothing about the images.
func newer() map[string]any {
	c := http.Client{Timeout: 4 * time.Second}
	r, err := c.Get("https://raw.githubusercontent.com/matesinc/create-gif/" + channel + "/VERSION")
	if err != nil {
		return map[string]any{"Newer": false}
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(r.Body, 100))
	v := strings.TrimSpace(string(b))
	return map[string]any{"Newer": r.StatusCode == 200 && v != "" && v != version, "Install": installLine}
}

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
