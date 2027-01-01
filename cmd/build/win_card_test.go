//go:build windows

package build

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// cardOf is the picture the program wrote, read by Go's own decoder.
func cardOf(t *testing.T, exe, text string) image.Image {
	t.Helper()
	dir := t.TempDir()
	c := program(exe, text, "card.png")
	c.Dir = dir
	if b, err := c.CombinedOutput(); err != nil || strings.TrimSpace(string(b)) != "card.png: 640x200" {
		t.Fatalf("%q: %v %s", text, err, b)
	}
	f, err := os.Open(filepath.Join(dir, "card.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	m, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

var (
	cardPaper = color.NRGBA{245, 240, 230, 255} // 0.96, 0.94 and 0.9 of 255
	cardBlue  = color.NRGBA{41, 82, 143, 255}   // 0.16, 0.32 and 0.56
)

func nearly(a, b color.Color) bool {
	r, g, bl, al := a.RGBA()
	r2, g2, bl2, al2 := b.RGBA()
	d := func(x, y uint32) bool { return math.Abs(float64(x>>8)-float64(y>>8)) <= 1 }
	return d(r, r2) && d(g, g2) && d(bl, bl2) && d(al, al2)
}

// lettersOf is where the picture is another colour than the box alone would have: the places of the letters. Each other point is the paper's or the box's, by its distance from a box of 600 by 160 whose corners are quarters of a circle of 30, and is refused
// where it is not, in bad; the points the edge goes through are between the two, and are not asked.
func lettersOf(m image.Image) (at image.Rectangle, cols, rows int, bad string) {
	if m.Bounds() != image.Rect(0, 0, 640, 200) {
		return at, 0, 0, fmt.Sprintf("a picture of %v", m.Bounds())
	}
	wrong, round := 0, 0
	inCol, inRow := make([]bool, 640), make([]bool, 200)
	for y := range 200 {
		for x := range 640 {
			dx, dy := max(math.Abs(float64(x)+0.5-320)-270, 0), max(math.Abs(float64(y)+0.5-100)-50, 0) // from the box without its corners' 30
			out := math.Hypot(dx, dy) - 30
			if math.Abs(out) < 1 {
				continue
			}
			c := m.At(x, y)
			switch {
			case out > 0:
				if !nearly(c, cardPaper) {
					wrong++
				}
				if x >= 20 && x < 620 && y >= 20 && y < 180 {
					round++
				}
			case !nearly(c, cardBlue):
				r, g, _, _ := c.RGBA()
				if r>>8 < 41 || g>>8 < 82 { // the letters are white, and their edges between white and the box
					wrong++
				}
				inCol[x], inRow[y] = true, true
				at = at.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if wrong > 0 || round < 600 { // a corner without its circle is 900 - 225π = 193 points, and the four of them 772, but for the edge
		bad = fmt.Sprintf("%d points are of no colour a card has there, and %d are outside the round corners", wrong, round)
	}
	runs := func(in []bool) (n int) {
		for i, b := range in {
			if b && (i == 0 || !in[i-1]) {
				n++
			}
		}
		return n
	}
	return at, runs(inCol), runs(inRow), bad
}

// A CARD IS WHAT IT SAYS (examples/win/card.oro), by Go's own reading of the file, on both triples: 640 by 200, the paper's colour around the box, the box's inside it, its four corners round, each point held to the distance from the box's edge; and the
// letters where and how many they are. I has one stroke, III three, and i two parts one above the other; a text of none leaves the box empty; letters past U+FFFF are drawn. They are in the middle, and as high as 40 points' capitals are.
func TestACardIsDrawn(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"windows", "windows32"} {
		exe := filepath.Join(t.TempDir(), "card.exe")
		if err := run("../../targets", "../../examples/win/card.oro", target, exe, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct {
			text       string
			cols, rows int // how many runs of columns and of rows have ink, 0 where it is not asked
		}{{"", 0, 0}, {"I", 1, 1}, {"III", 3, 1}, {"i", 1, 2}, {"Good morning, Oroboros", 0, 0}, {"déjà vu \U0001F600", 0, 0}} {
			m := cardOf(t, exe, c.text)
			at, cols, rows, bad := lettersOf(m)
			if bad != "" {
				t.Errorf("%s: %q: %s", target, c.text, bad)
			}
			if c.cols != 0 && (cols != c.cols || rows != c.rows) {
				t.Errorf("%s: %q is %d strokes side by side and %d above, want %d and %d", target, c.text, cols, rows, c.cols, c.rows)
			}
			if c.text == "" {
				if !at.Empty() {
					t.Errorf("%s: no text, and ink in %v", target, at)
				}
				for _, p := range [][2]any{{image.Pt(22, 22), cardBlue}, {image.Pt(100, 30), cardPaper}, {image.Pt(100, 30), color.NRGBA{200, 0, 0, 255}}, {image.Pt(5, 5), color.NRGBA{}}} { // a corner that is square, a hole, a red point, one that is seen through
					d := image.NewNRGBA(m.Bounds())
					draw.Draw(d, d.Bounds(), m, image.Point{}, draw.Src)
					at := p[0].(image.Point)
					d.Set(at.X, at.Y, p[1].(color.Color))
					if ink, _, _, bad := lettersOf(d); bad == "" && ink.Empty() {
						t.Errorf("a card with %v at %v is not told from a card", p[1], at)
					}
				}
				continue
			}
			mid, high := (at.Min.X+at.Max.X)/2, at.Dy()
			if at.Empty() || mid < 312 || mid > 328 || at.Min.Y < 60 || at.Max.Y > 140 || high < 20 {
				t.Errorf("%s: %q is at %v, and not in the middle of the card", target, c.text, at)
			}
			if c.text == "I" && (high < 26 || high > 32 || at.Dx() > 10) {
				t.Errorf("%s: I is %v", target, at.Size())
			}
			if len(c.text) > 20 && at.Dx() < 300 {
				t.Errorf("%s: %q is %d wide", target, c.text, at.Dx())
			}
		}
		out := winRefuses(t, exe, "x", filepath.Join("no", "such", "card.png"))
		if want := "card: the file failed, -2147024893"; out != want { // ERROR_PATH_NOT_FOUND as an HRESULT
			t.Errorf("%s: %q, want %q", target, out, want)
		}
	}
}

func winRefuses(t *testing.T, exe string, args ...string) string {
	t.Helper()
	c := program(exe, args...)
	c.Dir = t.TempDir()
	b, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("%v %s", err, b)
	}
	return strings.TrimSpace(string(b))
}

// onPicture is a program with a target of Direct2D's over a bitmap of 40 by 20, and a brush.
func onPicture(uses, body string) string {
	return `use io
use num
use result
use windows/com
use windows/d2d1
use windows/d2d1/ID2D1Brush
use windows/d2d1/ID2D1Factory
use windows/d2d1/ID2D1RenderTarget
use windows/d2d1/ID2D1Resource
use windows/d2d1/ID2D1SolidColorBrush
use windows/wincodec
use windows/wincodec/IWICBitmapSource
use windows/wincodec/IWICImagingFactory
use windows/wincodec/WICImagingFactory
` + uses + `
fn say(n) () { io.print_line(decimal(n)) }
fn is(x, n) { case num.of_double(x) { 'some(y) -> y == n; 'none -> false } }

fn on(d, wic) () {
    (p0, _) = IWICImagingFactory.CreateBitmap(wic, 40, 20, wincodec.GUID_WICPixelFormat32bppPBGRA, 2)
    case p0 { 'none -> say(-1); 'some(picture) -> {
        (c0, _) = ID2D1Factory.CreateWicBitmapRenderTarget(d, picture, record { type : 0, pixelFormat : record { format : 87, alphaMode : 1 }, dpiX : 96, dpiY : 96, usage : 0, minLevel : 0 })
        case c0 { 'none -> say(-2); 'some(c) -> {
            (b0, _) = ID2D1RenderTarget.CreateSolidColorBrush(c, record { r : 1, g : 0.5, b : 0.25, a : 1 }, 'none)
            case b0 { 'none -> say(-3); 'some(b) -> {
` + body + `
            } }
        } }
    } }
}

export fn main() {
    case com.enter() { result.'err(_) -> say(-4); result.'ok(a) -> case WICImagingFactory.new(a) { result.'err(_) -> say(-5); result.'ok(wic) -> case d2d1.new() { result.'err(_) -> say(-6); result.'ok(d) -> on(d, wic) } } }
}
`
}

// A STRUCT THAT A METHOD ANSWERS, AND ONE IT IS GIVEN BY VALUE, on both triples. C's functions answer one of 8 bytes in a register and a method never does, so a size read wrongly is what was there before, or a crash: the size of a target in points and in
// its own units, which are half as many once it has twice the dots an inch; its format; a brush's colour, of 16 bytes. And a line from one point to another, of 8 bytes each, is where it was asked for: the row of the line is the brush's, and the rows by it
// are not.
func TestAMethodsStructsAreItsOwn(t *testing.T) {
	t.Parallel()
	src := onPicture("", `                ID2D1RenderTarget.SetDpi(c, 192, 192)
                s = ID2D1RenderTarget.GetSize(c)
                q = ID2D1RenderTarget.GetPixelSize(c)
                f = ID2D1RenderTarget.GetPixelFormat(c)
                k = ID2D1SolidColorBrush.GetColor(b)
                io.print_line((if is(s.width, 20) && is(s.height, 10) { "size" } else { "another size" }) ++ " " ++ decimal(q.width) ++ " " ++ decimal(q.height) ++ " " ++ decimal(f.format) ++ " " ++ decimal(f.alphaMode)
                    ++ (if is(k.r, 1) && is(k.g, 0.5) && is(k.b, 0.25) && is(k.a, 1) { " colour" } else { " another colour" }))
                ID2D1RenderTarget.SetDpi(c, 96, 96)
                ID2D1RenderTarget.BeginDraw(c)
                ID2D1RenderTarget.Clear(c, 'none)
                ID2D1RenderTarget.DrawLine(c, record { x : 10, y : 5.5 }, record { x : 30, y : 5.5 }, b, 1, 'none)
                (_, _, hr) = ID2D1RenderTarget.EndDraw(c)
                var at := array { 0 : _ ∈ 0..3199 }
                hr2 = IWICBitmapSource.CopyPixels(picture, 'none, 160, at)
                io.print_line(decimal(hr) ++ " " ++ decimal(hr2) ++ " " ++ decimal(at[5 * 160 + 4 * 10 + 2]) ++ " " ++ decimal(at[5 * 160 + 4 * 29 + 1]) ++ " " ++ decimal(at[5 * 160 + 4 * 30 + 3])
                    ++ " " ++ decimal(at[5 * 160 + 4 * 9 + 3]) ++ " " ++ decimal(at[4 * 160 + 4 * 20 + 3]) ++ " " ++ decimal(at[6 * 160 + 4 * 20 + 3]))`)
	for _, target := range []string{"windows", "windows32"} {
		if out, err := bothTriples(t, "", src, target); err != nil || out != "size 40 20 87 1 colour 0 0 255 128 0 0 0 0" && out != "size 40 20 87 1 colour 0 0 255 127 0 0 0 0" {
			t.Errorf("%s: %q, %v", target, out, err)
		}
	}
}

// WHAT FAILED IN A DRAWING IS SAID AT ITS END, and by nothing before it: an end with no beginning, a beginning twice, and a clip that was never there, whose two tags say what was being drawn.
func TestADrawingsFailureIsItsEnds(t *testing.T) {
	t.Parallel()
	src := onPicture("", `                (_, _, none) = ID2D1RenderTarget.EndDraw(c)
                ID2D1RenderTarget.BeginDraw(c)
                ID2D1RenderTarget.BeginDraw(c)
                (_, _, twice) = ID2D1RenderTarget.EndDraw(c)
                ID2D1RenderTarget.BeginDraw(c)
                ID2D1RenderTarget.SetTags(c, 7, 2^63)
                ID2D1RenderTarget.PopAxisAlignedClip(c)
                ID2D1RenderTarget.SetTags(c, 8, 8)
                (a, e, clip) = ID2D1RenderTarget.EndDraw(c)
                ID2D1RenderTarget.BeginDraw(c)
                (_, _, good) = ID2D1RenderTarget.EndDraw(c)
                io.print_line(decimal(none) ++ " " ++ decimal(twice) ++ " " ++ decimal(clip) ++ " " ++ decimal(a) ++ " " ++ decimal(e) ++ " " ++ decimal(good))`)
	const want = "-2003238911 -2003238911 -2003238890 7 9223372036854775808 0" // D2DERR_WRONG_STATE twice, D2DERR_PUSH_POP_UNBALANCED
	for _, target := range []string{"windows", "windows32"} {
		if out, err := bothTriples(t, "", src, target); err != nil || out != want {
			t.Errorf("%s: %q, %v; want %s", target, out, err, want)
		}
	}
}

// EACH OBJECT OF DIRECT2D'S IS GIVEN BACK ONCE: a target has the owners it had once two brushes were made on it, drawn with and dropped, and once it was asked three times for its factory, whom it answers with an owner more. The factory is asked
// first, for the target is ended after its own last use, and gives back what it held of the factory. With no ending written, the factory has another count.
func TestDirect2DsObjectsAreGivenBackOnce(t *testing.T) {
	planted.Beside(t)
	const decl = `module counted {
    use windows/unknwnbase/IUnknown
    fn up(p ∈ IUnknown.IUnknown) (n ∈ 0..2^32-1) ensure p' ↦ _ { host expr call p[0][1](p) stdcall }
    fn down(p ∈ IUnknown.IUnknown) (n ∈ 0..2^32-1) ensure p' ↦ _ { host expr call p[0][2](p) stdcall }
    pub fn owners(p ∈ IUnknown.IUnknown) (0..2^32-1) { ignore(up(p)); down(p) }
}
`
	src := onPicture("use counted", `                target = counted.owners(c)
                brush = counted.owners(b)
                factory = counted.owners(d)
                ID2D1RenderTarget.BeginDraw(c)
                loop i = 0 {
                    i >= 3 -> ()
                    else -> {
                        (k, _) = ID2D1RenderTarget.CreateSolidColorBrush(c, record { r : 0, g : 0, b : 0, a : 1 }, 'none)
                        case k { 'none -> (); 'some(k) -> { ID2D1Brush.SetOpacity(k, 0.5); ID2D1RenderTarget.FillRectangle(c, record { left : 0, top : 0, right : 1, bottom : 1 }, k) } }
                        case ID2D1Resource.GetFactory(c) { 'none -> say(-7); 'some(f) -> ignore(ID2D1Factory.GetDesktopDpi(f)) }
                        again(i + 1)
                    }
                }
                (_, _, hr) = ID2D1RenderTarget.EndDraw(c)
                io.print_line((if hr == 0 && counted.owners(d) == factory { "same" } else { "another" }) ++ (if counted.owners(b) == brush { " same" } else { " another" }) ++ (if counted.owners(c) == target { " same" } else { " another" }))`)
	for _, target := range []string{"windows", "windows32"} {
		if out, err := bothTriples(t, decl, src, target); err != nil || out != "same same same" {
			t.Errorf("%s: %q, %v; want the counts the same", target, out, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantNothingEnded, ir.PlantTakenIsKept = true, true
	out, err := bothTriples(t, decl, src, "windows")
	ir.PlantNothingEnded, ir.PlantTakenIsKept = false, false
	if err != nil || !strings.HasPrefix(out, "another") {
		t.Errorf("with nothing ended: %q, %v; want another count of the factory", out, err)
	}
}

// WHAT MAY GO WRONG WITH AN OBJECT IS REFUSED, with its reason: a brush drawn with after its end, a target ended while its brush is to be used, one ended twice, a font given as a brush, and Release, which is the compiler's to write. The same program in the
// right order is accepted; and a brush of one colour is a brush.
func TestABrushIsNotUsedAfterItsEnd(t *testing.T) {
	t.Parallel()
	const decl = `module over {
    use windows/d2d1/ID2D1RenderTarget
    use windows/d2d1/ID2D1SolidColorBrush
    pub fn brush(p ∈ ID2D1SolidColorBrush.ID2D1SolidColorBrush) () where p ↦ _ { host stmt call p[0][2](p) stdcall }
    pub fn target(p ∈ ID2D1RenderTarget.ID2D1RenderTarget) () where p ↦ _ { host stmt call p[0][2](p) stdcall }
}
`
	const fill = "ID2D1RenderTarget.FillRectangle(c, record { left : 0, top : 0, right : 1, bottom : 1 }, b)"
	for _, c := range [][2]string{
		{fill + "; over.brush(b)", ""},
		{"over.brush(b); " + fill, "over.brush takes it, and it is used after that"},
		{"over.brush(b); over.brush(b)", "over.brush takes it, and it is used after that"},
		{"over.target(c); ID2D1SolidColorBrush.SetColor(b, record { r : 0, g : 0, b : 0, a : 1 })", "over.target"},
		{strings.Replace(fill, " b)", " c)", 1), "ID2D1Brush"},
		{"ID2D1SolidColorBrush.Release(b)", "defines Release and does not make it `pub`"},
	} {
		_, err := bothTriples(t, decl, onPicture("use over", "                "+c[0]), "windows")
		if c[1] == "" && err != nil || c[1] != "" && (err == nil || !strings.Contains(err.Error(), c[1])) {
			t.Errorf("%s: %v, want %q", c[0], err, c[1])
		}
	}
}

// A TARGET OUTLIVES NEITHER ITS BITMAP NOR THE APARTMENT THE BITMAP IS OF. COM counts the bitmap for the target and nobody counts an apartment, and Direct2D's factory is of none: a target held with the factory was accepted past the apartment's end, and the
// program died of an access violation at its next BeginDraw (d2d-2027-01-01). So it is held with the bitmap (`keeps target`, prose_d2d.tsv), and that program is refused. By a declaration that says the other, which is not run, it is accepted.
func TestATargetKeepsItsBitmapsApartment(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "windows"), 0o755); err != nil {
		t.Fatal(err)
	}
	const decl = `module over {
    use windows/d2d1
    use windows/d2d1/ID2D1Factory
    use windows/d2d1/ID2D1RenderTarget
    use windows/wincodec/IWICBitmap
    use windows/winnt
    pub fn target(f ∈ ID2D1Factory.ID2D1Factory, b ∈ IWICBitmap.IWICBitmap, p ∈ d2d1.D2D1_RENDER_TARGET_PROPERTIES) (c ∈ Option(ID2D1RenderTarget.ID2D1RenderTarget), r ∈ winnt.HRESULT) ensure f' ↦ _ && b' ↦ _ && c ↦ f { host expr call f[0][13](f, b, &p, &c) stdcall }
}
`
	if err := os.WriteFile(filepath.Join(dir, "windows", "mv.oro"), []byte(decl), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]string{{"ID2D1Factory.CreateWicBitmapRenderTarget", "CoCreateInstance gives is not given up on every path"}, {"over.target", ""}} {
		src := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(src, []byte(`use io
use result
use over
use windows/com
use windows/d2d1
use windows/d2d1/ID2D1Factory
use windows/d2d1/ID2D1RenderTarget
use windows/wincodec
use windows/wincodec/IWICImagingFactory
use windows/wincodec/WICImagingFactory

fn place(d ∈ ID2D1Factory.ID2D1Factory) (Option(ID2D1RenderTarget.ID2D1RenderTarget)) {
    case com.enter() { result.'err(_) -> 'none; result.'ok(a) -> case WICImagingFactory.new(a) { result.'err(_) -> 'none; result.'ok(wic) -> {
        (p0, _) = IWICImagingFactory.CreateBitmap(wic, 40, 20, wincodec.GUID_WICPixelFormat32bppPBGRA, 2)
        case p0 { 'none -> 'none; 'some(picture) -> {
            (c0, _) = `+c[0]+`(d, picture, record { type : 0, pixelFormat : record { format : 87, alphaMode : 1 }, dpiX : 96, dpiY : 96, usage : 0, minLevel : 0 })
            c0
        } }
    } } }
}

export fn main() {
    case d2d1.new() { result.'err(_) -> (); result.'ok(d) -> case place(d) { 'none -> (); 'some(c) -> {
        ID2D1RenderTarget.BeginDraw(c)
        (_, _, hr) = ID2D1RenderTarget.EndDraw(c)
        io.print_line(decimal(hr))
    } } }
}
`), 0o644); err != nil {
			t.Fatal(err)
		}
		err := run(dir+string(os.PathListSeparator)+"../../targets", src, "windows", filepath.Join(t.TempDir(), "p.exe"), "../../lib", false, false, "")
		if c[1] == "" && err != nil || c[1] != "" && (err == nil || !strings.Contains(err.Error(), c[1])) {
			t.Errorf("%s: %v, want %q", c[0], err, c[1])
		}
	}
}
