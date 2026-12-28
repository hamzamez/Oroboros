//go:build windows

package build

import (
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// THE EIGHTH STAGE (wineight-2026-12-26): what a call answers where it failed, and a line of any letters.

// ranWith is what a program says, built for x86_64 with the targets of a folder.
func ranWith(t *testing.T, targets, src string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := strings.TrimSuffix(p, "oro") + "exe"
	if err := run(targets, p, "windows", exe, filepath.Join("..", "..", "lib"), false, false, ""); err != nil {
		t.Fatal(err)
	}
	b, err := exec.Command(exe).Output()
	if err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	return strings.Join(strings.Fields(string(b)), " ")
}

// changedTargets is a copy of the targets with one text of one of Windows' headers in place of another.
func changedTargets(t *testing.T, header, from, to string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "targets"))); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "win32", header+".oro")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(b), from) < 1 {
		t.Fatalf("%s has no %q to plant in", header, from)
	}
	if err := os.WriteFile(p, []byte(strings.ReplaceAll(string(b), from, to)), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestAListSaysHowItEnded holds what Windows lists to `(bad, r)`: Windows' error where it could not tell them, and 0 where it came to the end, of a list of nothing too. Until 2026-12-26 each answered r alone, and a list that failed
// was a short one. Go asked each of these calls by itself for its error (wineight §3).
func TestAListSaysHowItEnded(t *testing.T) {
	planted.Beside(t)
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	const uses = "use win/print\nuse windows/handleapi\nuse windows/imagehlp\nuse windows/libloaderapi\nuse windows/processthreadsapi\nuse windows/setupapi\nuse windows/stringapiset\nuse windows/tlhelp32\nuse windows/wincrypt\nuse windows/winnls\n" +
		"fn told(r) { (bad, n) = r; ignore(print.print_str(decimal(bad) ++ (if n > 0 { \" some\" } else { \" none\" }))) }\n" +
		"fn one(n) { if n < 2^30 { n + 1 } else { n } }\n"
	threads := "    case tlhelp32.CreateToolhelp32Snapshot(tlhelp32.TH32CS_SNAPTHREAD, 0) { 'none -> (); 'some(h) -> {\n" +
		"        told(tlhelp32.threads(h, 0, fn(n, e) { one(n) }))\n        told(tlhelp32.modules(h, 0, fn(n, e) { one(n) }))\n        ignore(handleapi.CloseHandle(h)) } }\n"
	never := "    told(tlhelp32.processes(processthreadsapi.GetCurrentProcess(), 0, fn(n, e) { one(n) }))\n" // a handle, and of no snapshot
	locales := "    told(winnls.locales(16384, 0, fn(n, s) { one(n) }))\n"                                   // a flag there is none of
	all := uses + "export fn main() {\n" + threads + never + locales +
		"    told(winnls.locales(0, 0, fn(n, s) { one(n) }))\n" +
		"    told(winnls.date_pictures(stringapiset.wide(\"no such one\"), 2, 0, fn(n, s, c) { one(n) }))\n" +
		"    told(libloaderapi.resource_names('none, stringapiset.wide(\"NOSUCH\"), 0, fn(n, s) { one(n) }))\n" +
		"    told(wincrypt.stores(6488064, 0, fn(n, s) { one(n) }))\n" + // CERT_SYSTEM_STORE of a place there is none of
		"    told(imagehlp.modules(processthreadsapi.GetCurrentProcess(), 0, fn(n, s, at, b) { one(n) }))\n" +
		"    case setupapi.SetupDiGetClassDevsA_null('none, 'none, 6) { 'none -> (); 'some(s) -> { told(setupapi.devices(s, 0, fn(n, d) { one(n) })); ignore(setupapi.SetupDiDestroyDeviceInfoList(s)) } }\n}\n"
	want := "0 some 0 none 6 none 1004 none 0 some 87 none 0 none 2 none 0 some 0 some"
	at := filepath.Join("..", "..", "targets")
	if got := ranWith(t, at, all); got != want {
		t.Errorf("got %q, and not %q", got, want)
	}
	if !planted.Due(t) {
		return
	}
	// PLANTED, the bug that shipped, in two families: a failure told as the end
	for _, c := range []struct{ header, from, to, asked, want string }{
		{"tlhelp32", "errhandlingapi.ended(18)", "0", never, "6 none"},
		{"winnls", "errhandlingapi.why(ok)", "0", locales, "1004 none"},
	} {
		src := uses + "export fn main() {\n" + c.asked + "}\n"
		if got := ranWith(t, at, src); got != c.want {
			t.Errorf("%s: got %q, and not %q", c.header, got, c.want)
		}
		if got := ranWith(t, changedTargets(t, c.header, c.from, c.to), src); got != "0 none" {
			t.Errorf("planted in %s, and it says %q: the test sees nothing", c.header, got)
		}
	}
}

// TestAFileThatIsNotThereIsNone holds eleven functions to what they answer where they fail, INVALID_HANDLE_VALUE: declared `niche NULL` until 2026-12-26, so that -1 was a file, and every one after it a wrong answer.
func TestAFileThatIsNotThereIsNone(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	const src = "use win/print\nuse windows/fileapi\nuse windows/handleapi\nuse windows/namedpipeapi\nuse windows/stringapiset\nexport fn main() {\n    p = stringapiset.wide(\"C:\\\\no\\\\such\\\\place.txt\")\n" +
		"    case fileapi.CreateFile2(p, 2147483648, 1, 3, 'none) { 'none -> ignore(print.print_str(\"none\")); 'some(h) -> { ignore(print.print_str(\"a file\")); ignore(handleapi.CloseHandle(h)) } }\n" +
		"    case namedpipeapi.CreateNamedPipeW(p, 3, 0, 1, 0, 0, 0, 'none) { 'none -> ignore(print.print_str(\"none\")); 'some(h) -> { ignore(print.print_str(\"a pipe\")); ignore(handleapi.CloseHandle(h)) } }\n}\n"
	if got := ranWith(t, filepath.Join("..", "..", "targets"), src); got != "none none" {
		t.Errorf("a file that is not there, and a pipe of no such name: %q", got)
	}
	if got := ranWith(t, changedTargets(t, "fileapi", "host expr call CreateFile2 stdcall lib \"kernel32\" niche -1", "host expr call CreateFile2 stdcall lib \"kernel32\" niche NULL"), src); got != "a file none" {
		t.Errorf("planted, and it says %q", got)
	}
}

// TestALineIsWhatWasGiven gives a program that reads its standard input a line by a pipe and by a file: letters of one to four bytes, a line that ends in a return, and one with no end. What it reads of a console by ReadConsoleW is
// not asked here (wineight §2 has it asked once, of keys written to a console no one sees).
func TestALineIsWhatWasGiven(t *testing.T) {
	b := forBoth(t, "typed")
	for _, c := range []struct{ in, want string }{
		{"Ωμέγα κι é 😀\r\nmore\n", "Ωμέγα κι é 😀: 12 characters\n"},
		{"sans fin é", "sans fin é: 10 characters\n"},
		{"", ": 0 characters\n"},
	} {
		file := filepath.Join(t.TempDir(), "in.txt")
		if err := os.WriteFile(file, []byte(c.in), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, target := range bothWindows {
			f, err := os.Open(file)
			if err != nil {
				t.Fatal(err)
			}
			byFile, byPipe := exec.Command(b[target]), exec.Command(b[target])
			byFile.Stdin, byPipe.Stdin = f, strings.NewReader(c.in)
			for _, p := range []*exec.Cmd{byFile, byPipe} {
				if out, err := p.CombinedOutput(); err != nil || string(out) != c.want {
					t.Errorf("%s: of %q it says %q, %v; want %q", target, c.in, out, err, c.want)
				}
			}
			f.Close()
		}
	}
}

// TestAConsolesEventsAreTheirBytes holds wincontypes' readers of an INPUT_RECORD to the bytes of the header's own structs, as Go lays them: a key, a mouse left of the buffer, a buffer's new size, and an event of the focus.
func TestAConsolesEventsAreTheirBytes(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	type key struct {
		Kind, _                 uint16
		Down                    int32
		Count, Code, Scan, Unit uint16
		Control                 uint32
	}
	type mouse struct {
		Kind, _                uint16
		X, Y                   int16
		Button, Control, Flags uint32
	}
	var b []byte
	var err error
	for _, r := range []any{key{Kind: 1, Down: 1, Count: 2, Code: 0x45, Scan: 18, Unit: 0xe9, Control: 0x100}, mouse{Kind: 2, X: -3, Y: 300, Button: 4278190081, Control: 16, Flags: 4}, mouse{Kind: 4, X: 120, Y: 9001}, key{Kind: 16, Down: 1}} {
		if b, err = binary.Append(b, binary.LittleEndian, r); err != nil {
			t.Fatal(err)
		}
	}
	src := "use win/print\nuse windows/wincontypes\nfn told(a, b, c, d) { ignore(print.print_str(decimal(a) ++ \" \" ++ decimal(b) ++ \" \" ++ decimal(c) ++ \" \" ++ decimal(d))) }\n" +
		"export fn main() {\n    b = array { " + strings.Trim(strings.ReplaceAll(fmt.Sprint(b), " ", ", "), "[]") + " }\n    loop i = 0 { i >= 4 -> (); else -> {\n        kind = wincontypes.event_kind(b, i)\n        case {\n" +
		"            kind == 1 -> { k = wincontypes.key_at(b, i); told(if k.bKeyDown { k.wRepeatCount } else { 0 }, k.wVirtualKeyCode + k.wVirtualScanCode, k.uChar, k.dwControlKeyState) }\n" +
		"            kind == 2 -> { m = wincontypes.mouse_at(b, i); told(m.X, m.Y, m.dwButtonState, 100 * m.dwControlKeyState + m.dwEventFlags) }\n" +
		"            kind == 4 -> { s = wincontypes.size_at(b, i); told(4, s.X, s.Y, 0) }\n            else -> ignore(print.print_str(\"other\"))\n        }\n        again(i + 1) } }\n}\n"
	if got, want := ranWith(t, filepath.Join("..", "..", "targets"), src), "2 87 233 256 -3 300 4278190081 1604 4 120 9001 0 other"; got != want {
		t.Errorf("got %q, and not %q", got, want)
	}
}
