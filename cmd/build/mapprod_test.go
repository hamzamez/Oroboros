package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// artifact is what a build of target writes in dir, and the program that runs it.
func artifact(dir, target string) (string, func() *exec.Cmd) {
	switch target {
	case "js", "node", "browser":
		art := filepath.Join(dir, "p.mjs")
		return art, func() *exec.Cmd { return program("node", art) }
	case "java":
		art := filepath.Join(dir, "classes")
		return art, func() *exec.Cmd { return program("java", "-cp", art, "Main") }
	}
	art := filepath.Join(dir, "p.exe")
	return art, func() *exec.Cmd { return program(art) }
}

// built is the command that runs what was built, made once the build is done: a program's limit is its run's, from when it
// starts, and a compile of 50 s under a loaded check (stein on windows) had spent the run's two minutes before it began.
// PlantLimitFromBuild makes the command before the build, as before (TestAProgramsLimitIsItsRun).
func built(mk func() *exec.Cmd, build func() error) (*exec.Cmd, error) {
	var early *exec.Cmd
	if PlantLimitFromBuild {
		early = mk()
	}
	if err := build(); err != nil {
		return nil, err
	}
	if early != nil {
		return early, nil
	}
	return mk(), nil
}

// PlantLimitFromBuild starts a program's limit before its build.
var PlantLimitFromBuild bool

// runOn builds src for target and runs it, answering what it printed, its
// lines joined by spaces, or the build's error.
func runOn(t *testing.T, src, target string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	art, mk := artifact(dir, target)
	cmd, err := built(mk, func() error { return run("../../targets", path, target, art, "../../lib", false, false, "") })
	if err != nil {
		return "", err
	}
	b, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s: running it: %v\n%s", target, err, b)
	}
	return strings.Join(strings.Fields(string(b)), " "), nil
}

// A PRODUCT AS A MAP'S VALUE IS ITS COMPONENTS (ADR 0128 item 7, data.md
// §3.3): a tuple of three and a record of two, inserted, overwritten, read at
// a present and an absent key, counted by len and listed by keys, through a
// helper that takes the map unclaimed, on every target: Go a struct, the JVM a
// record, JavaScript an array, windows and windows32 w cells of a slot of
// 2 + w. The faults:
//   - the map left to lowering, which refuses several values where one is
//     wanted, the refusal before this build;
//   - a case arm's binder renamed without its projections, so `r.x` is read
//     as a module's name;
//   - a map read's payload given no shape, so `r.x` has no labels;
//   - the map's value typed by its first slot, which the verifier's W4 must
//     refuse;
//   - windows' slots given w = 1, three cells for w components, which must
//     answer otherwise.
func TestAProductIsAMapsValue(t *testing.T) {
	const tuples = "use io\n\n" +
		"fn get(m, k) { case m[k] { 'some(p) -> { (a, b, c) = p; a + b * c }; 'none -> 0 - 1 } }\n\n" +
		"fn run(n ∈ 0..16) {\n" +
		"    m = { var m := map(16); loop i = 0 { i >= n -> { m[1] := (7, 8, 9); m }; else -> { m[i] := (i * 10, i + 1, 2); again(i + 1) } } }\n" +
		"    ks = keys(m)\n" +
		"    io.print_int(get(m, 1))\n    io.print_int(get(m, 3))\n    io.print_int(get(m, 99))\n" +
		"    io.print_int(len(m))\n    io.print_int(len(ks))\n}\n\n" +
		"export fn main() { run(5); run(2) }\n"
	const wantTuples = "79 38 -1 5 5 79 -1 -1 2 2"
	const records = "use io\n\n" +
		"fn run(n ∈ 0..16) {\n" +
		"    m = { var m := map(16); loop i = 0 { i >= n -> m; else -> { m[i] := record { y : i + 1, x : i * 10 }; again(i + 1) } } }\n" +
		"    case m[2] { 'some(r) -> r.x * 100 + r.y; 'none -> 0 }\n}\n\n" +
		"export fn main() { io.print_int(run(5)) }\n"
	const wantRecords = "2003"
	targets := []string{"go", "windows", "windows32"}
	if _, err := exec.LookPath("node"); err == nil {
		targets = append(targets, "js")
	}
	if _, err := exec.LookPath("javac"); err == nil {
		targets = append(targets, "java")
	}
	for _, target := range targets {
		for src, want := range map[string]string{tuples: wantTuples, records: wantRecords} {
			if got, err := runOn(t, src, target); err != nil || got != want {
				t.Errorf("%s: %q, %v; want %s", target, got, err, want)
			}
		}
	}
	// sixteen keys in thirty-two slots, so that some stand side by side wherever each begins
	const crowded = "use io\nuse os\n\nexport fn main() {\n    k = len(os.Args()) % 2\n    var m := map(16)\n" +
		"    loop i = 0 { i >= 16 || len(m) >= 16 -> (); else -> { m[i + k] := (i, i * 2, i * 3); again(i + 1) } }\n" +
		"    io.print_int(loop i = 0, s = 0 { i >= 16 -> s; else -> again(i + 1, case m[i + k] { 'some(p) -> { (a, b, c) = p; if a == i && b == i * 2 && c == i * 3 { s + 1 } else { s } }; 'none -> s }) })\n}\n"
	if got, err := runOn(t, crowded, "windows"); err != nil || got != "16" {
		t.Errorf("sixteen products in a map of sixteen: %q, %v", got, err)
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		name, src, says string
		plant           *bool
	}{
		{"the binder renamed without its projections", records, "is not imported", &core.PlantCaseBinderUnbound},
		{"the value typed by its first slot", tuples, "W4", &ir.PlantSlotsUntyped},
	} {
		*c.plant = true
		_, err := runOn(t, c.src, "go")
		*c.plant = false
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("with %s: %v, want a refusal saying %q", c.name, err, c.says)
		}
	}
	ir.PlantMapStrideOne = true
	got, err := runOn(t, crowded, "windows")
	ir.PlantMapStrideOne = false
	if err == nil && got == "16" {
		t.Errorf("with windows' slots of three cells for three components the answer is still %s: the case cannot fail", got)
	}
}
