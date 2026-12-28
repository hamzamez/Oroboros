//go:build windows

package build

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"github.com/hamzamez/oroboros/planted"
)

// THE SEVENTH STAGE'S PROGRAMS (winseven-2026-12-26): what a function answers in a block a named function gives back, `freed by G`, copied out by the declaration. Each is held to what Go reads of the same block by itself, or to
// what Windows keeps elsewhere.

var netapi = syscall.NewLazyDLL("netapi32.dll")

func utf16At(p *uint16) string {
	if p == nil {
		return ""
	}
	return syscall.UTF16ToString(unsafe.Slice(p, 1<<14)[:lenAt(p)])
}

func lenAt(p *uint16) (n int) {
	for *(*uint16)(unsafe.Add(unsafe.Pointer(p), 2*n)) != 0 {
		n++
	}
	return n
}

// rowsOf is a list of netapi32's, of rows of T, each said by say.
func rowsOf[T any](t *testing.T, fn string, say func(T) string, before []uintptr, after ...uintptr) (out string, n int) {
	t.Helper()
	var p *T
	var read, all uint32
	args := append(append(append([]uintptr{}, before...), uintptr(unsafe.Pointer(&p)), 1<<32-1, uintptr(unsafe.Pointer(&read)), uintptr(unsafe.Pointer(&all))), after...)
	if r, _, _ := netapi.NewProc(fn).Call(args...); r != 0 {
		t.Fatalf("%s: %d", fn, r)
	}
	defer netapi.NewProc("NetApiBufferFree").Call(uintptr(unsafe.Pointer(p)))
	if read > 0 {
		for _, r := range unsafe.Slice(p, read) {
			out += say(r)
		}
	}
	return out, int(read)
}

func TestTheAccountsAreThisMachines(t *testing.T) {
	type info struct { // USER_INFO_1
		name, password *uint16
		age, priv      uint32
		home, comment  *uint16
		flags          uint32
		script         *uint16
	}
	want, n := rowsOf(t, "NetUserEnum", func(u info) string {
		s := utf16At(u.name)
		if u.flags&2 != 0 {
			s += ", closed"
		}
		groups, _ := rowsOf(t, "NetUserGetLocalGroups", func(g *uint16) string { return " [" + utf16At(g) + "]" }, []uintptr{0, uintptr(unsafe.Pointer(u.name)), 0, 0})
		return s + ":" + groups + "\n"
	}, []uintptr{0, 1, 2}, 0)
	forBoth(t, "accounts").says(t, want+fmt.Sprintf("%d of %d\n", n, n))
}

func TestWhatIsSharedIsWhatWindowsSays(t *testing.T) {
	type info struct { // SHARE_INFO_1
		name   *uint16
		kind   uint32
		remark *uint16
	}
	list, n := rowsOf(t, "NetShareEnum", func(s info) string {
		return fmt.Sprintf("%s, kind %d, %s\n", utf16At(s.name), s.kind%256, utf16At(s.remark))
	}, []uintptr{0, 1}, 0)
	name, err := syscall.ComputerName()
	if err != nil {
		t.Fatal(err)
	}
	program := forBoth(t, "shares")
	for _, target := range bothWindows {
		got := program.run(t, target)
		first, rest, _ := strings.Cut(got, "\n")
		join, shares, _ := strings.Cut(rest, "\n")
		if !strings.HasPrefix(first, name+", Windows ") || !strings.HasPrefix(join, "in ") || shares != list+fmt.Sprintf("%d shared\n", n) {
			t.Errorf("%s: %s it says\n%s\nand not\n%s", target, name, got, list)
		}
	}
}

// The list Windows keeps is a value of its registry's, which reg.exe writes with \0 between one and the next.
func TestTheSuitesAreTheRegistrys(t *testing.T) {
	b, err := exec.Command("reg", "query", `HKLM\SYSTEM\CurrentControlSet\Control\Cryptography\Configuration\Local\SSL\00010002`, "/v", "Functions").CombinedOutput()
	_, list, ok := strings.Cut(string(b), "REG_MULTI_SZ")
	if err != nil || !ok {
		t.Fatalf("%v: %s", err, b)
	}
	all := strings.Split(strings.TrimSpace(list), `\0`)
	forBoth(t, "suites").says(t, strings.Join(all, "\n")+fmt.Sprintf("\n%d suites\n", len(all)))
}

func TestALogonIsThisPersons(t *testing.T) {
	me, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	program := forBoth(t, "logons")
	for _, target := range bothWindows {
		var n uint32
		var p unsafe.Pointer
		secur := syscall.NewLazyDLL("secur32.dll")
		if r, _, _ := secur.NewProc("LsaEnumerateLogonSessions").Call(uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&p))); r != 0 {
			t.Fatal(r)
		}
		secur.NewProc("LsaFreeReturnBuffer").Call(uintptr(p))
		got := program.run(t, target)
		if !strings.Contains(strings.ToLower(got), strings.ToLower("\n"+me.Username+", kind ")) && !strings.HasPrefix(strings.ToLower(got), strings.ToLower(me.Username+", kind ")) {
			t.Errorf("%s: %s is not told of:\n%s", target, me.Username, got)
		}
		if !strings.HasSuffix(got, fmt.Sprintf(" told of %d\n", n)) {
			t.Errorf("%s: %d logons, and it says\n%s", target, n, got)
		}
	}
}

// again asks for a block as often as it is told, and says how much memory the process had to itself before and after, in KiB.
const again = `
use os
use win/print
use windows/processthreadsapi
use windows/psapi
use windows/rpcdce
use windows/shlwapi

fn has() { (c, ok) = psapi.K32GetProcessMemoryInfo_ex(processthreadsapi.GetCurrentProcess()); if ok != 0 { c.PrivateUsage / 1024 } else { 0 } }
fn more(k, t ∈ Option(String)) { case t { 'some(s) -> if k < 2^31 - 1 && s == "a text of some length, which is copied, read and given back" { k + 1 } else { k }; 'none -> k } }

fn many(times ∈ 0..1000000) {
    loop i = 0, k = 0 { i >= times -> k; else -> again(i + 1, more(k, shlwapi.StrDupA("a text of some length, which is copied, read and given back"))) }
}
fn lists(times ∈ 0..1000000) {
    loop i = 0, k = 0 {
        i >= times -> k
        else -> {
            (_, p, _, e, _, r) = rpcdce.RpcStringBindingParseA("ncacn_ip_tcp:127.0.0.1[135]")
            again(i + 1, case p { 'some(s) -> if r == 0 && s == "ncacn_ip_tcp" && k < 2^31 - 1 { k + 1 } else { k }; 'none -> k })
        }
    }
}

export fn main() {
    a = os.Args()
    ignore(many(1000) + lists(1000))
    before = has()
    k = many(if len(a) > 1 { 3 } else { 1000000 })
    n = lists(if len(a) > 1 { 3 } else { 100000 })
    ignore(print.print_str(decimal(k) ++ " " ++ decimal(n) ++ " " ++ decimal(before) ++ " " ++ decimal(has())))
}
`

// ran builds a program against a target of these files, one text of held.oro changed for another, and says what it wrote and how it ended.
func ran(t *testing.T, target, src, from, to string, args ...string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	targets := filepath.Join("..", "..", "targets")
	if from != "" {
		if err := os.CopyFS(filepath.Join(dir, "targets"), os.DirFS(targets)); err != nil {
			t.Fatal(err)
		}
		targets = filepath.Join(dir, "targets")
		held := filepath.Join(targets, "win32", "held.oro")
		b, err := os.ReadFile(held)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(string(b), from) != 1 {
			t.Fatalf("%q is in held.oro %d times", from, strings.Count(string(b), from))
		}
		if err := os.WriteFile(held, []byte(strings.Replace(string(b), from, to, 1)), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	p, exe := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.exe")
	if err := os.WriteFile(p, []byte(src), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := Run(Options{Targets: targets, Path: filepath.Join("..", "..", "lib"), Src: p, Target: target, Out: exe, Notes: io.Discard}); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(exe, args...)
	c.Dir = dir
	out, err := c.CombinedOutput()
	return string(out), err
}

// THE THREE WAYS A BLOCK IS GIVEN BACK WRONGLY, each planted in held.oro: not at all, which a million calls show in what the process holds; twice, for which Windows ends the process; and a count read wrongly, which another's
// answer shows.
func TestABlockIsGivenBackOnce(t *testing.T) {
	if testing.Short() {
		t.Skip("programs are built and run")
	}
	grew := func(out string) (k, n, kib int) {
		var before, after int
		if _, err := fmt.Sscan(out, &k, &n, &before, &after); err != nil {
			t.Fatalf("%v: %q", err, out)
		}
		return k, n, after - before
	}
	const once = "            free(llvm.pointer_of(at))\n            v\n"
	for _, target := range bothWindows {
		out, err := ran(t, target, again, "", "")
		if err != nil {
			t.Fatalf("%s: %v: %s", target, err, out)
		}
		k, n, kib := grew(out)
		if k != 1000000 || n != 100000 || kib > 4096 {
			t.Errorf("%s: a million texts and a hundred thousand bindings, of which %d and %d are right, and the process holds %d KiB more", target, k, n, kib)
		}
		t.Logf("%s: %d KiB more", target, kib)
	}
	src, err := os.ReadFile(filepath.Join("..", "..", "examples", "win", "suites.oro"))
	if err != nil {
		t.Fatal(err)
	}
	well, err := ran(t, "windows", string(src), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if !planted.Due(t) {
		return
	}
	out, err := ran(t, "windows", again, once, "            v\n")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, kib := grew(out); kib < 40000 {
		t.Errorf("planted, not given back: the process holds %d KiB more", kib)
	} else {
		t.Logf("planted, not given back: %d KiB more", kib)
	}
	if out, err := ran(t, "windows", again, once, "            free(llvm.pointer_of(at))\n"+once, "few"); err == nil {
		t.Errorf("planted, given back twice, and it ended well: %s", out)
	} else {
		t.Logf("planted, given back twice: %v", err)
	}
	if bad, err := ran(t, "windows", string(src), "walk(llvm.pointer_of(a), many(p), wide", "walk(llvm.pointer_of(a), many(p) / 2, wide"); err == nil && bad == well {
		t.Error("planted, a count read by half, and the list is the same")
	}
}

// THE UTF-16 FORMS that say more than the A form declared beside them (`apart`): of a language's names, asked by Go of the same tables by the language's name and not its number; and of a console's cells, counted by hand.
func TestTheDaysAreTheLanguages(t *testing.T) {
	ask := syscall.NewLazyDLL("kernel32.dll").NewProc("GetLocaleInfoEx")
	program := forBoth(t, "tongues")
	for lcid, name := range map[string]string{"1025": "ar-SA", "1036": "fr-FR", "1041": "ja-JP"} {
		of, _ := syscall.UTF16PtrFromString(name)
		want := ""
		for d := uintptr(42); d <= 48; d++ {
			var b [80]uint16
			if n, _, err := ask.Call(uintptr(unsafe.Pointer(of)), d, uintptr(unsafe.Pointer(&b[0])), 80); n == 0 {
				t.Fatal(name, err)
			}
			want += syscall.UTF16ToString(b[:]) + "\n"
		}
		program.says(t, want, lcid)
	}
}

func TestATextsCellsAreCounted(t *testing.T) {
	program := forBoth(t, "cells")
	const want = "abc: 3\na漢é: 4\nabc漢漢d: 8\n"
	for _, target := range bothWindows {
		c := exec.Command(program[target], "abc", "a漢é", "abc漢漢d")
		c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000} // CREATE_NO_WINDOW: a console of its own, which nobody sees
		if out, err := c.CombinedOutput(); err != nil || string(out) != want {
			t.Errorf("%s: %v\n%s\nand not\n%s", target, err, out, want)
		}
	}
}
