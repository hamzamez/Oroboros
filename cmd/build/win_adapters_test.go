//go:build windows

package build

import (
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// dxgiRect is a RECT, and dxgiBox what the program says of one.
type dxgiRect struct{ left, top, right, bottom int32 }

func dxgiBox(r dxgiRect) string {
	return fmt.Sprintf("%dx%d at %d,%d", r.right-r.left, r.bottom-r.top, r.left, r.top)
}

// dxgiCall is a method of an object, by its place in the table.
func dxgiCall(p uintptr, place int, args ...uintptr) uint32 {
	table := *(*unsafe.Pointer)(*(*unsafe.Pointer)(unsafe.Pointer(&p)))
	r, _, _ := syscall.SyscallN(*(*uintptr)(unsafe.Add(table, place*int(unsafe.Sizeof(p)))), append([]uintptr{p}, args...)...)
	return uint32(r)
}

// dxgiLines is what the program should say, by the same calls made here, whose structs, numbers and places are written by hand; and the names of the adapters that are no software.
func dxgiLines(t *testing.T) (want string, cards []string) {
	const notFound = 0x887A0002
	iid := syscall.GUID{Data1: 0x770aae78, Data2: 0xf26f, Data3: 0x4dba, Data4: [8]byte{0xa8, 0x29, 0x25, 0x3c, 0x83, 0xd1, 0xb3, 0x87}}
	var f uintptr
	if r, _, _ := syscall.NewLazyDLL("dxgi.dll").NewProc("CreateDXGIFactory1").Call(uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&f))); f == 0 {
		return fmt.Sprintf("no factory: %d\n", int32(r)), nil
	}
	defer dxgiCall(f, 2)
	n := 0
	for ; ; n++ {
		var a uintptr
		if r := dxgiCall(f, 12, uintptr(n), uintptr(unsafe.Pointer(&a))); a == 0 {
			if r != notFound {
				t.Fatalf("the list of adapters ends with %#x", r)
			}
			break
		}
		var d struct {
			description                         [128]uint16
			vendor, device, subsystem, revision uint32
			video, system, shared               uintptr
			low                                 uint32
			high                                int32
			flags                               uint32
		}
		if r := dxgiCall(a, 10, uintptr(unsafe.Pointer(&d))); r != 0 {
			t.Fatalf("adapter %d says nothing of itself: %#x", n, r)
		}
		name := syscall.UTF16ToString(d.description[:])
		want += fmt.Sprintf("%s: %d MB of its own, %d MB shared", name, d.video>>20, d.shared>>20)
		if d.flags&2 != 0 {
			want += ", software"
		} else {
			cards = append(cards, name)
		}
		want += "\n"
		for i := 0; ; i++ {
			var o uintptr
			if r := dxgiCall(a, 7, uintptr(i), uintptr(unsafe.Pointer(&o))); o == 0 {
				if r != notFound {
					t.Fatalf("adapter %d's list of displays ends with %#x", n, r)
				}
				break
			}
			var d struct {
				name     [32]uint16
				at       dxgiRect
				attached int32
				rotation int32
				monitor  uintptr
			}
			if r := dxgiCall(o, 7, uintptr(unsafe.Pointer(&d))); r != 0 {
				t.Fatalf("adapter %d's display %d says nothing of itself: %#x", n, i, r)
			}
			want += "  " + syscall.UTF16ToString(d.name[:]) + ": " + dxgiBox(d.at)
			if d.attached == 0 {
				want += ", off"
			}
			want += "\n"
			dxgiCall(o, 2)
		}
		dxgiCall(a, 2)
	}
	return want + fmt.Sprintf("%d adapters\n", n), cards
}

// THE ADAPTERS (examples/win/adapters.oro) ARE THOSE THE SAME CALLS ANSWER GO, on both triples, each name, memory and display; and what the machine says another way agrees: WMI names each adapter that is no software, and each
// monitor of the desktop is a display of one of them, of its size and at its place. A machine may have no adapter, and no display: then the lists are compared empty. A process of 32 bits has a SIZE_T of 32, and
// its memory is not compared.
func TestTheAdaptersAreGos(t *testing.T) {
	t.Parallel()
	memory := regexp.MustCompile(`(\d+) MB of its own, (\d+) MB shared`)
	for _, target := range []string{"windows", "windows32"} {
		got := winRun(t, "adapters", target, ".")
		want, cards := dxgiLines(t) // after it, so that a display that came or went in the compile is in both
		if target == "windows32" {
			for _, m := range memory.FindAllStringSubmatch(got, -1) {
				if len(m[1]) > 4 || len(m[2]) > 4 || m[1] > "4095" && len(m[1]) == 4 || m[2] > "4095" && len(m[2]) == 4 {
					t.Errorf("windows32: %s is more than 32 bits say", m[0])
				}
			}
			got, want = memory.ReplaceAllString(got, "its memory"), memory.ReplaceAllString(want, "its memory")
		}
		if got != want {
			t.Errorf("%s:\n%s\nwant\n%s", target, got, want)
			continue
		}
		if target != "windows" {
			continue
		}
		b, err := exec.Command("powershell", "-NoProfile", "-Command", "[Console]::OutputEncoding = [Text.Encoding]::UTF8; (Get-CimInstance Win32_VideoController).Name").Output()
		if err != nil {
			t.Fatal(err)
		}
		named := strings.Split(strings.ReplaceAll(strings.TrimSpace(string(b)), "\r", ""), "\n")
		for _, c := range cards {
			if !slices.Contains(named, strings.TrimSpace(c)) {
				t.Errorf("%q is an adapter here, and WMI names %q", c, named)
			}
		}
		for _, m := range desktopMonitors(t) {
			if !strings.Contains(got, "  "+m+"\n") {
				t.Errorf("the desktop has a monitor %s, which is in no line of\n%s", m, got)
			}
		}
	}
}

// desktopMonitors are user32's, each its name, its size and its place; one of no display, which a session nobody looks at has, is left out.
func desktopMonitors(t *testing.T) (all []string) {
	user := syscall.NewLazyDLL("user32.dll")
	each := syscall.NewCallback(func(m, dc, rc, data uintptr) uintptr {
		info := struct {
			size     uint32
			at, free dxgiRect
			flags    uint32
			name     [32]uint16
		}{size: 104}
		if r, _, err := user.NewProc("GetMonitorInfoW").Call(m, uintptr(unsafe.Pointer(&info))); r == 0 {
			t.Error(err)
		}
		if n := syscall.UTF16ToString(info.name[:]); strings.HasPrefix(n, `\\.\DISPLAY`) {
			all = append(all, n+": "+dxgiBox(info.at))
		}
		return 1
	})
	user.NewProc("EnumDisplayMonitors").Call(0, 0, each, 0)
	return all
}

// EACH OBJECT OF DXGI'S IS GIVEN BACK ONCE: the factory's own count, asked by a second owner made and ended, is what it was after every adapter and every display was asked for and read; and an adapter's, after its displays. With no
// ending written, and nobody to see it, the counts are others, where the machine has an adapter.
func TestDXGIsObjectsAreGivenBackOnce(t *testing.T) {
	planted.Beside(t)
	const decl = `module counted {
    use windows/unknwnbase/IUnknown
    fn up(p ∈ IUnknown.IUnknown) (n ∈ 0..2^32-1) ensure p' ↦ _ { host expr call p[0][1](p) stdcall }
    fn down(p ∈ IUnknown.IUnknown) (n ∈ 0..2^32-1) ensure p' ↦ _ { host expr call p[0][2](p) stdcall }
    pub fn owners(p ∈ IUnknown.IUnknown) (0..2^32-1) { ignore(up(p)); down(p) }
}
`
	const src = `use io
use counted
use result
use windows/dxgi
use windows/dxgi/IDXGIAdapter
use windows/dxgi/IDXGIFactory1
use windows/dxgi/IDXGIOutput

fn displays(a) (0..100) {
    loop i = 0 { i >= 100 -> i; else -> { (o, _) = IDXGIAdapter.EnumOutputs(a, i); case o { 'none -> i; 'some(o) -> { (_, hr) = IDXGIOutput.GetDesc(o); if hr < 0 { io.print_line("no display") }; again(i + 1) } } } }
}

export fn main() () {
    case dxgi.new() {
        result.'err(_) -> io.print_line("none")
        result.'ok(f) -> {
            before = counted.owners(f)
            bad = loop i = 0, bad = 0 {
                i >= 100 -> bad
                else -> {
                    (a, _) = IDXGIFactory1.EnumAdapters1(f, i)
                    case a {
                        'none -> bad
                        'some(a) -> {
                            one = counted.owners(a)
                            n = displays(a) + displays(a)
                            again(i + 1, if counted.owners(a) == one || n == 200 { bad } else { bad + 1 })
                        }
                    }
                }
            }
            io.print_line(if counted.owners(f) == before { "same" } else { "another count" })
            io.print_line(decimal(bad))
        }
    }
}
`
	for _, target := range []string{"windows", "windows32"} {
		if out, err := bothTriples(t, decl, src, target); err != nil || out != "same 0" && out != "none" {
			t.Errorf("%s: %q, %v; want the counts the same", target, out, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	if _, cards := dxgiLines(t); len(cards) == 0 {
		return
	}
	ir.PlantNothingEnded, ir.PlantTakenIsKept = true, true
	out, err := bothTriples(t, decl, src, "windows")
	ir.PlantNothingEnded, ir.PlantTakenIsKept = false, false
	if err != nil || !strings.HasPrefix(out, "another count") {
		t.Errorf("with nothing ended: %q, %v; want another count", out, err)
	}
}

// A DISPLAY READ AFTER ITS END IS REFUSED, with what ended it: a program cannot end one by the kind's own Release, which is the compiler's to call; and by an ending a target's file declares, it is ended once and is not
// read again. The same program without the read is accepted.
func TestADisplayIsNotReadAfterItsEnd(t *testing.T) {
	t.Parallel()
	const decl = `module over {
    use windows/dxgi/IDXGIOutput
    pub fn done(p ∈ IDXGIOutput.IDXGIOutput) () where p ↦ _ { host stmt call p[0][2](p) stdcall }
}
`
	const src = `use over
use result
use windows/dxgi
use windows/dxgi/IDXGIAdapter
use windows/dxgi/IDXGIFactory1
use windows/dxgi/IDXGIOutput

export fn main() () {
    case dxgi.new() {
        result.'err(_) -> ()
        result.'ok(f) -> {
            (a, _) = IDXGIFactory1.EnumAdapters1(f, 0)
            case a { 'none -> (); 'some(a) -> { (o, _) = IDXGIAdapter.EnumOutputs(a, 0); case o { 'none -> (); 'some(o) -> { BODY } } } }
        }
    }
}
`
	for _, c := range [][2]string{
		{"ignore(IDXGIOutput.GetDesc(o)); over.done(o)", ""},
		{"over.done(o); ignore(IDXGIOutput.GetDesc(o))", "over.done takes it, and it is used after that"},
		{"over.done(o); over.done(o)", "over.done takes it, and it is used after that"},
		{"IDXGIOutput.Release(o)", "defines Release and does not make it `pub`"},
	} {
		_, err := bothTriples(t, decl, strings.Replace(src, "BODY", c[0], 1), "windows")
		if c[1] == "" && err != nil || c[1] != "" && (err == nil || !strings.Contains(err.Error(), c[1])) {
			t.Errorf("%s: %v, want %q", c[0], err, c[1])
		}
	}
}

// AN OBJECT HAS THE METHODS OF WHAT ITS INTERFACE EXTENDS, two steps up: a factory keeps three bytes for a program as any object of DXGI's does, and says how many they were.
func TestAnObjectHasItsBasesMethods(t *testing.T) {
	t.Parallel()
	const src = `use io
use result
use windows/dxgi
use windows/dxgi/IDXGIFactory1
use windows/dxgi/IDXGIObject

export fn main() () {
    case dxgi.new() {
        result.'err(_) -> io.print_line("none")
        result.'ok(f) -> {
            mine = record { Data1 : 1, Data2 : 2, Data3 : 3, Data4 : array { 4, 5, 6, 7, 8, 9, 10, 11 } }
            before = IDXGIFactory1.IsCurrent(f)
            hr = IDXGIObject.SetPrivateData(f, mine, array { 70, 80, 90 })
            var b := array { 0 : _ ∈ 0..7 }
            var n := 8
            got = IDXGIObject.GetPrivateData(f, mine, n, b)
            io.print_line(decimal(hr) ++ " " ++ decimal(got) ++ " " ++ decimal(n) ++ " " ++ decimal(b[0]) ++ " " ++ decimal(b[2]) ++ " " ++ decimal(b[3]) ++ " " ++ decimal(before))
        }
    }
}
`
	for _, target := range []string{"windows", "windows32"} {
		if out, err := bothTriples(t, "", src, target); err != nil || out != "0 0 3 70 90 0 1" && out != "none" {
			t.Errorf("%s: %q, %v; want 0 0 3 70 90 0 1", target, out, err)
		}
	}
}
