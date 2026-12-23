package build

import (
	"bytes"
	"debug/buildinfo"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// examples/runtime/version.oro SAYS WHAT IT WAS BUILT FROM (targets/go/runtime/debug.oro; golib-net-2026-12-22): against Go's own reading of the
// built file from outside.
func TestVersionIsWhatTheLinkerWrote(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "version.exe")
	if err := run("../../targets", "../../examples/runtime/version.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	b, err := buildinfo.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintln(b.Path, b.GoVersion) + "  " + fmt.Sprintln(b.Main.Path, b.Main.Version)
	if len(b.Deps) != 0 || b.Main.Replace != nil {
		t.Fatalf("the program has modules of its own: %+v", b)
	}
	if got := output(t, exe, ""); got != want {
		t.Errorf("printed %q, want %q", got, want)
	}
	if got, want := output(t, exe, "", "GOOS", "GOARCH"), runtime.GOOS+"\n"+runtime.GOARCH+"\n"; got != want {
		t.Errorf("printed %q, want %q", got, want)
	}
	var out, errs bytes.Buffer
	cmd := program(exe, "nobody", "GOOS")
	cmd.Stdout, cmd.Stderr = &out, &errs
	if ee, ok := cmd.Run().(*exec.ExitError); !ok || ee.ExitCode() != 1 || out.String() != runtime.GOOS+"\n" || errs.String() != "version: the build does not say nobody\n" {
		t.Errorf("a setting that is none: %q and %q", out.String(), errs.String())
	}
}
