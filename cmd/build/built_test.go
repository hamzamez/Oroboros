package build

import (
	"debug/buildinfo"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// examples/os/built.oro SAYS HOW A PROGRAM WAS BUILT (targets/go/debug/buildinfo.oro, golib-files-2026-12-22), asked of itself, of a program this test
// builds in a module of its own with a module in the place of another, and of a file that is no program: what Go's own debug/buildinfo reads.
func TestBuiltSaysHowAProgramWasBuilt(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	dir := t.TempDir()
	exe, tool, text := filepath.Join(dir, "built.exe"), filepath.Join(dir, "tool.exe"), filepath.Join(dir, "text")
	for name, body := range map[string]string{
		"text":         "no program",
		"m/go.mod":     "module example.com/tool\n\ngo 1.27\n\nrequire example.com/dep v1.2.3\n\nreplace example.com/dep v1.2.3 => ./dep\n",
		"m/main.go":    "package main\n\nimport \"example.com/dep\"\n\nfunc main() { dep.Say() }\n",
		"m/dep/go.mod": "module example.com/dep\n\ngo 1.27\n",
		"m/dep/dep.go": "package dep\n\nfunc Say() { println(1) }\n",
	} {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("go", "build", "-o", tool, ".")
	cmd.Dir = filepath.Join(dir, "m")
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the program: %v\n%s", err, out)
	}
	if err := run("../../targets", "../../examples/os/built.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	var want strings.Builder
	replaced := 0
	for _, f := range []string{tool, exe} {
		b, err := buildinfo.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&want, "%s %s\n  path %s\n", f, b.GoVersion, b.Path)
		fmt.Fprintln(&want, "  mod", b.Main.Path, b.Main.Version, b.Main.Sum)
		for _, d := range b.Deps {
			fmt.Fprintln(&want, "  dep", d.Path, d.Version, d.Sum)
			if d.Replace != nil {
				replaced++
				fmt.Fprintln(&want, "    =>", d.Replace.Path, d.Replace.Version)
			}
		}
		for _, s := range b.Settings {
			fmt.Fprintln(&want, "  build", s.Key, s.Value)
		}
	}
	if replaced != 1 {
		t.Fatalf("%d modules replaced, and the case is one", replaced)
	}
	out, err := program(exe, tool, text, exe).Output()
	if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 {
		t.Errorf("a file that is no program: %v, not status 1", err)
	}
	if string(out) != want.String() {
		t.Errorf("it said\n%s\nwant\n%s", out, want.String())
	}
	if out, err := program(exe, tool).Output(); err != nil || !strings.HasPrefix(want.String(), string(out)) {
		t.Errorf("one program: %v\n%s", err, out)
	}
}
