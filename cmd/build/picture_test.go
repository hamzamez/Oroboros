package build

import (
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// examples/image/mandel.oro IS A PICTURE THAT IS A FORMULA, a record of functions given where Go takes an image.Image (ADR 0284), its At answering Go's own value: each pixel is the one a Go function by hand gives.
func TestAPictureIsAFormula(t *testing.T) {
	t.Parallel()
	exe, out := builtExample(t, "image/mandel.oro"), filepath.Join(t.TempDir(), "m.png")
	if text, err := exec.Command(exe, out).CombinedOutput(); err != nil || len(text) > 0 {
		t.Fatalf("%v: %s", err, text)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	m, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	g, ok := m.(*image.Gray)
	if !ok || g.Bounds() != image.Rect(0, 0, 768, 512) {
		t.Fatalf("a picture of %v, %T", m.Bounds(), m)
	}
	for py := range 512 {
		for px := range 768 {
			a, b := px*3*4096/768-8192, py*2*4096/512-4096
			n, x, y := 0, 0, 0
			for ; n < 255 && x*x+y*y <= 4*4096*4096; n++ {
				x, y = (x*x-y*y)/4096+a, 2*x*y/4096+b
			}
			if got := int(g.GrayAt(px, py).Y); got != n%255 {
				t.Fatalf("at %d, %d: %d, want %d", px, py, got, n%255)
			}
		}
	}
}

// A PICTURE OF THE PROGRAM'S OWN as a source and a mask of Go's image/draw, and what one that is no picture is told.
func TestAPictureOfTheProgramsOwn(t *testing.T) {
	t.Parallel()
	const uses = "use go/fmt\nuse go/image\nuse go/image/color\nuse go/image/color/Gray\nuse go/image/color/Alpha\nuse go/image/Gray as Sheet\nuse go/image/draw\nuse go/image/png\nuse go/io\nuse go\n"
	picture := func(at string) string {
		return "record { ColorModel : fn() { color.GrayModel() }, Bounds : fn() { image.Rect(0, 0, 4, 4) }, At : " + at + " }"
	}
	const box = "image.Rect(0, 0, 4, 4)"
	src := uses + `export fn main() {
    d = image.NewGray(` + box + `)
    draw.DrawMask(d, ` + box + `, ` + picture("fn(x, y) { Gray.new((x * 7 mod 8 + y * 5 mod 8) mod 256) }") + `, image.Pt(0, 0), ` +
		strings.Replace(picture("fn(x, y) { Alpha.new(if x == y { 255 } else { 0 }) }"), "GrayModel", "AlphaModel", 1) + `, image.Pt(0, 0), draw.Over)
    loop i = 0 { i >= 4 -> (); else -> { ignore(fmt.Print(Gray.Y(Sheet.GrayAt(d, i, i)), Gray.Y(Sheet.GrayAt(d, i, 3 - i)), ";")); again(i + 1) } }
}
`
	got, err := runOn(t, src, "go")
	if want := "0 0;12 0;8 0;12 0;"; err != nil || strings.TrimSpace(got) != want {
		t.Errorf("%q, %v, want %q", got, err, want)
	}
	for _, c := range []struct{ body, why string }{
		{"var n := 0; ignore(png.Encode(io.Discard(), " + picture("fn(x, y) { n := n + 1; Gray.new(0) }") + "))", "pure"},
		{"ignore(png.Encode(io.Discard(), record { Bounds : fn() { " + box + " }, At : fn(x, y) { Gray.new(0) } }))", "ColorModel"},
		{"ignore(png.Encode(io.Discard(), " + picture("fn(x, y) { x }") + "))", "Color"},
	} {
		if _, err := runOn(t, uses+"export fn main() { "+c.body+"; () }\n", "go"); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s\n  want a refusal for %q, got %v", c.body, c.why, err)
		}
	}
}
