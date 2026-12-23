package main

import (
	"errors"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// FLAGS STAND ANYWHERE, AND WHAT FOLLOWS `--` IS NO FLAG.
func TestFlagsStandAnywhere(t *testing.T) {
	for _, c := range []struct {
		args, words, target string
		refused             bool
	}{
		{"-target=java a.oro", "a.oro", "java", false},
		{"a.oro -target=java", "a.oro", "java", false},
		{"a.oro -target java b", "a.oro b", "java", false},
		{"a.oro x -- -target=java -v", "a.oro x -target=java -v", "go", false},
		{"-- a.oro", "a.oro", "go", false},
		{"a.oro -nosuch", "", "", true},
		{"a.oro -target", "", "", true},
		{"", "", "go", false},
	} {
		f := newFlags("run")
		words, err := f.parse(strings.Fields(c.args))
		var asked *usageError
		if c.refused {
			if !errors.As(err, &asked) {
				t.Errorf("%q: want it refused as a command line, got %v %v", c.args, words, err)
			}
			continue
		}
		if err != nil || strings.Join(words, " ") != c.words || f.target != c.target {
			t.Errorf("%q: %v for %s, %v; want %s for %s", c.args, words, f.target, err, c.words, c.target)
		}
	}
}

// EVERY COMMAND'S FLAGS MEAN ONE THING: a flag two commands have is said in the same words, but `check`'s target, which may be several.
func TestAFlagHasOneMeaning(t *testing.T) {
	said := map[string]string{}
	for _, c := range commands {
		newFlags(c.name).set.VisitAll(func(x *flag.Flag) {
			if x.Name == "target" && c.name == "check" || x.Name == "v" {
				return
			}
			if was, ok := said[x.Name]; ok && was != x.Usage {
				t.Errorf("-%s is %q of one command and %q of %s", x.Name, was, x.Usage, c.name)
			}
			said[x.Name] = x.Usage
		})
	}
	if len(said) < 10 {
		t.Errorf("%d flags read", len(said))
	}
}

// THE COMMAND IS THE SAME IN EVERY FOLDER (ADR 0259): built as it is installed, its library in it, and used from a folder with a space in its name that holds a `lib` and a `targets` of its own. Told to read those, it fails, so the folders
// would be seen if they were read.
func TestTheCommandIsTheSameInEveryFolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my project")
	exe := filepath.Join(t.TempDir(), "oro.exe")
	if b, err := exec.Command("go", "build", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	cache, err := exec.Command("go", "env", "GOCACHE").Output()
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"hello.oro":          "use io\nuse tools\n\nexport fn main() { io.print_line(tools.name()) }\n",
		"tools.oro":          "pub fn name() (String) { \"beside\" }\n",
		"shared/more.oro":    "pub fn two() (Int) { 2 }\n",
		"shared.oro":         "use io\nuse more\n\nexport fn main() { io.print_int(more.two()) }\n",
		"words.oro":          "use io\nuse os\n\nexport fn main() { av = os.Args(); loop i = 1 { i >= len(av) -> (); else -> { io.print_line(av[i]); again(i + 1) } } }\n",
		"area.oro":           "side = 3 * 4\n\nexport fn area(h ∈ 0..100) (Int) { side * h + 2 * 5 }\n",
		"past.oro":           "export fn f(a ∈ Int) (Int) { a * a * a }\n\nexport fn g(a ∈ 0..2^40) (0..2^62) { a * a }\n",
		"lib/io.oro":         "pub fn print_line(s ∈ String) (Int) { 0 }\n",
		"targets/README.txt": "nothing",
	} {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	home := t.TempDir()
	oro := func(args ...string) (stdout, stderr string, code int) {
		c := exec.Command(exe, args...)
		c.Dir = dir
		c.Env = append(os.Environ(), "LOCALAPPDATA="+home, "XDG_CACHE_HOME="+home, "HOME="+home, "GOCACHE="+strings.TrimSpace(string(cache)))
		var o, e strings.Builder
		c.Stdout, c.Stderr = &o, &e
		err := c.Run()
		var ended *exec.ExitError
		if err != nil && !errors.As(err, &ended) {
			t.Fatalf("%v: %v", args, err)
		}
		return strings.ReplaceAll(o.String(), "\r\n", "\n"), e.String(), c.ProcessState.ExitCode()
	}
	for _, c := range []struct {
		args         string
		out, refusal string // the whole of standard output, and a part of standard error
		code         int
	}{
		{"run hello.oro", "beside\n", "", 0},
		{"run shared.oro -lib=shared", "2\n", "", 0},
		{"run shared.oro", "", "more", 1},
		{"run words.oro one two -- -three", "one\ntwo\n-three\n", "", 0},
		{"stage area.oro", "area =\nfn(h) { 12 * h + 10 }\n", "", 0},
		{"check area.oro", "area.oro                   2/2   ops (100.0%)  loops 0/0 terminate\n", "", 0},
		{"check past.oro", "", "oro: g, line 3: the body does not establish", 1},
		{"check nosuch.oro", "", "nosuch.oro", 1},
		{"run hello.oro -root=.", "", "", 1}, // the folder's own lib and targets, read when they are asked for
		{"run", "", "no file is named", 2},
		{"gen area.oro tools.oro", "", "one file is asked of", 2},
		{"hello.oro", "", "oro run hello.oro", 2},
	} {
		out, errs, code := oro(strings.Fields(c.args)...)
		if out != c.out || code != c.code || !strings.Contains(errs, c.refusal) {
			t.Errorf("oro %s: %q, exit %d, %q; want %q, exit %d, %q", c.args, out, code, errs, c.out, c.code, c.refusal)
		}
	}
	// what is asked for is all that standard output holds
	out, _, code := oro("gen", "area.oro")
	if code != 0 || !strings.Contains(strings.SplitN(out, "\n", 2)[0], "Code generated by oroboros") || !strings.Contains(out, "package area\n") || !strings.Contains(out, "func AreaArea(v0 int) int {") || strings.Contains(out, "note:") {
		t.Errorf("gen: exit %d\n%s", code, out)
	}
	if out, _, code := oro("build", "hello.oro"); code != 0 || out != "" {
		t.Errorf("build: %q, exit %d", out, code)
	}
	if b, err := exec.Command(filepath.Join(dir, "hello"+extension("go"))).Output(); err != nil || strings.TrimSpace(string(b)) != "beside" {
		t.Errorf("what was built: %q, %v", b, err)
	}
	if out, _, code := oro("env"); code != 0 || !strings.Contains(out, "library "+home) || !strings.Contains(out, "go       ready") {
		t.Errorf("env: exit %d\n%s", code, out)
	}
	if ents, err := os.ReadDir(filepath.Join(home, "oroboros", "library")); err == nil && len(ents) != 1 {
		t.Errorf("%d libraries written, for one compiler", len(ents))
	}
}

// A PROGRAM'S END IS THE COMMAND'S: one that stops with a status gives it, its own words on standard error, and nothing more is said of it.
func TestRunEndsAsTheProgramEnds(t *testing.T) {
	src := filepath.Join(t.TempDir(), "stops.oro")
	if err := os.WriteFile(src, []byte("use os\nuse io\n\nexport fn main() { n = len(os.Args()); assert n > 5; ignore(io.print_int(n)) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := find("run")
	err := c.run(c, []string{"-root=../..", src})
	var ended *exitError
	if err == nil || errors.As(err, &ended) {
		t.Errorf("a claim that does not follow is to be refused, and the program not run: %v", err)
	}
	if err = c.run(c, []string{"-root=../..", "-checked", src}); !errors.As(err, &ended) || ended.code == 0 {
		t.Errorf("under -checked it is to stop with a status: %v", err)
	}
}

// A SOURCE'S NAME IS MADE THE HOST'S: a package Go takes whatever the file is called.
func TestAFilesNameIsAPackage(t *testing.T) {
	for src, want := range map[string]string{"area.oro": "area", "x/Two Words-3.oro": "twowords3", "goto.oro": "orogoto", "main.oro": "oromain", "42.oro": "oro", "é.oro": "oro"} {
		if got := packageOf(src); got != want {
			t.Errorf("%s: %s, want %s", src, got, want)
		}
	}
}
