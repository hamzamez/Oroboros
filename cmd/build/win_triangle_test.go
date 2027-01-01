//go:build windows

package build

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// triangleCorner is a corner of the picture in quarters of a pixel, as the viewport's map puts it: 125 (x + 1) across and 100 (1 - y) down; and its colour.
type triangleCorner struct {
	x, y   int
	colour [3]int
}

// triangleAt is what Direct3D's rule of rasterization says of a pixel, in whole numbers: its centre is inside, or on an edge that is a top or a left one; and the colour there is the corners', each by the area across from it. A
// triangle's three areas are positive of a centre inside, the corners being clockwise on the screen.
func triangleAt(c [3]triangleCorner, px, py int) (colour [3]float64, in bool) {
	x, y := 4*px+2, 4*py+2
	area := func(a, b triangleCorner, x, y int) int { return (b.x-a.x)*(y-a.y) - (b.y-a.y)*(x-a.x) }
	whole := area(c[0], c[1], c[2].x, c[2].y)
	for i := range c {
		a, b := c[(i+1)%3], c[(i+2)%3]
		w := area(a, b, x, y)
		if topOrLeft := a.y == b.y && b.x > a.x || b.y < a.y; w < 0 || w == 0 && !topOrLeft {
			return colour, false
		}
		for k := range colour {
			colour[k] += float64(w*c[i].colour[k]) / float64(whole)
		}
	}
	return colour, true
}

// A TRIANGLE DRAWN BY DIRECT3D (examples/win/triangle.oro) IS THE TRIANGLE BY ARITHMETIC: each of the 50,000 pixels of the file it writes is the background, where the rule of rasterization leaves it out, or between the three colours
// as its centre is between the three corners, to one step of a channel. 16 centres lie on the lower edge, which the rule leaves out. The corners are read of no file of the program's: they are written here again, by hand.
func TestATriangleDrawnIsItsArithmetic(t *testing.T) {
	t.Parallel()
	const wide, high = 250, 200
	corners := [3]triangleCorner{{500, 100, [3]int{255, 0, 0}}, {875, 600, [3]int{0, 255, 0}}, {125, 700, [3]int{0, 0, 255}}}
	for _, target := range []string{"windows", "windows32"} {
		dir := t.TempDir()
		if got, want := guiRun(t, "triangle", target)(dir, "out.bmp"), "out.bmp: 250 by 200\n"; got != want {
			t.Fatalf("%s: %q, want %q", target, got, want)
		}
		b, err := os.ReadFile(filepath.Join(dir, "out.bmp"))
		if err != nil {
			t.Fatal(err)
		}
		le := binary.LittleEndian
		if len(b) != 54+4*wide*high || string(b[:2]) != "BM" || le.Uint32(b[10:]) != 54 || le.Uint32(b[18:]) != wide || int32(le.Uint32(b[22:])) != -high || le.Uint16(b[28:]) != 32 {
			t.Fatalf("%s: %d bytes, which begin %x", target, len(b), b[:min(54, len(b))])
		}
		bad, drawn := 0, 0
		for y := range high {
			for x := range wide {
				want, in := triangleAt(corners, x, y)
				if in {
					drawn++
				} else {
					want = [3]float64{16, 32, 64}
				}
				p := b[54+4*(y*wide+x):][:4]
				ok := p[3] == 255
				for k := range want {
					if d := float64(p[2-k]) - want[k]; d > 1 || d < -1 || !in && d != 0 {
						ok = false
					}
				}
				if !ok {
					if bad++; bad <= 5 {
						t.Errorf("%s: the pixel %d, %d is %v, blue first, and should be %.1f, red first", target, x, y, p, want)
					}
				}
			}
		}
		if bad > 0 || drawn != 12884 {
			t.Errorf("%s: %d pixels are others, and %d of the picture are the triangle's", target, bad, drawn)
		}
	}
}

// d3dDevice is a program with a device of Windows' software and its context, a texture of 250 by 200 that a program may read, and BODY.
const d3dDevice = `use io
use counted
use result
use windows/d3d11
use windows/d3d11/ID3D11Buffer
use windows/d3d11/ID3D11Device
use windows/d3d11/ID3D11DeviceContext
use windows/d3d11/ID3D11Texture2D
use windows/d3dcommon
use windows/d3dcommon/ID3D10Blob
use windows/d3dcompiler
use windows/dxgiformat

fn desc(format ∈ dxgiformat.DXGI_FORMAT, w ∈ 1..1000, h ∈ 1..1000, usage ∈ 0..3, bind ∈ 0..255, access ∈ 0..2^18) {
    record { Width : w, Height : h, MipLevels : 1, ArraySize : 1, Format : format, SampleDesc : record { Count : 1, Quality : 0 }, Usage : usage, BindFlags : bind, CPUAccessFlags : access, MiscFlags : 0 }
}
fn readable(device, format, w, h) { ID3D11Device.CreateTexture2D(device, desc(format, w, h, d3d11.D3D11_USAGE_STAGING, 0, d3d11.D3D11_CPU_ACCESS_READ), 'none) }
fn drawable(device, format, w, h) { ID3D11Device.CreateTexture2D(device, desc(format, w, h, d3d11.D3D11_USAGE_DEFAULT, d3d11.D3D11_BIND_RENDER_TARGET, 0), 'none) }

export fn main() {
    (d, _, c, _) = d3d11.D3D11CreateDevice_own(d3dcommon.D3D_DRIVER_TYPE_WARP, 0)
    case (d, c) {
        ('some(device), 'some(draw)) -> { BODY }
        else -> io.print_line("no device")
    }
}
`

const d3dCounted = `module counted {
    use windows/unknwnbase/IUnknown
    fn up(p ∈ IUnknown.IUnknown) (n ∈ 0..2^32-1) ensure p' ↦ _ { host expr call p[0][1](p) stdcall }
    fn down(p ∈ IUnknown.IUnknown) (n ∈ 0..2^32-1) ensure p' ↦ _ { host expr call p[0][2](p) stdcall }
    pub fn owners(p ∈ IUnknown.IUnknown) (0..2^32-1) { ignore(up(p)); down(p) }
}
`

// WHAT Map GIVES IS READ BETWEEN Map AND Unmap AND NOWHERE ELSE, a row of the texture's and no more than a row, by the way between rows that Map said; and is given up once, on every path, to the texture it was got of. Each program
// that does otherwise is refused, saying which; the one that does not reads what was drawn.
func TestAMappedTextureIsReadUntilItsUnmap(t *testing.T) {
	t.Parallel()
	const body = `(t, _) = readable(device, dxgiformat.DXGI_FORMAT_B8G8R8A8_UNORM, 250, 200)
            (o, _) = readable(device, dxgiformat.DXGI_FORMAT_B8G8R8A8_UNORM, 250, 200)
            case t {
                'none -> ()
                'some(read) -> {
                    (rows, pitch, _) = ID3D11DeviceContext.Map(draw, read, 0, d3d11.D3D11_MAP_READ, 0)
                    case rows { 'none -> (); 'some(p) -> { var b := array { 1 : _ ∈ 0..1000 }; WHAT; io.print_line(decimal(b[0]) ++ " " ++ decimal(b[1000])) } }
                }
            }`
	const twice, held = "it is read before that call, and given up once", "gives that up before `windows/d3d11/ID3D11DeviceContext`.Unmap ends what holds it"
	for _, c := range [][2]string{
		{"ID3D11DeviceContext.row(p, pitch, 199, b[0:1000]); ID3D11DeviceContext.Unmap(draw, read, 0, p)", ""},
		{"ID3D11DeviceContext.Unmap(draw, read, 0, p); ID3D11DeviceContext.row(p, pitch, 199, b[0:1000])", twice},
		{"ID3D11DeviceContext.Unmap(draw, read, 0, p); ID3D11DeviceContext.Unmap(draw, read, 0, p)", twice},
		{"ID3D11DeviceContext.row(p, pitch, 199, b[0:1000])", held},
		{"if pitch > 1000 { ID3D11DeviceContext.Unmap(draw, read, 0, p) }", held},
		{"case o { 'some(other) -> ID3D11DeviceContext.Unmap(draw, other, 0, p); 'none -> ID3D11DeviceContext.Unmap(draw, read, 0, p) }", "its own pResource is not known to be the same one"},
		{"ID3D11DeviceContext.row(p, pitch, 200, b[0:1000]); ID3D11DeviceContext.Unmap(draw, read, 0, p)", "requires 200 < `windows/d3d11/ID3D11DeviceContext`.down(pData)"},
		{"ID3D11DeviceContext.row(p, pitch, 199, b); ID3D11DeviceContext.Unmap(draw, read, 0, p)", "requires len(d) <= `windows/d3d11/ID3D11DeviceContext`.across(pData)"},
		{"ID3D11DeviceContext.row(p, 1000, 199, b[0:1000]); ID3D11DeviceContext.Unmap(draw, read, 0, p)", "requires 1000 == `windows/d3d11/ID3D11DeviceContext`.pitch(pData)"},
	} {
		out, err := bothTriples(t, d3dCounted, strings.Replace(d3dDevice, "BODY", strings.Replace(body, "WHAT", c[0], 1), 1), "windows")
		if c[1] == "" && (err != nil || out != "0 1") || c[1] != "" && (err == nil || !strings.Contains(err.Error(), c[1])) {
			t.Errorf("%s: %q, %v, want %q", c[0], out, err, c[1])
		}
	}
}

// A ROW BEGINS WHERE RowPitch SAYS, and not where the last one ended: rows of three bytes lie four apart here, and each is read as it was cleared to. Taken to lie three apart, the second would begin with the byte between, which
// is no part of the picture.
func TestARowBeginsWhereThePitchSays(t *testing.T) {
	t.Parallel()
	const body = `(a, _) = drawable(device, dxgiformat.DXGI_FORMAT_R8_UNORM, 3, 3)
            (b, _) = readable(device, dxgiformat.DXGI_FORMAT_R8_UNORM, 3, 3)
            case a { 'none -> (); 'some(drawn) -> case b { 'none -> (); 'some(read) -> {
                (v, _) = ID3D11Device.CreateRenderTargetView(device, drawn, 'none)
                case v { 'none -> (); 'some(v) -> ID3D11DeviceContext.ClearRenderTargetView(draw, v, array { 1, 0, 0, 0 }) }
                ID3D11DeviceContext.CopyResource(draw, read, drawn)
                (rows, pitch, _) = ID3D11DeviceContext.Map(draw, read, 0, d3d11.D3D11_MAP_READ, 0)
                case rows {
                    'none -> ()
                    'some(p) -> {
                        var t := array { 0 : _ ∈ 0..8 }
                        ID3D11DeviceContext.row(p, pitch, 0, t[0:3]); ID3D11DeviceContext.row(p, pitch, 1, t[3:6]); ID3D11DeviceContext.row(p, pitch, 2, t[6:9])
                        ID3D11DeviceContext.Unmap(draw, read, 0, p)
                        io.print_line(decimal(pitch))
                        loop i = 0 { i >= 9 -> (); else -> { io.print_line(decimal(t[i])); again(i + 1) } }
                    }
                }
            } } }`
	for _, target := range []string{"windows", "windows32"} {
		out, err := bothTriples(t, d3dCounted, strings.Replace(d3dDevice, "BODY", body, 1), target)
		pitch, rest, _ := strings.Cut(out, " ")
		if err != nil || rest != strings.TrimSpace(strings.Repeat("255 ", 9)) {
			t.Errorf("%s: %q, %v; want nine of 255", target, out, err)
		}
		if pitch == "3" {
			t.Errorf("%s: the rows lie with nothing between them, and this shows nothing of it", target)
		}
	}
}

// EACH OBJECT OF DIRECT3D'S IS GIVEN BACK ONCE: the device's own count is what it was, after a buffer, two textures and a view of one were made of it and used and a texture mapped; and a blob's bytes are copied before it is ended.
// The context has the device too, and is used after the count, so that it is not ended before. With no ending written the count is another.
func TestDirect3DsObjectsAreGivenBackOnce(t *testing.T) {
	planted.Beside(t)
	const body = `before = counted.owners(device)
            things(device, draw)
            things(device, draw)
            io.print_line(if counted.owners(device) == before { "same" } else { "another count" })
            ID3D11DeviceContext.Flush(draw)`
	const things = `
fn things(device, draw) {
    (b, _) = ID3D11Device.CreateBuffer(device, record { ByteWidth : 16, Usage : 0, BindFlags : d3d11.D3D11_BIND_VERTEX_BUFFER, CPUAccessFlags : 0, MiscFlags : 0, StructureByteStride : 0 }, 'none)
    case b { 'none -> io.print_line("no buffer"); 'some(b) -> { ID3D11DeviceContext.UpdateSubresource_floats(draw, b, array { 1, 2, 3, 4 }); one = counted.owners(b); if one != counted.owners(b) { io.print_line("a buffer's") } } }
    (a, _) = drawable(device, dxgiformat.DXGI_FORMAT_R8_UNORM, 3, 3)
    case a {
        'none -> io.print_line("no texture")
        'some(a) -> {
            one = counted.owners(a)
            (v, _) = ID3D11Device.CreateRenderTargetView(device, a, 'none)
            case v { 'none -> io.print_line("no view"); 'some(v) -> ID3D11DeviceContext.ClearRenderTargetView(draw, v, array { 1, 0, 0, 0 }) }
            if counted.owners(a) != one { io.print_line("a texture's") }
        }
    }
    (r, _) = readable(device, dxgiformat.DXGI_FORMAT_R8_UNORM, 3, 3)
    case r {
        'none -> io.print_line("no copy")
        'some(read) -> {
            (rows, _, _) = ID3D11DeviceContext.Map(draw, read, 0, d3d11.D3D11_MAP_READ, 0)
            case rows { 'none -> io.print_line("no rows"); 'some(p) -> ID3D11DeviceContext.Unmap(draw, read, 0, p) }
        }
    }
}
`
	src := strings.Replace(d3dDevice, "BODY", body, 1) + things
	for _, target := range []string{"windows", "windows32"} {
		if out, err := bothTriples(t, d3dCounted, src, target); err != nil || out != "same" {
			t.Errorf("%s: %q, %v; want the counts the same", target, out, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantNothingEnded, ir.PlantTakenIsKept = true, true
	out, err := bothTriples(t, d3dCounted, src, "windows")
	ir.PlantNothingEnded, ir.PlantTakenIsKept = false, false
	if err != nil || !strings.HasSuffix(out, "another count") {
		t.Errorf("with nothing ended: %q, %v; want another count", out, err)
	}
}

// WHAT THE COMPILER SAYS OF A SHADER IT REFUSES IS THE PROGRAM'S TO READ, with its line: a name that is none is X3004, and its text is another object's than the code's, which there is none of.
func TestAShadersFaultIsSaid(t *testing.T) {
	t.Parallel()
	const body = `(code, said, hr) = d3dcompiler.D3DCompile(utf8_encode("float4 ps() : SV_TARGET {\n return wrong; }"), "ps", "ps_4_0", 0, 0)
            io.print_line(case code { 'some(_) -> "code"; 'none -> if hr < 0 { "no code" } else { "no failure" } })
            case said { 'none -> io.print_line("nothing said"); 'some(m) -> case ID3D10Blob.bytes(m) { 'none -> (); 'some(b) -> if utf8_valid(b) { io.print_line(utf8_decode(b)) } } }`
	for _, target := range []string{"windows", "windows32"} {
		out, err := bothTriples(t, d3dCounted, strings.Replace(d3dDevice, "BODY", body, 1), target)
		if err != nil || !strings.HasPrefix(out, "no code ") || !strings.Contains(out, "(2,9") || !strings.Contains(out, "X3004") || !strings.Contains(out, "'wrong'") {
			t.Errorf("%s: %q, %v", target, out, err)
		}
	}
}

// A BUFFER IS FILLED WITH AS MANY FLOATS AS IT HAS ROOM FOR, and one that is never to change is not filled so: each of the others is refused.
func TestABufferIsFilledWhole(t *testing.T) {
	t.Parallel()
	const body = `(b, _) = ID3D11Device.CreateBuffer(device, record { ByteWidth : 16, Usage : USE, BindFlags : d3d11.D3D11_BIND_VERTEX_BUFFER, CPUAccessFlags : 0, MiscFlags : 0, StructureByteStride : 0 }, 'none)
            case b { 'none -> (); 'some(b) -> { ID3D11DeviceContext.UpdateSubresource_floats(draw, b, array { GIVEN }); io.print_line("filled") } }`
	for _, c := range [][3]string{
		{"d3d11.D3D11_USAGE_DEFAULT", "1, 2, 3, 4", ""},
		{"d3d11.D3D11_USAGE_DEFAULT", "1, 2, 3", "extent(pDstResource) == 4 * len(pSrcData)"},
		{"d3d11.D3D11_USAGE_DEFAULT", "1, 2, 3, 4, 5", "extent(pDstResource) == 4 * len(pSrcData)"},
		{"d3d11.D3D11_USAGE_DYNAMIC", "1, 2, 3, 4", "usage(pDstResource) == 0"},
	} {
		out, err := bothTriples(t, d3dCounted, strings.Replace(d3dDevice, "BODY", strings.Replace(strings.Replace(body, "USE", c[0], 1), "GIVEN", c[1], 1), 1), "windows")
		if c[2] == "" && (err != nil || out != "filled") || c[2] != "" && (err == nil || !strings.Contains(err.Error(), c[2])) {
			t.Errorf("%s of %s: %q, %v, want %q", c[0], c[1], out, err, c[2])
		}
	}
}

// AN OBJECT IS TOLD TO KEEP NO OTHER. SetPrivateDataInterface has an object count the one it is given, and nobody counts the apartment that one may be of: a link of the shell's given to a factory, and its apartment left, is a program
// that died of an access violation at the factory's end (d3d11-2027-01-01), and no claim says that what one has already rests on another from now on. So the method is left out of each interface that has it (prose_dxgi.tsv,
// prose_d3d11.tsv) and the program is refused. By a declaration that says what the header does, which is not run, it is accepted.
func TestAnObjectIsToldToKeepNoOther(t *testing.T) {
	t.Parallel()
	const decl = `module over {
    use windows/dxgi/IDXGIObject
    use windows/guiddef
    use windows/unknwnbase/IUnknown
    use windows/winnt
    pub fn keep(This ∈ IDXGIObject.IDXGIObject, Name ∈ guiddef.GUID, pUnknown ∈ Option(IUnknown.IUnknown)) (r ∈ winnt.HRESULT) ensure This' ↦ _ && pUnknown' ↦ _ { host expr call This[0][4](This, &Name, pUnknown) stdcall }
}
`
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "windows"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "windows", "over.oro"), []byte(decl), 0o644); err != nil {
		t.Fatal(err)
	}
	const body = `use io
use over
use result
use windows/com
use windows/d3d11/ID3D11Device
use windows/d3d11/ID3D11DeviceChild
use windows/dxgi
use windows/dxgi/IDXGIFactory1
use windows/dxgi/IDXGIObject
use windows/shobjidl_core/ShellLink

fn lend(f ∈ IDXGIFactory1.IDXGIFactory1) (Int) {
    case com.enter() { result.'err(hr) -> hr; result.'ok(a) -> case ShellLink.new(a) { result.'err(hr) -> hr; result.'ok(link) ->
        KEEP(f, record { Data1 : 1, Data2 : 2, Data3 : 3, Data4 : array { 1, 2, 3, 4, 5, 6, 7, 8 } }, 'some(link))
    } }
}

export fn main() {
    case dxgi.new() { result.'err(hr) -> io.print_line(decimal(hr)); result.'ok(f) -> {
        io.print_line(decimal(lend(f)))
        (_, hr) = IDXGIFactory1.EnumAdapters1(f, 0)
        io.print_line(decimal(hr))
    } }
}
`
	for _, keep := range []string{"over.keep", "IDXGIObject.SetPrivateDataInterface", "ID3D11Device.SetPrivateDataInterface", "ID3D11DeviceChild.SetPrivateDataInterface"} {
		src := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(src, []byte(strings.Replace(body, "KEEP", keep, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		err := run(dir+string(os.PathListSeparator)+"../../targets", src, "windows", filepath.Join(t.TempDir(), "p.exe"), "../../lib", false, false, "")
		if keep == "over.keep" && err != nil || keep != "over.keep" && (err == nil || !strings.Contains(err.Error(), "SetPrivateDataInterface")) {
			t.Errorf("%s: %v", keep, err)
		}
	}
}
