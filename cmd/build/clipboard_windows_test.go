package build

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A BLOCK LENT FROM ITS LOCK TO ITS UNLOCK (ADR 0261 item 6): examples/clip/paste.oro reads the clipboard's text. The clipboard is a state of the person's session: a test neither reads nor writes it,
// and a window station of the test's own, its first form, was refused its clipboard by Windows in two checks, `Access is denied` (2026-12-22; the screen was locked when it was looked into, the likely cause, not shown). So the program is built
// as it is, and the name of one DLL it imports is changed in the file, user32.dll to one of the test's, which answers for the three functions of the clipboard. The block and its lock are Windows' own.
//
// The DLL SEES THE UNLOCK, as the station's clipboard did not: CloseClipboard ends the process with 77 if the block is locked still, and GetClipboardData with 78 if the clipboard is not open.
// The harness is shown to see it: with the DLL's own lock never given up (ORO_CLIP_HELD), the same program ends with 77.
const clipboardC = `
typedef unsigned long long size; typedef void *handle;
__declspec(dllimport) handle GlobalAlloc(unsigned, size); __declspec(dllimport) void *GlobalLock(handle); __declspec(dllimport) int GlobalUnlock(handle);
__declspec(dllimport) unsigned GlobalFlags(handle); __declspec(dllimport) void ExitProcess(unsigned);
__declspec(dllimport) unsigned GetEnvironmentVariableA(const char *, char *, unsigned);
static int open; static handle block;
__declspec(dllexport) int OpenClipboard(handle w) { open = 1; return 1; }
__declspec(dllexport) handle GetClipboardData(unsigned format) {
	char held[4];
	if (!open || format != 1) ExitProcess(78);
	unsigned n = GetEnvironmentVariableA("ORO_CLIP_TEXT", 0, 0);
	if (n == 0) return 0;
	block = GlobalAlloc(2, n);                       /* GMEM_MOVEABLE, as CF_TEXT's */
	GetEnvironmentVariableA("ORO_CLIP_TEXT", GlobalLock(block), n);
	if (GetEnvironmentVariableA("ORO_CLIP_HELD", held, 4) == 0) GlobalUnlock(block);
	return block;
}
__declspec(dllexport) int CloseClipboard(void) {
	if (!open || (block && (GlobalFlags(block) & 0xFF) != 0)) ExitProcess(77);   /* GMEM_LOCKCOUNT */
	open = 0; return 1;
}
`

func TestTheClipboardIsReadBetweenItsLockAndUnlock(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "paste.exe")
	if err := run("../../targets", "../../examples/clip/paste.oro", "windows", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if n := bytes.Count(b, []byte("user32.dll\x00")); n != 1 {
		t.Fatalf("the program names user32.dll %d times, want its one import", n)
	}
	if err := os.WriteFile(exe, bytes.Replace(b, []byte("user32.dll\x00"), []byte("oclip0.dll\x00"), 1), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"clip.c": clipboardC,
		"k.def": "LIBRARY kernel32.dll\nEXPORTS\nGlobalAlloc\nGlobalLock\nGlobalUnlock\nGlobalFlags\nExitProcess\nGetEnvironmentVariableA\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tool := func(name string, args ...string) {
		t.Helper()
		at := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "LLVM", "bin", name+".exe")
		if _, err := os.Stat(at); err != nil {
			at = name
		}
		c := program(at, args...)
		c.Dir = dir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", name, err, out)
		}
	}
	tool("llvm-dlltool", "-m", "i386:x86-64", "-d", "k.def", "-l", "k.lib")
	tool("clang", "--target=x86_64-pc-windows-msvc", "-O2", "-ffreestanding", "-c", "clip.c", "-o", "clip.obj")
	tool("lld-link", "/dll", "/noentry", "/nodefaultlib", "/out:oclip0.dll", "clip.obj", "k.lib")

	paste := func(env ...string) (string, int) {
		t.Helper()
		c := program(exe)
		c.Env = append(os.Environ(), env...)
		out, err := c.Output()
		var ended *exec.ExitError
		if err != nil && !errors.As(err, &ended) {
			t.Fatal(err)
		}
		return string(out), c.ProcessState.ExitCode()
	}
	for _, text := range []string{"what was copied\r\nand its second line", strings.Repeat("0123456789", 3000)} {
		if got, code := paste("ORO_CLIP_TEXT=" + text); got != text || code != 0 {
			t.Errorf("%d bytes and code %d, want the %d bytes copied and code 0", len(got), code, len(text))
		}
	}
	if got, code := paste(); got != "" || code != 1 {
		t.Errorf("no text there: %d bytes and code %d, want none and code 1", len(got), code)
	}
	if _, code := paste("ORO_CLIP_TEXT=x", "ORO_CLIP_HELD=1"); code != 77 {
		t.Errorf("a block locked still at CloseClipboard: code %d, want 77, so the test sees the unlock", code)
	}
}
