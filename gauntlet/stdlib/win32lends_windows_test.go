package stdlib

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// WHAT IS SAID NOT TO BE KEPT IS TAKEN AWAY. Each case calls a function lends.tsv says `lends` of, with a page of its own; the page is then made inaccessible, and what the call left behind is used. A function that kept the address
// stops the process or fails the use. IT ONLY REFUTES: a function may keep what these uses do not read. None shows a window or changes the machine. The planted one is UpdateProcThreadAttribute, which keeps its value and says so.

type ptr = unsafe.Pointer

// w32 calls a function; what its arguments point to stays where it is until it answers.
//
//go:uintptrescapes
func w32(dll, f string, a ...uintptr) uintptr {
	r, _, _ := syscall.NewLazyDLL(dll + ".dll").NewProc(f).Call(a...)
	return r
}

// lentPage is a page of its own holding b, and how to take it away.
func lentPage(b []byte) (uintptr, func()) {
	p := w32("kernel32", "VirtualAlloc", 0, 4096, 0x3000, 4)
	w32("ntdll", "RtlMoveMemory", p, uintptr(ptr(unsafe.SliceData(append(b, 0, 0)))), uintptr(len(b)+2))
	return p, func() {
		var old uint32
		if w32("kernel32", "VirtualProtect", p, 4096, 1, uintptr(ptr(&old))) == 0 || w32("kernel32", "IsBadReadPtr", p, 1) == 0 {
			panic("the page is still there")
		}
	}
}

func wide(s string) (b []byte) {
	for _, c := range syscall.StringToUTF16(s) {
		b = append(b, byte(c), byte(c>>8))
	}
	return b
}

const taken = "oroboros-lends"

// takings are the cases: a call given a page, the page taken away, and whether what is left is right.
var takings = map[string]func() bool{
	"kernel32.CreateSemaphoreA": func() bool {
		p, gone := lentPage([]byte(taken))
		h := w32("kernel32", "CreateSemaphoreA", 0, 1, 1, p)
		gone()
		o := w32("kernel32", "OpenSemaphoreA", 0x100000, 0, uintptr(ptr(unsafe.StringData(taken+"\x00"))))
		return h != 0 && o != 0
	},
	"kernel32.SetEnvironmentVariableA": func() bool {
		p, gone := lentPage([]byte(taken))
		w32("kernel32", "SetEnvironmentVariableA", p, p)
		gone()
		return os.Getenv(taken) == taken
	},
	"kernel32.AddAtomA": func() bool {
		p, gone := lentPage([]byte(taken))
		a := w32("kernel32", "AddAtomA", p)
		gone()
		return a != 0 && w32("kernel32", "FindAtomA", uintptr(ptr(unsafe.StringData(taken+"\x00")))) == a
	},
	"kernel32.SetThreadDescription": func() bool {
		p, gone := lentPage(wide(taken))
		t := w32("kernel32", "GetCurrentThread")
		w32("kernel32", "SetThreadDescription", t, p)
		gone()
		var s *uint16
		w32("kernel32", "GetThreadDescription", t, uintptr(ptr(&s)))
		return s != nil && syscall.UTF16ToString(unsafe.Slice(s, len(taken)+1)) == taken
	},
	"oleaut32.SysAllocString": func() bool {
		p, gone := lentPage(wide(taken))
		s := w32("oleaut32", "SysAllocString", p)
		gone()
		return s != 0 && w32("oleaut32", "SysStringLen", s) == uintptr(len(taken))
	},
	"msi.MsiRecordSetStringA": func() bool {
		p, gone := lentPage([]byte(taken))
		r := w32("msi", "MsiCreateRecord", 1)
		w32("msi", "MsiRecordSetStringA", r, 1, p)
		gone()
		return w32("msi", "MsiRecordDataSize", r, 1) == uintptr(len(taken))
	},
	"rpcrt4.RpcStringBindingComposeA": func() bool {
		p, gone := lentPage([]byte("ncalrpc"))
		var s uintptr
		w32("rpcrt4", "RpcStringBindingComposeA", 0, p, 0, 0, 0, uintptr(ptr(&s)))
		gone()
		return s != 0 && w32("kernel32", "lstrlenA", s) >= 7
	},
	"gdi32.CreateFontA": func() bool {
		p, gone := lentPage([]byte("Courier New"))
		f := w32("gdi32", "CreateFontA", 12, 0, 0, 0, 400, 0, 0, 0, 0, 0, 0, 0, 0, p)
		gone()
		dc := w32("gdi32", "CreateCompatibleDC", 0)
		w32("gdi32", "SelectObject", dc, f)
		var name [32]byte
		w32("gdi32", "GetTextFaceA", dc, 32, uintptr(ptr(&name)))
		return strings.HasPrefix(string(name[:]), "Courier New")
	},
	"gdi32.StretchDIBits": func() bool {
		head := [10]uint32{40, 4, 4, 1 | 32<<16}
		dc := w32("gdi32", "CreateCompatibleDC", 0)
		var at uintptr
		bm := w32("gdi32", "CreateDIBSection", dc, uintptr(ptr(&head)), 0, uintptr(ptr(&at)), 0, 0)
		w32("gdi32", "SelectObject", dc, bm)
		p, gone := lentPage([]byte(strings.Repeat("\x11\x22\x33\x00", 16)))
		w32("gdi32", "StretchDIBits", dc, 0, 0, 4, 4, 0, 0, 4, 4, p, uintptr(ptr(&head)), 0, 0xCC0020)
		gone()
		w32("gdi32", "GdiFlush")
		return w32("gdi32", "GetPixel", dc, 3, 3) == 0x112233
	},
	"user32.CreateAcceleratorTableA": func() bool {
		p, gone := lentPage([]byte{1, 0, 65, 0, 7, 0})
		h := w32("user32", "CreateAcceleratorTableA", p, 1)
		gone()
		var back [6]byte
		return w32("user32", "CopyAcceleratorTableA", h, uintptr(ptr(&back)), 1) == 1 && back[2] == 65
	},
	"user32.CreateIcon": func() bool {
		p, gone := lentPage([]byte(strings.Repeat("\x55", 128)))
		h := w32("user32", "CreateIcon", 0, 32, 32, 1, 1, p, p)
		gone()
		dc := w32("gdi32", "CreateCompatibleDC", 0)
		return h != 0 && w32("user32", "DrawIcon", dc, 0, 0, h) != 0
	},
	"ws2_32.bind": func() bool {
		var d [512]byte
		w32("ws2_32", "WSAStartup", 0x202, uintptr(ptr(&d)))
		s := w32("ws2_32", "socket", 2, 2, 17)
		p, gone := lentPage([]byte{2, 0, 0, 0, 127, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0})
		w32("ws2_32", "bind", s, p, 16)
		gone()
		var name [16]byte
		n := int32(16)
		w32("ws2_32", "getsockname", s, uintptr(ptr(&name)), uintptr(ptr(&n)))
		return name[4] == 127 && name[2]|name[3] != 0
	},
	"d3dcompiler.D3DCompile":                    compiledOfAPage,
	"d3d11/ID3D11Device":                        drawnOfAPage,
	"planted.UpdateProcThreadAttribute":         func() bool { return started(true) },
	"planted.UpdateProcThreadAttribute, unhurt": func() bool { return started(false) },
}

// started makes a process that ends at once, with a value in its attributes, taken away before or not.
func started(take bool) bool {
	var list [256]uint64
	n := uintptr(len(list) * 8)
	w32("kernel32", "InitializeProcThreadAttributeList", uintptr(ptr(&list)), 1, 0, uintptr(ptr(&n)))
	p, gone := lentPage([]byte{1, 0, 0, 0, 0, 0, 0, 0}) // PROCESS_CREATION_MITIGATION_POLICY_DEP_ENABLE
	w32("kernel32", "UpdateProcThreadAttribute", uintptr(ptr(&list)), 0, 0x20007, p, 8, 0, 0)
	if take {
		gone()
	}
	var si [14]uint64 // STARTUPINFOEXA
	si[0], si[13] = 112, uint64(uintptr(ptr(&list)))
	var pi [3]uint64
	line := []byte("cmd.exe /c exit\x00")
	return w32("kernel32", "CreateProcessA", 0, uintptr(ptr(&line[0])), 0, 0, 0, 0x08080000, 0, 0, uintptr(ptr(&si)), uintptr(ptr(&pi))) != 0
}

func TestWhatIsLentMayBeTakenAway(t *testing.T) {
	const which = "ORO_LENDS_CASE"
	if c := os.Getenv(which); c != "" { // the process that may be stopped
		if !takings[c]() {
			fmt.Println("wrong")
			os.Exit(3)
		}
		os.Exit(0)
	}
	for c := range takings {
		cmd := exec.Command(os.Args[0], "-test.run=^TestWhatIsLentMayBeTakenAway$")
		cmd.Env = append(os.Environ(), which+"="+c)
		out, err := cmd.CombinedOutput()
		if kept := c == "planted.UpdateProcThreadAttribute"; (err != nil) != kept {
			t.Errorf("%s: %v: %s", c, err, out[:min(len(out), 400)])
		}
	}
}
