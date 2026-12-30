package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"sync"

	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

// Image is one source image, upright and in sRGB.
type Image struct {
	*image.NRGBA
	Alpha bool
}

type Look struct {
	Width  int // 0 = as the first image; never enlarges
	Colors int
	Dither float32 // 0 to 1
}

// frames quantises the images, in order. Pixels that do not change are left out of later frames.
func frames(ims []Image, k Look) *gif.GIF {
	first := ims[0].Rect
	w, h := first.Dx(), first.Dy()
	if k.Width > 0 && k.Width < w {
		h = max(1, int(math.Round(float64(h)*float64(k.Width)/float64(w))))
		w = k.Width
	}
	alpha := false
	for _, m := range ims {
		alpha = alpha || m.Alpha
	}
	sized := make([]*image.NRGBA, len(ims))
	each(len(ims), func(i int) {
		sized[i] = fit(ims[i].NRGBA, w, h)
		if !alpha {
			if sized[i] == ims[i].NRGBA && !sized[i].Opaque() {
				c := *sized[i]
				c.Pix = append([]byte{}, c.Pix...)
				sized[i] = &c
			}
			onWhite(sized[i])
		}
	})
	skips := make([][]bool, len(ims))
	shown := make([]byte, w*h*4) // source value that last painted each pixel
	for i, f := range sized {
		skip := make([]bool, w*h)
		for p := range skip {
			o := p * 4
			if alpha {
				skip[p] = f.Pix[o+3] < 128
			} else if i > 0 && near(f.Pix[o:o+3], shown[o:o+3], 2) {
				skip[p] = true
			} else {
				copy(shown[o:o+3], f.Pix[o:o+3])
			}
		}
		skips[i] = skip
	}
	g := &gif.GIF{Image: make([]*image.Paletted, len(ims)), Delay: make([]int, len(ims)), Disposal: make([]byte, len(ims))}
	each(len(ims), func(i int) {
		g.Image[i] = quantize(sized[i], skips[i], k.Colors, k.Dither)
		g.Delay[i] = 50
		g.Disposal[i] = gif.DisposalNone
		if alpha {
			g.Disposal[i] = gif.DisposalBackground
		}
	})
	return g
}

// each runs f for 0..n-1 on the available processors.
func each(n int, f func(int)) {
	var wg sync.WaitGroup
	slots := make(chan bool, runtime.NumCPU())
	for i := 0; i < n; i++ {
		wg.Add(1)
		slots <- true
		go func() { defer func() { <-slots; wg.Done() }(); f(i) }()
	}
	wg.Wait()
}

func near(a, b []byte, t int) bool {
	for i := range a {
		d := int(a[i]) - int(b[i])
		if d > t || d < -t {
			return false
		}
	}
	return true
}

// ---------- loading ----------

func load(p string) (Image, error) {
	data, err := os.ReadFile(p)
	if err != nil {
		return Image{}, err
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		// HEIC, AVIF, PSD and other formats macOS can read: convert with the built-in sips
		dir, e := os.MkdirTemp("", "mkgif")
		if e != nil {
			return Image{}, e
		}
		defer os.RemoveAll(dir)
		t := filepath.Join(dir, "x.tiff")
		if e := exec.Command("/usr/bin/sips", "-s", "format", "tiff", p, "--out", t).Run(); e != nil {
			return Image{}, err
		}
		if data, e = os.ReadFile(t); e != nil {
			return Image{}, err
		}
		if src, _, e = image.Decode(bytes.NewReader(data)); e != nil {
			return Image{}, err
		}
	}
	icc, orient := metadata(data)
	b := src.Bounds()
	im := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(im, im.Rect, src, b.Min, draw.Src)
	toSRGB(im, icc)
	return Image{rotate(im, orient), !im.Opaque()}, nil
}

func metadata(d []byte) (icc []byte, orient int) {
	orient = 1
	exif := func(b []byte) {
		if o, i := tiffTags(b); o > 0 || i != nil {
			if o > 0 {
				orient = o
			}
			if i != nil {
				icc = i
			}
		}
	}
	switch {
	case bytes.HasPrefix(d, []byte("\xff\xd8")):
		for p := 2; p+4 <= len(d) && d[p] == 0xff; {
			m := d[p+1]
			if m == 0xff {
				p++
				continue
			}
			n := int(d[p+2])<<8 | int(d[p+3])
			if m == 0xda || n < 2 || p+2+n > len(d) {
				break
			}
			s := d[p+4 : p+2+n]
			if m == 0xe1 && bytes.HasPrefix(s, []byte("Exif\x00\x00")) {
				exif(s[6:])
			}
			if m == 0xe2 && bytes.HasPrefix(s, []byte("ICC_PROFILE\x00")) && len(s) > 14 {
				icc = append(icc, s[14:]...)
			}
			p += 2 + n
		}
	case bytes.HasPrefix(d, []byte("\x89PNG")):
		for p := 8; p+12 <= len(d); {
			n := int(binary.BigEndian.Uint32(d[p:]))
			if n < 0 || p+12+n > len(d) {
				break
			}
			s := d[p+8 : p+8+n]
			switch string(d[p+4 : p+8]) {
			case "iCCP":
				if z := bytes.IndexByte(s, 0); z >= 0 && z+2 < len(s) {
					if r, e := zlib.NewReader(bytes.NewReader(s[z+2:])); e == nil {
						icc, _ = io.ReadAll(r)
					}
				}
			case "eXIf":
				exif(s)
			}
			p += 12 + n
		}
	case len(d) > 12 && string(d[:4]) == "RIFF" && string(d[8:12]) == "WEBP":
		for p := 12; p+8 <= len(d); {
			n := int(binary.LittleEndian.Uint32(d[p+4:]))
			if n < 0 || p+8+n > len(d) {
				break
			}
			s := d[p+8 : p+8+n]
			switch string(d[p : p+4]) {
			case "ICCP":
				icc = s
			case "EXIF":
				exif(bytes.TrimPrefix(s, []byte("Exif\x00\x00")))
			}
			p += 8 + n + n&1
		}
	case bytes.HasPrefix(d, []byte("II*\x00")), bytes.HasPrefix(d, []byte("MM\x00*")):
		exif(d)
	}
	return
}

// tiffTags reads orientation (274) and ICC profile (34675) from the first IFD.
func tiffTags(b []byte) (orient int, icc []byte) {
	if len(b) < 8 {
		return
	}
	var bo binary.ByteOrder = binary.LittleEndian
	if b[0] == 'M' {
		bo = binary.BigEndian
	}
	p := int(bo.Uint32(b[4:]))
	if p < 0 || p+2 > len(b) {
		return
	}
	for n, q := int(bo.Uint16(b[p:])), p+2; n > 0 && q+12 <= len(b); n, q = n-1, q+12 {
		switch bo.Uint16(b[q:]) {
		case 274:
			if o := int(bo.Uint16(b[q+8:])); o >= 1 && o <= 8 {
				orient = o
			}
		case 34675:
			l, o := int(bo.Uint32(b[q+4:])), int(bo.Uint32(b[q+8:]))
			if l > 0 && o > 0 && o+l <= len(b) {
				icc = b[o : o+l]
			}
		}
	}
	return
}

func rotate(s *image.NRGBA, o int) *image.NRGBA {
	if o <= 1 {
		return s
	}
	w, h := s.Rect.Dx(), s.Rect.Dy()
	W, H := w, h
	if o >= 5 {
		W, H = h, w
	}
	d := image.NewNRGBA(image.Rect(0, 0, W, H))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var X, Y int
			switch o {
			case 2:
				X, Y = w-1-x, y
			case 3:
				X, Y = w-1-x, h-1-y
			case 4:
				X, Y = x, h-1-y
			case 5:
				X, Y = y, x
			case 6:
				X, Y = h-1-y, x
			case 7:
				X, Y = h-1-y, w-1-x
			case 8:
				X, Y = y, w-1-x
			}
			copy(d.Pix[d.PixOffset(X, Y):][:4], s.Pix[s.PixOffset(x, y):][:4])
		}
	}
	return d
}

// ---------- colour: matrix ICC profiles (Display P3, Adobe RGB) to sRGB ----------

func toSRGB(im *image.NRGBA, icc []byte) {
	if len(icc) < 132 || string(icc[16:20]) != "RGB " {
		return
	}
	tag := func(name string) []byte {
		n := int(binary.BigEndian.Uint32(icc[128:]))
		for i, p := 0, 132; i < n && p+12 <= len(icc); i, p = i+1, p+12 {
			if string(icc[p:p+4]) == name {
				o, l := int(binary.BigEndian.Uint32(icc[p+4:])), int(binary.BigEndian.Uint32(icc[p+8:]))
				if o >= 0 && l >= 12 && o+l <= len(icc) {
					return icc[o : o+l]
				}
			}
		}
		return nil
	}
	s15 := func(b []byte) float64 { return float64(int32(binary.BigEndian.Uint32(b))) / 65536 }
	var m [3][3]float64
	var lut [3][256]float64
	for c, k := range []string{"r", "g", "b"} {
		x, t := tag(k+"XYZ"), tag(k+"TRC")
		if len(x) < 20 || t == nil {
			return
		}
		for r := 0; r < 3; r++ {
			m[r][c] = s15(x[8+4*r:])
		}
		f := curve(t, s15)
		if f == nil {
			return
		}
		for i := range lut[c] {
			lut[c][i] = f(float64(i) / 255)
		}
	}
	// XYZ (D50) to linear sRGB
	inv := [3][3]float64{{3.1338561, -1.6168667, -0.4906146}, {-0.9787684, 1.9161415, 0.0334540}, {0.0719453, -0.2289914, 1.4052427}}
	var t [3][3]float64
	same := true
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			for k := 0; k < 3; k++ {
				t[r][c] += inv[r][k] * m[k][c]
			}
			want := 0.0
			if r == c {
				want = 1
			}
			same = same && math.Abs(t[r][c]-want) < 0.005
		}
	}
	for i := 0; i < 256 && same; i++ {
		same = math.Abs(encode(lut[0][i])*255-float64(i)) < 1.5
	}
	if same {
		return
	}
	var enc [4097]byte
	for i := range enc {
		enc[i] = byte(math.Round(encode(float64(i)/4096) * 255))
	}
	out := func(v float64) byte {
		v = math.Max(0, math.Min(1, v))
		if v < 0.02 {
			return byte(math.Round(encode(v) * 255))
		}
		return enc[int(v*4096+0.5)]
	}
	for p := 0; p < len(im.Pix); p += 4 {
		a, b, c := lut[0][im.Pix[p]], lut[1][im.Pix[p+1]], lut[2][im.Pix[p+2]]
		for r := 0; r < 3; r++ {
			im.Pix[p+r] = out(t[r][0]*a + t[r][1]*b + t[r][2]*c)
		}
	}
}

func encode(v float64) float64 {
	if v <= 0.0031308 {
		return 12.92 * v
	}
	return 1.055*math.Pow(v, 1/2.4) - 0.055
}

func curve(t []byte, s15 func([]byte) float64) func(float64) float64 {
	switch string(t[:4]) {
	case "curv":
		n := int(binary.BigEndian.Uint32(t[8:]))
		if n == 0 {
			return func(x float64) float64 { return x }
		}
		if n < 0 || len(t) < 12+2*n {
			return nil
		}
		at := func(i int) float64 { return float64(binary.BigEndian.Uint16(t[12+2*i:])) }
		if n == 1 {
			g := at(0) / 256
			return func(x float64) float64 { return math.Pow(x, g) }
		}
		return func(x float64) float64 {
			f := x * float64(n-1)
			i := min(int(f), n-2)
			return (at(i) + (at(i+1)-at(i))*(f-float64(i))) / 65535
		}
	case "para":
		k := int(binary.BigEndian.Uint16(t[8:]))
		if k > 4 {
			return nil
		}
		n := []int{1, 3, 4, 5, 7}[k]
		if len(t) < 12+4*n {
			return nil
		}
		var v [7]float64
		for i := 0; i < n; i++ {
			v[i] = s15(t[12+4*i:])
		}
		g, a, b, c, d, e, f := v[0], v[1], v[2], v[3], v[4], v[5], v[6]
		return func(x float64) float64 {
			switch k {
			case 0:
				return math.Pow(x, g)
			case 1, 2:
				o := 0.0
				if k == 2 {
					o = c
				}
				if a != 0 && x >= -b/a {
					return math.Pow(a*x+b, g) + o
				}
				return o
			}
			if x >= d {
				return math.Pow(a*x+b, g) + e
			}
			return c*x + f
		}
	}
	return nil
}

// ---------- geometry ----------

// fit scales to fit inside w x h, centred, leaving any spare area transparent.
func fit(s *image.NRGBA, w, h int) *image.NRGBA {
	sw, sh := s.Rect.Dx(), s.Rect.Dy()
	if sw == w && sh == h {
		return s
	}
	k := math.Min(float64(w)/float64(sw), float64(h)/float64(sh))
	dw, dh := max(1, int(math.Round(float64(sw)*k))), max(1, int(math.Round(float64(sh)*k)))
	d := image.NewNRGBA(image.Rect(0, 0, w, h))
	x, y := (w-dw)/2, (h-dh)/2
	draw.CatmullRom.Scale(d, image.Rect(x, y, x+dw, y+dh), s, s.Rect, draw.Src, nil)
	return d
}

func onWhite(im *image.NRGBA) {
	for p := 0; p < len(im.Pix); p += 4 {
		a := int(im.Pix[p+3])
		if a == 255 {
			continue
		}
		for c := 0; c < 3; c++ {
			im.Pix[p+c] = byte((int(im.Pix[p+c])*a + 255*(255-a) + 127) / 255)
		}
		im.Pix[p+3] = 255
	}
}

// ---------- palette and dithering ----------

type entry struct {
	c [3]float64
	n float64
}

func quantize(im *image.NRGBA, skip []bool, colors int, strength float32) *image.Paletted {
	hist := map[uint32]int{}
	clear, total := false, 0
	for p, s := range skip {
		if s {
			clear = true
			continue
		}
		o := p * 4
		hist[uint32(im.Pix[o])<<16|uint32(im.Pix[o+1])<<8|uint32(im.Pix[o+2])]++
		total++
	}
	limit := min(256, max(4, colors))
	if clear {
		limit--
	}
	type kv struct {
		k uint32
		n int
	}
	list := make([]kv, 0, len(hist))
	for k, n := range hist {
		list = append(list, kv{k, n})
	}
	sort.Slice(list, func(a, b int) bool {
		if list[a].n != list[b].n {
			return list[a].n > list[b].n
		}
		return list[a].k < list[b].k
	})
	rgb := func(k uint32) [3]float64 {
		return [3]float64{float64(k >> 16), float64(k >> 8 & 255), float64(k & 255)}
	}
	var pal [][3]float64
	exact := map[uint32]uint8{}
	fixed := 0
	// keep flat colours (brand colours, white backgrounds) exact
	for _, e := range list {
		if len(list) > limit && (fixed >= limit*3/16 || float64(e.n) < 0.004*float64(total)) {
			break
		}
		exact[e.k] = uint8(fixed)
		pal = append(pal, rgb(e.k))
		fixed++
	}
	if fixed < len(list) {
		bins := map[uint32]*entry{}
		var es []*entry
		for _, e := range list[fixed:] {
			b := e.k >> 2 & 0x3f3f3f
			t := bins[b]
			if t == nil {
				t = &entry{}
				bins[b] = t
				es = append(es, t)
			}
			c := rgb(e.k)
			for i := range c {
				t.c[i] += c[i] * float64(e.n)
			}
			t.n += float64(e.n)
		}
		for _, t := range es {
			for i := range t.c {
				t.c[i] /= t.n
			}
		}
		pal = append(pal, medianCut(es, limit-fixed)...)
		refine(pal, fixed, es)
	}
	cp := make(color.Palette, 0, 256)
	for _, c := range pal {
		cp = append(cp, color.NRGBA{clamp(c[0]), clamp(c[1]), clamp(c[2]), 255})
	}
	blank := uint8(len(cp))
	if clear || len(cp) == 0 {
		cp = append(cp, color.NRGBA{})
	}
	w, h := im.Rect.Dx(), im.Rect.Dy()
	out := image.NewPaletted(im.Rect, cp)
	cache := make([]int16, 1<<21)
	cur, next := make([][3]float32, w+2), make([][3]float32, w+2)
	for y := 0; y < h; y++ {
		x, end, dir := 0, w, 1
		if y&1 == 1 {
			x, end, dir = w-1, -1, -1
		}
		for ; x != end; x += dir {
			p := y*w + x
			if skip[p] {
				out.Pix[p] = blank
				continue
			}
			o := p * 4
			r, g, b := im.Pix[o], im.Pix[o+1], im.Pix[o+2]
			if i, ok := exact[uint32(r)<<16|uint32(g)<<8|uint32(b)]; ok {
				out.Pix[p] = i
				continue
			}
			e := cur[x+1]
			v := [3]float64{float64(r) + float64(e[0]), float64(g) + float64(e[1]), float64(b) + float64(e[2])}
			key := int(clamp(v[0])>>1)<<14 | int(clamp(v[1])>>1)<<7 | int(clamp(v[2])>>1)
			i := int(cache[key]) - 1
			if i < 0 {
				i = nearest(pal, [3]float64{float64(clamp(v[0])), float64(clamp(v[1])), float64(clamp(v[2]))})
				cache[key] = int16(i + 1)
			}
			out.Pix[p] = uint8(i)
			for c := 0; c < 3; c++ {
				d := float32(math.Max(-48, math.Min(48, v[c]-pal[i][c]))) * strength / 16
				cur[x+1+dir][c] += d * 7
				next[x+1-dir][c] += d * 3
				next[x+1][c] += d * 5
				next[x+1+dir][c] += d
			}
		}
		cur, next = next, cur
		for i := range next {
			next[i] = [3]float32{}
		}
	}
	return out
}

func clamp(v float64) uint8 { return uint8(math.Max(0, math.Min(255, math.Round(v)))) }

func dist(a, b [3]float64) float64 {
	r, g, l := a[0]-b[0], a[1]-b[1], a[2]-b[2]
	return 2*r*r + 4*g*g + 3*l*l
}

func nearest(pal [][3]float64, c [3]float64) int {
	best, bi := math.MaxFloat64, 0
	for i, p := range pal {
		if d := dist(p, c); d < best {
			best, bi = d, i
		}
	}
	return bi
}

func medianCut(es []*entry, k int) [][3]float64 {
	type box struct {
		e    []*entry
		mean [3]float64
		v    float64
		ax   int
	}
	mk := func(e []*entry) box {
		b := box{e: e}
		n, sq := 0.0, [3]float64{}
		for _, t := range e {
			n += t.n
			for i := range t.c {
				b.mean[i] += t.c[i] * t.n
				sq[i] += t.c[i] * t.c[i] * t.n
			}
		}
		for i := range sq {
			b.mean[i] /= n
			v := (sq[i] - b.mean[i]*b.mean[i]*n) * []float64{2, 4, 3}[i]
			if v > b.v {
				b.v, b.ax = v, i
			}
		}
		if len(e) < 2 {
			b.v = 0
		}
		return b
	}
	boxes := []box{mk(es)}
	for len(boxes) < k {
		bi := 0
		for i := range boxes {
			if boxes[i].v > boxes[bi].v {
				bi = i
			}
		}
		b := boxes[bi]
		if b.v <= 0 {
			break
		}
		var lo, hi []*entry
		for _, t := range b.e {
			if t.c[b.ax] <= b.mean[b.ax] {
				lo = append(lo, t)
			} else {
				hi = append(hi, t)
			}
		}
		if len(lo) == 0 || len(hi) == 0 {
			boxes[bi].v = 0
			continue
		}
		boxes[bi] = mk(lo)
		boxes = append(boxes, mk(hi))
	}
	var out [][3]float64
	for _, b := range boxes {
		out = append(out, b.mean)
	}
	return out
}

// refine runs a few k-means passes, leaving the first `fixed` colours alone.
func refine(pal [][3]float64, fixed int, es []*entry) {
	for pass := 0; pass < 4; pass++ {
		sum := make([]entry, len(pal))
		for _, t := range es {
			i := nearest(pal, t.c)
			sum[i].n += t.n
			for c := range t.c {
				sum[i].c[c] += t.c[c] * t.n
			}
		}
		for i := fixed; i < len(pal); i++ {
			if sum[i].n > 0 {
				for c := range pal[i] {
					pal[i][c] = sum[i].c[c] / sum[i].n
				}
			}
		}
	}
}
