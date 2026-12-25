package stdlib

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// writesOf adds to the exemptions a hand file's writes of its struct's fields, SetF of each field F of names, spelled as fieldsOf's.
func writesOf(out map[string]string, names ...string) map[string]string {
	for _, n := range names {
		at := strings.LastIndex(n, ".")
		for _, f := range strings.Fields(n[at+1:]) {
			out[n[:at+1]+"set"+f] = "a field's write, x.F = v; the survey generates no assignment"
		}
	}
	return out
}

// fieldsOf is the exemptions of a hand file whose module declares its struct's fields: each of names is "module.F G H", F, G and H read as methods of the module, which the survey generates
// none of (it generates the literal). others are the file's own exemptions, each with its reason.
func fieldsOf(others map[string]string, names ...string) map[string]string {
	out := map[string]string{}
	for k, v := range others {
		out[k] = v
	}
	for _, n := range names {
		at := strings.LastIndex(n, ".")
		for _, f := range strings.Fields(n[at+1:]) {
			out[n[:at+1]+f] = "a field read, the struct's projection; the survey generates its literal, not its projections"
		}
	}
	return out
}

// WHAT targets/go/image.oro SAYS OF THE TEN PICTURES A PROGRAM WRITES, asked of Go at points and colours of a fresh seed: a model answers its own code as it is; At after Set(c) is
// Convert(c) and another point is as it was; RGBA64At is At's RGBA; SetRGBA64 is Set; a store through a SubImage is seen through the picture; PixOffset is the table's place. Two claims a
// program proves by are asked too: Rect's sides, and that a new picture of sides below 2³⁰ is made of any code.
func TestAPictureIsItsCode(t *testing.T) {
	type picture interface {
		draw.RGBA64Image
		SubImage(image.Rectangle) image.Image
		PixOffset(x, y int) int
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	b := func() uint8 { return uint8(r.Intn(256)) }
	w := func() uint16 { return uint16(r.Intn(65536)) }
	at := image.Rect(-3, 2, 6, 9)
	pal := color.Palette{color.Black, color.White, color.Transparent, color.RGBA{200, 0, 0, 255}, color.NRGBA{0, 90, 9, 100}}
	for name, p := range map[string]struct {
		m     picture
		bytes int
	}{
		"RGBA": {image.NewRGBA(at), 4}, "RGBA64": {image.NewRGBA64(at), 8}, "NRGBA": {image.NewNRGBA(at), 4}, "NRGBA64": {image.NewNRGBA64(at), 8},
		"Alpha": {image.NewAlpha(at), 1}, "Alpha16": {image.NewAlpha16(at), 2}, "Gray": {image.NewGray(at), 1}, "Gray16": {image.NewGray16(at), 2},
		"CMYK": {image.NewCMYK(at), 4}, "Paletted": {image.NewPaletted(at, pal), 1},
	} {
		in := func() (int, int) { return at.Min.X + r.Intn(at.Dx()), at.Min.Y + r.Intn(at.Dy()) }
		for k := 0; k < 400; k++ {
			a := w()
			u := func() uint16 { return uint16(r.Intn(int(a) + 1)) }
			c := []color.Color{color.RGBA64{u(), u(), u(), a}, color.NRGBA{b(), b(), b(), b()}, color.Gray{b()}, color.CMYK{b(), b(), b(), b()}, color.YCbCr{b(), b(), b()}}[k%5]
			e := p.m.ColorModel().Convert(c)
			if p.m.ColorModel().Convert(e) != e {
				t.Fatalf("seed %d, %s: the model moves its own %v", seed, name, e)
			}
			x, y := in()
			x1, y1 := in()
			old := p.m.At(x1, y1)
			p.m.Set(x, y, c)
			if p.m.At(x, y) != e || (x1 != x || y1 != y) && p.m.At(x1, y1) != old {
				t.Fatalf("seed %d, %s: %v set at (%d, %d) reads %v, want %v", seed, name, c, x, y, p.m.At(x, y), e)
			}
			cr, cg, cb, ca := e.RGBA()
			if p.m.RGBA64At(x, y) != (color.RGBA64{uint16(cr), uint16(cg), uint16(cb), uint16(ca)}) {
				t.Fatalf("seed %d, %s: RGBA64At is not At's RGBA of %v", seed, name, e)
			}
			if c, ok := c.(color.RGBA64); ok {
				p.m.SetRGBA64(x1, y1, c)
				if p.m.At(x1, y1) != e {
					t.Fatalf("seed %d, %s: SetRGBA64 of %v is not Set", seed, name, c)
				}
			}
			s := p.m.SubImage(image.Rect(x, y, x+1, y+1)).(picture)
			s.Set(x, y, color.White)
			if p.m.At(x, y) != p.m.ColorModel().Convert(color.White) {
				t.Fatalf("seed %d, %s: a store through a SubImage is not the picture's", seed, name)
			}
			if p.m.PixOffset(x, y) != ((y-at.Min.Y)*at.Dx()+x-at.Min.X)*p.bytes {
				t.Fatalf("seed %d, %s: PixOffset(%d, %d) is %d", seed, name, x, y, p.m.PixOffset(x, y))
			}
		}
	}
	ends := []int{math.MinInt, math.MinInt + 1, -5, 0, 3, math.MaxInt - 1, math.MaxInt}
	for _, x0 := range ends {
		for _, x1 := range ends {
			lo, hi := min(x0, x1), max(x0, x1)
			if d := hi - lo; d >= 0 && (image.Rect(x0, 0, x1, 1).Dx() != d || image.Rect(1, x1, 0, x0).Dy() != d) {
				t.Errorf("Rect of %d and %d has another side than %d", x0, x1, d)
			}
		}
	}
	if side := 1<<30 - 1; side > math.MaxInt/8/side {
		t.Error("eight bytes a pixel do not fit a picture of sides below 2³⁰")
	}
}

// WHAT A DECODER LEAVES IN THE CELL WHERE IT FAILS, as targets/go/time.oro says: the zero Time for a text or a JSON string that is no time, and the value it had for a JSON text
// that is no string or is null and for bytes that are no Time's.
func TestAFailedDecoderLeavesWhatItsDeclarationSays(t *testing.T) {
	was := time.Unix(5, 6)
	good, err := was.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name  string
		call  func(*time.Time) error
		want  time.Time
		fails bool
	}{
		{"UnmarshalText", func(x *time.Time) error { return x.UnmarshalText([]byte("2026-12-22T25:00:00Z")) }, time.Time{}, true},
		{"UnmarshalJSON of a string", func(x *time.Time) error { return x.UnmarshalJSON([]byte(`"soon"`)) }, time.Time{}, true},
		{"UnmarshalJSON of a number", func(x *time.Time) error { return x.UnmarshalJSON([]byte("12")) }, was, true},
		{"UnmarshalJSON of null", func(x *time.Time) error { return x.UnmarshalJSON([]byte("null")) }, was, false},
		{"UnmarshalBinary", func(x *time.Time) error { return x.UnmarshalBinary(good[:len(good)-1]) }, was, true},
		{"GobDecode", func(x *time.Time) error { return x.GobDecode([]byte{9}) }, was, true},
	} {
		x := was
		if err := c.call(&x); (err != nil) != c.fails || x != c.want {
			t.Errorf("%s: %v, and the cell %v, want %v", c.name, err, x, c.want)
		}
	}
}
