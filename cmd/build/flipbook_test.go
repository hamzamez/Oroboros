package build

import (
	"bytes"
	"image"
	"image/color"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// flipbook (examples/image/flipbook.oro) IS THE GIF OF ITS FRAMES: pictures of a fresh seed and of their own sizes, the first's kept, read back by Go as the frames Go's own Floyd and
// Steinberg draws, index by index, with the delay, the disposal and the count asked. A frame that is none, or is no picture, is said by name and no file is left half written.
func TestFlipbookIsItsFrames(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "flipbook.exe")
	if err := run("../../targets", "../../examples/image/flipbook.oro", "go", exe, "../../lib", false, false, ""); err != nil {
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
	colours := append(color.Palette(nil), palette.Plan9...)
	colours[len(colours)-1] = color.Transparent
	at := image.Rect(0, 0, 40, 30)
	args := []string{"7", "out.gif"}
	var want []*image.Paletted
	for k, size := range []image.Rectangle{at, image.Rect(0, 0, 25, 41), image.Rect(0, 0, 40, 30), image.Rect(0, 0, 60, 9)} {
		m := image.NewNRGBA(size)
		for y := 0; y < size.Dy(); y++ {
			for x := 0; x < size.Dx(); x++ {
				m.SetNRGBA(x, y, color.NRGBA{uint8(5 * x), uint8(4 * y), uint8(r.Intn(60) + 40*k), uint8(255 * (1 - (x/10+y/10+k)%2))})
			}
		}
		var b bytes.Buffer
		if err := png.Encode(&b, m); err != nil {
			t.Fatal(err)
		}
		name := string(rune('a'+k)) + ".png"
		if err := os.WriteFile(filepath.Join(dir, name), b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		args = append(args, name)
		p, err := png.Decode(&b)
		if err != nil {
			t.Fatal(err)
		}
		f := image.NewPaletted(at, colours)
		draw.Draw(f, at, image.Transparent, image.Point{}, draw.Src)
		draw.FloydSteinberg.Draw(f, at, p, image.Point{})
		want = append(want, f)
	}
	if said, code := ask(args...); said != "" || code != 0 {
		t.Fatalf("seed %d: %d %q", seed, code, said)
	}
	f, err := os.ReadFile(filepath.Join(dir, "out.gif"))
	if err != nil {
		t.Fatal(err)
	}
	g, err := gif.DecodeAll(bytes.NewReader(f))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g.Delay, []int{7, 7, 7, 7}) || !bytes.Equal(g.Disposal, []byte{2, 2, 2, 2}) || g.LoopCount != 0 || len(g.Image) != len(want) ||
		g.Config.Width != 40 || g.Config.Height != 30 {
		t.Fatalf("seed %d: %v %v %d, %d frames of %d×%d", seed, g.Delay, g.Disposal, g.LoopCount, len(g.Image), g.Config.Width, g.Config.Height)
	}
	for k, m := range g.Image {
		for y := 0; y < 30; y++ {
			for x := 0; x < 40; x++ {
				a, b := color.RGBAModel.Convert(m.At(x, y)), color.RGBAModel.Convert(want[k].At(x, y))
				if a != b {
					t.Fatalf("seed %d, frame %d at (%d, %d): %v, want %v", seed, k, x, y, a, b)
				}
			}
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "text"), []byte("no picture"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		says string
		args []string
	}{
		{"text: png: invalid format", []string{"5", "bad.gif", "a.png", "text"}},
		{"none:", []string{"5", "bad.gif", "none"}},
		{"the delay:", []string{"soon", "bad.gif", "a.png"}},
		{"0 to 65535", []string{"65536", "bad.gif", "a.png"}},
		{"usage:", []string{"5", "bad.gif"}},
	} {
		if said, code := ask(c.args...); code != 2 || !strings.Contains(said, c.says) {
			t.Errorf("%v: %d %q, want it to say %q", c.args, code, said, c.says)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "bad.gif")); err == nil {
		t.Error("a GIF was written though a frame could not be read")
	}
}
