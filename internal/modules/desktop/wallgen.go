package desktop

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// The built-in wallpapers are NOT embedded art: they are drawn from the
// Catppuccin Mocha palette with Go's image package, deterministically, when
// they are needed. The UI and README say so.

// BuiltinWallpapers lists the generated wallpapers (file names).
var BuiltinWallpapers = []string{
	"uwu-lavender-glow.png", "uwu-dark-purple-waves.png", "uwu-pastel-bokeh.png",
	"uwu-mocha-dusk.png", "uwu-midnight-grid.png", "uwu-pastel-stripes.png",
}

func isBuiltin(name string) bool {
	for _, b := range BuiltinWallpapers {
		if b == name {
			return true
		}
	}
	return false
}

func mix(a, b palette.RGB, t float64) color.RGBA {
	c := palette.Lerp(a, b, t)
	return color.RGBA{c.R, c.G, c.B, 255}
}

// GenerateWallpaper draws a built-in wallpaper at the given size.
func GenerateWallpaper(name string, w, h int) image.Image {
	m := palette.Mocha
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	fw, fh := float64(w), float64(h)
	seed := uint32(2463534242)
	rnd := func() float64 { // xorshift: deterministic, no math/rand state
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		return float64(seed%100000) / 100000
	}
	switch name {
	case "uwu-lavender-glow.png":
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				dx, dy := (float64(x)-fw*0.5)/fw, (float64(y)-fh*0.55)/fh
				d := math.Sqrt(dx*dx*1.6 + dy*dy*2.2)
				t := math.Max(0, 1-d*1.7)
				img.Set(x, y, mix(m.Base, m.Lavender, t*t*0.55))
			}
		}
	case "uwu-dark-purple-waves.png":
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				fx, fy := float64(x)/fw, float64(y)/fh
				v := math.Sin(fx*7+fy*3)*0.5 + math.Sin(fx*3-fy*6+1.3)*0.5
				c := mix(m.Crust, m.Surface0, 0.5+0.5*v*(0.4+fy*0.6))
				c2 := mix(m.Mantle, m.Mauve, math.Max(0, math.Sin(fx*5+fy*9)*0.5+0.5)*0.22*fy)
				img.Set(x, y, color.RGBA{uint8((int(c.R) + int(c2.R)) / 2), uint8((int(c.G) + int(c2.G)) / 2), uint8((int(c.B) + int(c2.B)) / 2), 255})
			}
		}
	case "uwu-pastel-bokeh.png":
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				img.Set(x, y, mix(m.Crust, m.Base, float64(y)/fh))
			}
		}
		cols := []palette.RGB{m.Pink, m.Mauve, m.Lavender, m.Blue, m.Flamingo}
		for i := 0; i < 28; i++ {
			cx, cy, r := rnd()*fw, rnd()*fh, (0.03+rnd()*0.08)*fh
			c := cols[i%len(cols)]
			for y := int(math.Max(0, cy-r)); y < int(math.Min(fh, cy+r)); y++ {
				for x := int(math.Max(0, cx-r)); x < int(math.Min(fw, cx+r)); x++ {
					d := math.Hypot(float64(x)-cx, float64(y)-cy) / r
					if d < 1 {
						bg := img.RGBAAt(x, y)
						a := 0.18 * (1 - d*d*0.6)
						img.SetRGBA(x, y, mix(palette.RGB{R: bg.R, G: bg.G, B: bg.B}, c, a))
					}
				}
			}
		}
	case "uwu-mocha-dusk.png":
		for y := 0; y < h; y++ {
			t := float64(y) / fh
			c := mix(m.Base, m.Mauve, t*t*0.38)
			for x := 0; x < w; x++ {
				img.SetRGBA(x, y, c)
			}
		}
	case "uwu-midnight-grid.png":
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				base := mix(m.Mantle, m.Base, float64(y)/fh)
				if x%80 == 0 || y%80 == 0 {
					dx, dy := (float64(x)-fw/2)/fw, (float64(y)-fh/2)/fh
					base = mix(palette.RGB{R: base.R, G: base.G, B: base.B}, m.Lavender, math.Max(0.06, 0.35-math.Hypot(dx, dy)*0.5))
				}
				img.SetRGBA(x, y, base)
			}
		}
	default: // uwu-pastel-stripes.png
		cols := []palette.RGB{m.Pink, m.Mauve, m.Lavender, m.Blue, m.Sapphire}
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				band := int(float64(x+y)/(fh*0.22)) % len(cols)
				img.SetRGBA(x, y, mix(m.Base, cols[band], 0.16+0.1*float64(y)/fh))
			}
		}
	}
	return img
}

func encodePNG(img image.Image) []byte {
	var b bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	_ = enc.Encode(&b, img)
	return b.Bytes()
}

// BuiltinBytes returns the PNG of a built-in wallpaper (1920x1080).
func BuiltinBytes(name string) []byte { return encodePNG(GenerateWallpaper(name, 1920, 1080)) }

// Preview renders an image file (or a built-in one) as a w x h grid of
// pixels, for the half-block preview. PNG, JPEG and GIF are decodable with the
// standard library; other formats (WebP) return ok=false.
func WallpaperPreview(name string, w, h int) ([][]palette.RGB, bool) {
	var src image.Image
	if p := filepath.Join(WallpaperDir(), name); fileExists(p) {
		f, err := os.Open(p)
		if err != nil {
			return nil, false
		}
		defer f.Close()
		img, _, err := image.Decode(f)
		if err != nil {
			return nil, false
		}
		src = img
	} else if isBuiltin(name) {
		src = GenerateWallpaper(name, 384, 216)
	} else {
		return nil, false
	}
	b := src.Bounds()
	out := make([][]palette.RGB, h)
	for y := 0; y < h; y++ {
		out[y] = make([]palette.RGB, w)
		for x := 0; x < w; x++ {
			// Box average over the source cell.
			x0, x1 := b.Min.X+x*b.Dx()/w, b.Min.X+(x+1)*b.Dx()/w
			y0, y1 := b.Min.Y+y*b.Dy()/h, b.Min.Y+(y+1)*b.Dy()/h
			var r, g, bl, n uint64
			for yy := y0; yy < y1 || yy == y0; yy += max(1, (y1-y0)/4) {
				for xx := x0; xx < x1 || xx == x0; xx += max(1, (x1-x0)/4) {
					cr, cg, cb, _ := src.At(xx, yy).RGBA()
					r, g, bl, n = r+uint64(cr>>8), g+uint64(cg>>8), bl+uint64(cb>>8), n+1
				}
			}
			out[y][x] = palette.RGB{R: uint8(r / n), G: uint8(g / n), B: uint8(bl / n)}
		}
	}
	return out, true
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.Mode().IsRegular()
}

// imageExt reports whether the file name looks like an image swww can show.
func imageExt(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp":
		return true
	}
	return false
}

var _ = jpeg.Decode // registers the decoders used by image.Decode
var _ = gif.Decode
