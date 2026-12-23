package build

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// shrink (examples/image/shrink.oro) IS THE MEAN OVER A PARTITION: random pictures of a fresh seed, clear and opaque, in each format, against the mean written here by its definition, each old pixel in the box of one new one; a picture of one
// colour stays so; and one no wider than is asked comes back as it was. What is no picture, no width or no file is said, and the status is 2.
func TestShrinkIsTheMeanOverAPartition(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "shrink.exe")
	if err := run("../../targets", "../../examples/image/shrink.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	ask := func(args ...string) (string, int) {
		c := program(exe, args...)
		c.Dir = dir
		var said bytes.Buffer
		c.Stdout, c.Stderr = &said, &said
		_ = c.Run()
		return said.String(), c.ProcessState.ExitCode()
	}
	read := func(name string) image.Image {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		m, _, err := image.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	// by its definition: the old pixel (i, j) is in the new one (x, y) where x·w ≤ i·m' < …, found by looking
	want := func(p image.Image, most int) *image.RGBA {
		at := p.Bounds()
		w, h := at.Dx(), at.Dy()
		m := min(most, w)
		k := max(h*m/w, 1)
		part := func(i, n, m int) int {
			for x := 0; ; x++ {
				if i < (x+1)*n/m {
					return x
				}
			}
		}
		sums, n := make([][4]int, m*k), make([]int, m*k)
		for j := 0; j < h; j++ {
			for i := 0; i < w; i++ {
				o := part(j, h, k)*m + part(i, w, m)
				r, g, b, a := p.At(at.Min.X+i, at.Min.Y+j).RGBA()
				for c, v := range []uint32{r, g, b, a} {
					sums[o][c] += int(v)
				}
				n[o]++
			}
		}
		out := image.NewRGBA(image.Rect(0, 0, m, k))
		for o, s := range sums {
			at := func(c int) uint8 { return uint8(s[c] / n[o] >> 8) }
			out.SetRGBA(o%m, o/m, color.RGBA{at(0), at(1), at(2), at(3)})
		}
		return out
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	for k := 0; k < 18; k++ {
		w, h, one := 1+r.Intn(90), 1+r.Intn(60), k%6 == 0
		p := image.NewNRGBA(image.Rect(0, 0, w, h))
		c := color.NRGBA{uint8(r.Intn(256)), uint8(r.Intn(256)), uint8(r.Intn(256)), 255}
		for i := range w * h {
			if !one {
				c = color.NRGBA{uint8(r.Intn(256)), uint8(r.Intn(256)), uint8(r.Intn(256)), uint8(255 - r.Intn(2)*r.Intn(256))}
			}
			p.SetNRGBA(i%w, i/w, c)
		}
		var b bytes.Buffer
		var err error
		switch k % 3 {
		case 0:
			err = png.Encode(&b, p)
		case 1:
			err = jpeg.Encode(&b, p, nil)
		case 2:
			err = gif.Encode(&b, p, nil)
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "in"), b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		most := 1 + r.Intn(100)
		if said, code := ask(strconv.Itoa(most), "in", "out.png"); said != "" || code != 0 {
			t.Fatalf("seed %d: %d %q", seed, code, said)
		}
		got, w0 := read("out.png"), want(read("in"), most)
		if got.Bounds() != w0.Bounds() {
			t.Fatalf("seed %d, %d by %d to %d: %v, want %v", seed, w, h, most, got.Bounds(), w0.Bounds())
		}
		for j := 0; j < w0.Bounds().Dy(); j++ {
			for i := 0; i < w0.Bounds().Dx(); i++ {
				// a PNG keeps a colour unpremultiplied, so both are read as it writes them
				if a, b := color.NRGBAModel.Convert(got.At(i, j)), color.NRGBAModel.Convert(w0.At(i, j)); a != b {
					t.Fatalf("seed %d, %d by %d to %d: the pixel (%d, %d) is %v, want %v", seed, w, h, most, i, j, a, b)
				}
				if x := color.NRGBAModel.Convert(got.At(i, j)); one && k%3 == 0 && x != c {
					t.Fatalf("seed %d: a picture of %v has %v", seed, c, x)
				}
			}
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "text"), []byte("no picture"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{}, {"0", "in", "o"}, {"65537", "in", "o"}, {"wide", "in", "o"}, {"8", "none", "o"}, {"8", "text", "o"}, {"8", "in", "no/such/o"}} {
		if said, code := ask(args...); said == "" || code != 2 {
			t.Errorf("%v: %d %q, want status 2 and a word of why", args, code, said)
		}
	}
}
