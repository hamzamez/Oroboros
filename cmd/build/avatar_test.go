package build

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// avatar (examples/image/avatar.oro) IS THE PRODUCT OF A PICTURE'S MIDDLE SQUARE AND A DISC: pictures of a fresh seed, clear in places, in each of the three formats, against Go's own
// drawing of the square under a mask counted here by its definition, the points of a pixel nearer the centre than the radius. A picture past the program's size, no picture and no file
// each say so.
func TestAvatarIsTheMiddleUnderADisc(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "avatar.exe")
	if err := run("../../targets", "../../examples/image/avatar.oro", "go", exe, "../../lib", false, false, ""); err != nil {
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
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	for k := 0; k < 12; k++ {
		w, h := 1+r.Intn(70), 1+r.Intn(70)
		if k == 0 {
			w, h = 1, 1
		}
		m := image.NewNRGBA(image.Rect(0, 0, w, h))
		r.Read(m.Pix)
		var b bytes.Buffer
		var err error
		switch k % 3 {
		case 0:
			err = png.Encode(&b, m)
		case 1:
			err = jpeg.Encode(&b, m, nil)
		case 2:
			err = gif.Encode(&b, m, nil)
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "in"), b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		if said, code := ask("in", "out.png"); said != "" || code != 0 {
			t.Fatalf("seed %d, picture %d: %d %q", seed, k, code, said)
		}
		p, _, err := image.Decode(&b)
		if err != nil {
			t.Fatal(err)
		}
		s := min(w, h)
		mask := image.NewAlpha(image.Rect(0, 0, s, s))
		for y := 0; y < s; y++ {
			for x := 0; x < s; x++ {
				n, c := 0, float64(s)/2
				for i := 0; i < 16; i++ {
					dx, dy := float64(x)+float64(2*(i%4)+1)/8-c, float64(y)+float64(2*(i/4)+1)/8-c
					if dx*dx+dy*dy <= c*c { // exact: eighths, below 2⁵³
						n++
					}
				}
				mask.SetAlpha(x, y, color.Alpha{A: uint8(n * 255 / 16)})
			}
		}
		want := image.NewNRGBA(mask.Rect)
		draw.DrawMask(want, want.Rect, p, image.Pt((w-s)/2, (h-s)/2), mask, image.Point{}, draw.Over)
		f, err := os.ReadFile(filepath.Join(dir, "out.png"))
		if err != nil {
			t.Fatal(err)
		}
		got, err := png.Decode(bytes.NewReader(f))
		if err != nil || got.Bounds() != want.Rect {
			t.Fatalf("seed %d, picture %d: %v, %v", seed, k, got.Bounds(), err)
		}
		for y := 0; y < s; y++ {
			for x := 0; x < s; x++ {
				if c := color.NRGBAModel.Convert(got.At(x, y)); c != want.NRGBAAt(x, y) {
					t.Fatalf("seed %d, picture %d of %d×%d: at (%d, %d) %v, want %v", seed, k, w, h, x, y, c, want.NRGBAAt(x, y))
				}
			}
		}
	}

	var wide bytes.Buffer
	if err := png.Encode(&wide, image.NewGray(image.Rect(0, 0, 16385, 1))); err != nil {
		t.Fatal(err)
	}
	for name, b := range map[string][]byte{"wide": wide.Bytes(), "text": []byte("no picture")} {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct{ file, says string }{{"wide", "not 1 to 16384 pixels"}, {"text", "invalid JPEG format"}, {"none", "none"}} {
		if said, code := ask(c.file, "bad.png"); code != 2 || !strings.Contains(said, c.says) {
			t.Errorf("%s: %d %q", c.file, code, said)
		}
	}
	if said, code := ask("in"); code != 2 || !strings.HasPrefix(said, "usage:") {
		t.Errorf("one argument: %d %q", code, said)
	}
}
