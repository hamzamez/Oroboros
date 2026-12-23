package build

import (
	"github.com/hamzamez/oroboros/planted"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/ir/golang"
)

// A FUNCTION GO KEEPS (kept-research §3, ADR 0193's theorem 1 on Go): flag.Func's is called at each of its flags by Parse, after the call that gave it. Its place is main's and static, what it captures besides is the value at the call, and a read of the place after Parse finds what it wrote.
// Planted: golang.PlantKeptCapturesVariable.
func TestAFunctionGoKeeps(t *testing.T) {
	planted.Beside(t)
	const head = `use go
use go/flag
use go/flag/FlagSet
use go/fmt
fn more(n ∈ 0..1000 inout, by ∈ 0..9) (Option(error)) { x = n; if x < 900 { n := x + by; 'none } else { 'none } }
fn last(w ∈ go.bytestring inout, s ∈ go.bytestring) (Option(error)) { w := s; 'none }
fn parse(f, a) { ignore(FlagSet.Parse(f, a)) }
`
	const state = head + `export fn main() {
    var n := 0
    var w := "none"
    f = flag.NewFlagSet("p", 0)
    FlagSet.Func(f, "a", "", fn(s) { more(n, 3) })
    FlagSet.Func(f, "b", "", fn(s) { ignore(more(n, 1)); last(w, s) })
    fmt.Println(n, w)
    parse(f, array { "-a", "x", "-b", "y", "-a", "z", "-b=q" })
    fmt.Println(n, w)
    n := 5
    parse(f, array { "-a", "x" })
    fmt.Println(n)
}
`
	const captured = head + `export fn main() {
    var n := 0
    f = flag.NewFlagSet("p", 0)
    loop i = 1 {
        i < 4 -> { FlagSet.Func(f, if i == 1 { "a" } else if i == 2 { "b" } else { "c" }, "", fn(s) { more(n, i) }); again(i + 1) }
        else -> ()
    }
    parse(f, array { "-b", "x", "-b", "x", "-a", "x" })
    fmt.Println(n)
}
`
	for _, c := range []struct{ name, src, want string }{{"state", state, "0 none 8 q 8"}, {"captured", captured, "5"}} {
		if out, err := runWith(t, "", c.src); err != nil || out != c.want {
			t.Errorf("%s: %s, %v; want %s", c.name, out, err, c.want)
		}
	}
	compile := func(src string) error {
		p := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return run("../../targets", p, "go", filepath.Join(filepath.Dir(p), "p.exe"), "../../lib", false, false, "")
	}
	const looped = head + `export fn main() {
    f = flag.NewFlagSet("p", 0)
    loop i = 1 {
        i < 3 -> { var n := 0; FlagSet.Func(f, if i == 1 { "a" } else { "b" }, "", fn(s) { more(n, 1) }); again(i + 1) }
        else -> ()
    }
}
`
	if err := compile(looped); err == nil || !strings.Contains(err.Error(), "of a scope that runs more than once") {
		t.Errorf("a loop's place: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	golang.PlantKeptCapturesVariable = true
	if out, err := runWith(t, "", captured); err == nil && out == "5" {
		t.Errorf("PlantKeptCapturesVariable: %s, so this test cannot fail", out)
	}
	golang.PlantKeptCapturesVariable = false
}

// examples/os/older.oro PRINTS WHAT HAS NOT CHANGED FOR A SPAN: a folder of files whose times are set, each span a sum of its units, and a wrong one refused in the flag package's words.
func TestOlderReadsASpan(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "older.exe")
	if err := run("../../targets", "../../examples/os/older.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	now := time.Now()
	for name, age := range map[string]time.Duration{"new": 0, "hours": 13 * time.Hour, "days": 50 * time.Hour, "weeks": 17 * 24 * time.Hour} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, now, now.Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ args, want string }{
		{"", "days weeks"}, {"-than 12h30m", "days hours weeks"}, {"-than 1d26h", "days weeks"}, {"-than 1d26h1m", "weeks"}, {"-than 2w3d", "weeks"}, {"-than 2w3d1h", ""},
		{"-than 0m", "days hours new weeks"}, {"-than 0m -dirs", "days hours new sub weeks"}, {"-than 9w -than 2w", "weeks"},
	} {
		out, err := exec.Command(exe, append(strings.Fields(c.args), dir)...).Output()
		if got := strings.Join(strings.Fields(string(out)), " "); err != nil || got != c.want {
			t.Errorf("older %s: %s, %v; want %s", c.args, got, err, c.want)
		}
	}
	for _, bad := range []string{"", "3", "d", "3x", "3d4", "99999999999999999999d", "1099511627777m", "200000000w"} {
		out, err := exec.Command(exe, "-than", bad, dir).CombinedOutput()
		if want := `invalid value "` + bad + `" for flag -than: a span is like 2w3d or 12h30m`; err == nil || !strings.Contains(string(out), want) {
			t.Errorf("older -than %q: %s, %v; want %s", bad, out, err, want)
		}
	}
}
