package build

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math/rand"
	"os"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// levels (examples/image/levels.oro) COUNTS A PHOTOGRAPH'S LUMAS: pictures of a fresh seed, coloured and grey, against a count of the planes Go decodes; the sixteen parts, the mean to
// two places by integers, and the ends. A photograph of four inks has no witness here: Go writes none.
func TestLevelsCountsTheLumas(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "levels.exe")
	if err := run("../../targets", "../../examples/image/levels.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	ask := func(b []byte) (string, string, int) {
		if err := os.WriteFile(filepath.Join(dir, "in.jpg"), b, 0o644); err != nil {
			t.Fatal(err)
		}
		c := program(exe, "in.jpg")
		c.Dir = dir
		var out, said bytes.Buffer
		c.Stdout, c.Stderr = &out, &said
		_ = c.Run()
		return out.String(), said.String(), c.ProcessState.ExitCode()
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	for k := 0; k < 8; k++ {
		at := image.Rect(0, 0, 1+r.Intn(200), 1+r.Intn(200))
		var m image.Image
		light := r.Intn(200)
		if k%2 == 0 {
			p := image.NewGray(at)
			for i := range p.Pix {
				p.Pix[i] = uint8(light + r.Intn(56))
			}
			m = p
		} else {
			p := image.NewRGBA(at)
			for i := 0; i < len(p.Pix); i += 4 {
				p.Pix[i], p.Pix[i+1], p.Pix[i+2], p.Pix[i+3] = uint8(light+r.Intn(56)), uint8(i), uint8(i>>8), 255
			}
			m = p
		}
		var b bytes.Buffer
		if err := jpeg.Encode(&b, m, &jpeg.Options{Quality: 20 + 10*k}); err != nil {
			t.Fatal(err)
		}
		p, err := jpeg.Decode(bytes.NewReader(b.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		var n [256]int
		sum, size := 0, at.Dx()*at.Dy()
		for y := 0; y < at.Dy(); y++ {
			for x := 0; x < at.Dx(); x++ {
				var v uint8
				switch c := p.At(x, y).(type) {
				case color.YCbCr:
					v = c.Y
				case color.Gray:
					v = c.Y
				default:
					t.Fatalf("a JPEG of %T", c)
				}
				n[v]++
				sum += int(v)
			}
		}
		want := ""
		for i := 0; i < 16; i++ {
			here := 0
			for v := 16 * i; v < 16*i+16; v++ {
				here += n[v]
			}
			want += fmt.Sprintf("%3d-%3d %3d%%\n", 16*i, 16*i+15, here*100/size)
		}
		want += fmt.Sprintf("mean %d.%02d, black %d, white %d\n", sum/size, sum*100/size%100, n[0], n[255])
		if out, said, code := ask(b.Bytes()); out != want || said != "" || code != 0 {
			t.Fatalf("seed %d, picture %d: %d %q\n%swant\n%s", seed, k, code, said, out, want)
		}
	}
	if out, said, code := ask([]byte("no picture")); out != "" || said != "levels: in.jpg: invalid JPEG format: missing SOI marker\n" || code != 2 {
		t.Errorf("no JPEG: %d %q %q", code, out, said)
	}
}
