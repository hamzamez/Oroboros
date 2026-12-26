package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

const packedKeys = `use io
use os
export fn main() {
    k = len(os.Args()) % 2
    var m := map(60000)
    loop i = 0 { i >= 60000 || len(m) >= 60000 -> (); else -> { m[KEY] := i; again(i + 1) } }
    s = loop i = 0, s = 0 { i >= 60000 -> s; else -> again(i + 1, case m[KEY] { 'some(v) -> if v == i && s < 2^40 { s + 1 } else { s }; 'none -> s }) }
    ignore(io.print_int(s))
}
`

// KEYS ALIKE IN THEIR LAST DIGITS ARE FOUND AS FAST AS ANY. A pair is packed in a number as a * 2^n + b, and Windows' map took a key's last bits for the place its search begins: 60,000 keys that differ above
// them alone began at one place, and the search read them one after another, 1,800 million times. The place is of the key's every digit now (targets/llvm/lang.oro, map_home). The fault is the key its own place.
func TestKeysAlikeInTheirLastDigitsAreFound(t *testing.T) {
	const packed = "(i + k) * 2^30"
	time1 := func(targets, key string) time.Duration {
		t.Helper()
		dir := t.TempDir()
		src, exe := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.exe")
		if err := os.WriteFile(src, []byte(strings.ReplaceAll(packedKeys, "KEY", key)), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run(targets, src, "windows", exe, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		least := time.Hour
		for range 3 { // the least of three: the machine is others' too
			at := time.Now()
			out, err := program(exe).Output()
			if took := time.Since(at); took < least {
				least = took
			}
			if got := strings.TrimSpace(string(out)); err != nil || got != "60000" {
				t.Fatalf("%s: %q, %v", key, got, err)
			}
		}
		return least
	}
	dense, apart := time1("../../targets", "i + k"), time1("../../targets", packed)
	t.Logf("keys in a row %v, keys 2^30 apart %v", dense, apart)
	if apart > 10*dense+200*time.Millisecond {
		t.Errorf("keys 2^30 apart take %v, and keys in a row %v", apart, dense)
	}
	if !planted.Due(t) {
		return
	}
	targets := t.TempDir()
	if err := os.CopyFS(targets, os.DirFS("../../targets")); err != nil {
		t.Fatal(err)
	}
	lang := filepath.Join(targets, "llvm", "lang.oro")
	b, err := os.ReadFile(lang)
	if err != nil {
		t.Fatal(err)
	}
	const home = "pub fn map_home(k ∈ Int) (Int) { "
	at := strings.Index(string(b), home)
	if at < 0 {
		t.Fatal("map_home is not where it was")
	}
	end := at + strings.Index(string(b)[at:], "\n")
	if err := os.WriteFile(lang, []byte(string(b)[:at]+home+"k }"+string(b)[end:]), 0o644); err != nil {
		t.Fatal(err)
	}
	if took := time1(targets, packed); took <= 10*dense+200*time.Millisecond {
		t.Errorf("a key its own place takes %v, and the test would pass", took)
	} else {
		t.Logf("a key its own place: %v", took)
	}
}
