package emit_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/gauntlet/stdlib/winhdr"
	"github.com/hamzamez/oroboros/planted"
)

// A HOST STRUCT'S LAYOUT IS CHECKED, NEVER TRUSTED (llvm.md §6b, ADR 0128 item
// 10): every struct a Windows target declares, on both triples, its derived
// size, alignment and each field's offset stated to clang as _Static_asserts
// against the Windows SDK's own definition. rust-bindgen's layout tests and
// GHC's hsc2hs ask the C compiler the same question. The fault that ignores a
// packing must fail it: richedit.h's pack(4) makes FORMATRANGE 4-aligned on
// x86_64, where its natural alignment is 8.
func TestAStructsLayoutIsTheCCompilers(t *testing.T) {
	clang := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "LLVM", "bin", "clang.exe")
	if _, err := os.Stat(clang); err != nil {
		t.Skipf("no clang at %s: the layout is checked where LLVM is installed (CLAUDE.md)", clang)
	}
	check := func(target, triple string) (int, error) {
		tg, err := emit.LoadTarget(filepath.Join("..", "targets", target))
		if err != nil {
			t.Fatal(err)
		}
		// those a person laid out: what the generator drafted is asked of its own header (gauntlet/stdlib's TestWin32sDraftsAreClangs)
		hand, err := winhdr.ReadHand(filepath.Join("..", "targets"))
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for n := range tg.Layouts {
			mod, set, _ := strings.Cut(strings.TrimPrefix(n, "windows/"), ".")
			if mod == "object" || strings.HasSuffix(set, "Methods") { // the block of an object of the program's own, whose fields no header names (targets/win32/object.oro)
				continue
			}
			if h := hand[mod]; h != nil && h.Sets[core.Spell(set)] != "" {
				names = append(names, n)
			}
		}
		sort.Strings(names)
		var b strings.Builder
		b.WriteString("#define WIN32_LEAN_AND_MEAN\n#include <winsock2.h>\n#include <ws2tcpip.h>\n#include <windows.h>\n#include <wintrust.h>\n#include <winhttp.h>\n#include <lm.h>\n#include <commdlg.h>\n#include <richedit.h>\n#include <shellapi.h>\n#include <commctrl.h>\n#include <mmsystem.h>\n#include <mmreg.h>\n#include <msacm.h>\n#include <msi.h>\n#include <psapi.h>\n#include <lm.h>\n#include <wincred.h>\n#include <winevt.h>\n#include <wtsapi32.h>\n#include <wlanapi.h>\n#include <windns.h>\n#include <wininet.h>\n#include <winspool.h>\n#include <stddef.h>\n" +
			// a WM_COPYDATA's struct as it is sent, its bytes a table, and as it is received, their address
			"typedef COPYDATASTRUCT COPYDATA;\n" +
			// Direct3D's: two elements of a vertex one after the other, a table's in C, and a table of one buffer, one view and one number (targets/win32/d3d11.oro)
			"#include <d3d11.h>\ntypedef struct { D3D11_INPUT_ELEMENT_DESC first, second; } D3D11_INPUT_ELEMENT_DESC_two;\ntypedef struct { ID3D11Buffer *buffer; } ONE_BUFFER;\n" +
			"typedef struct { ID3D11RenderTargetView *view; } ONE_VIEW;\ntypedef struct { UINT n; } ONE_NUMBER;\n" +
			// what lies at an address, an address and a number (targets/win32/held.oro), which no header names
			"typedef struct { ULONG_PTR at; } Address;\ntypedef struct { DWORD n; } Number;\n" +
			// a table of one name, as the restart manager takes its files (targets/win32/restartmanager.oro)
			"typedef struct { LPCSTR path; } ONE_PATH;\n" +
			// handles one after another, a table's in C (targets/win32/waits.oro), and a credential as it is written, its fields CREDENTIALA's
			"typedef struct { HANDLE a, b; } HANDLES_2;\ntypedef struct { HANDLE a, b, c; } HANDLES_3;\ntypedef struct { HANDLE a, b, c, d; } HANDLES_4;\ntypedef struct { HANDLE a, b; } WAITABLES_2;\ntypedef struct { HANDLE a, b, c; } WAITABLES_3;\ntypedef struct { HANDLE a, b, c, d; } WAITABLES_4;\n" +
			"typedef CREDENTIALA Written;\n" +
			// the file of a debug event that has one, the first field of its union's two (targets/win32/debugapi.oro)
			"typedef struct { HANDLE hFile; } EVENT_FILE;\n" +
			// a table of one entry, as wincrypt.h takes the pieces of what is signed, their lengths, the certificates put beside a signature and the uses a chain is asked for (targets/win32/wincrypt.oro)
			"typedef struct { const BYTE *piece; } ONE_PIECE;\ntypedef struct { DWORD n; } ONE_LENGTH;\ntypedef struct { PCCERT_CONTEXT c; } ONE_CERTIFICATE;\ntypedef struct { LPSTR oid; } ONE_USAGE;\n" +
			// a VARIANT's union by its two words, of which i686 has the first two halves (targets/win32/oaidl.oro)
			"#define lo llVal\n#define hi pRecInfo\n" +
			// the first of the two as what its value owns (targets/win32/variant.oro), and two indices and two bounds, tables in C (targets/win32/safearray.oro)
			"#define held byref\ntypedef struct { LONG first, second; } LONG_2;\ntypedef struct { SAFEARRAYBOUND first, second; } SAFEARRAYBOUND_2;\n" +
			// a hash of four numbers, an array's in C
			"#define LastWrittenLow LastWritten.dwLowDateTime\n#define LastWrittenHigh LastWritten.dwHighDateTime\n#define HashPart1 dwData[0]\n#define HashPart2 dwData[1]\n#define HashPart3 dwData[2]\n#define HashPart4 dwData[3]\n")
		for _, n := range names {
			// the struct's C name, as the header spells it: INIT_ONCE, whose
			// core name is INIT-ONCE (σ_J's inverse, as each label is)
			c := core.Spell(n[strings.LastIndex(n, ".")+1:])
			labels, offs, size, align, err := tg.FieldLayout(n)
			if err != nil {
				t.Fatalf("%s on %s: %v", n, target, err)
			}
			if (c == "VARIANT" || c == "VARIANT_owned") && target == "windows32" { // eight there, of its union's widest: one goes by value, and a stdcall of i686 has its arguments at four, and the other by an address, which Windows asks no more of
				align = 8
			}
			// A STRUCT OF ONE PURPOSE has its name and a word of ours in small letters, STARTUPINFOA_told, and is laid out as it is
			if i := strings.LastIndex(c, "_"); i > 0 && c[i+1:] != "two" && c[i+1:] != "" && strings.ToLower(c[i+1:]) == c[i+1:] && strings.Trim(c[i+1:], "0123456789") != "" {
				fmt.Fprintf(&b, "typedef %s %s;\n", c[:i], c)
			}
			// A HEAD IS A STRUCT'S FIELDS UP TO ONE, a union no set says or what is the host's own, and is copied out of it: its bytes are those before that field, and its alignment is its own
			if next := (map[string]string{"DNS_RECORDA_head": "Data", "ACMSTREAMHEADER_head": "dwReservedDriver"})[c]; next != "" {
				fmt.Fprintf(&b, "_Static_assert(offsetof(%s, %s) == %d, \"%s's bytes on %s\");\n", c, next, size, c, target)
			} else {
				fmt.Fprintf(&b, "_Static_assert(sizeof(%s) == %d, \"%s's size on %s\");\n", c, size, c, target)
				fmt.Fprintf(&b, "_Static_assert(_Alignof(%s) == %d, \"%s's alignment on %s\");\n", c, align, c, target)
			}
			for i, l := range labels {
				fmt.Fprintf(&b, "_Static_assert(offsetof(%s, %s) == %d, \"%s.%s's offset on %s\");\n",
					c, strings.ReplaceAll(strings.ReplaceAll(l, "-", "_"), "`", ""), offs[i], c, strings.ReplaceAll(l, "-", "_"), target)
			}
		}
		src := filepath.Join(t.TempDir(), "layout.c")
		if err := os.WriteFile(src, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(clang, "--target="+triple, "-fsyntax-only", "-ferror-limit=0", src).CombinedOutput()
		if err != nil {
			return len(names), fmt.Errorf("%v\n%s", err, out)
		}
		return len(names), nil
	}
	for _, c := range []struct{ target, triple string }{
		{"windows", "x86_64-pc-windows-msvc"}, {"windows32", "i686-pc-windows-msvc"},
	} {
		n, err := check(c.target, c.triple)
		if err != nil {
			t.Errorf("%s: a derived layout is not clang's: %v", c.target, err)
		}
		if n < 5 {
			t.Errorf("%s declares %d structs; the check checks nothing it does not read", c.target, n)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantNestedByValue = true
	_, err := check("windows", "x86_64-pc-windows-msvc")
	emit.PlantNestedByValue = false
	if err == nil || !strings.Contains(err.Error(), "HDLAYOUT's size") {
		t.Errorf("a nested struct by pointer laid out in the struct still agrees with clang: the check cannot fail (%v)", err)
	}
	emit.PlantNaturalLayout = true
	defer func() { emit.PlantNaturalLayout = false }()
	if _, err := check("windows", "x86_64-pc-windows-msvc"); err == nil || !strings.Contains(err.Error(), "FORMATRANGE's alignment") {
		t.Errorf("a layout that ignores pack(4) still agrees with clang: the check cannot fail (%v)", err)
	}
	// and the data model's pack(1): PRINTDLGA laid out naturally on i686 is
	// 68 bytes, where commdlg.h's `#if !defined(_WIN64)` makes it 66
	if _, err := check("windows32", "i686-pc-windows-msvc"); err == nil || !strings.Contains(err.Error(), "PRINTDLGA's size") {
		t.Errorf("a layout that ignores the model's pack(1) still agrees with clang (%v)", err)
	}
}
