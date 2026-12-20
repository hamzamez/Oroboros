package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/emit"
	"github.com/hamzamez/Oroboros/planted"
)

// THE LOAD MEMO CHANGES NO EMISSION (emit/loadmemo.go): programs of the corpus compiled one after another in one process, each on a
// copy of one memoized load, emit what the emission sweep's processes emitted, each alone with a load of its own
// (gauntlet/check/testdata/emitted). A twentieth of the emitted outcomes, every target among them, each compiled as the sweep compiles
// it. And no compile writes the load it shares (emit/overlay.go): every field of each load, a compile's additions included, is what
// it was when memoized. A copy that loses a field, PlantCopyLosesAliases, changes some program's emission; an overlay that writes
// the load, PlantOverlayWritesTheLoad, changes a load's declarations.
func TestTheLoadMemoChangesNoEmission(t *testing.T) {
	planted.Nightly(t, "emit/loadmemo.go", "emit/version.go")
	if testing.Short() {
		t.Skip("compiles a seventh of the corpus")
	}
	text, err := os.ReadFile("../../gauntlet/check/outcomes.txt")
	if err != nil {
		t.Fatal(err)
	}
	type job struct {
		src, target, want string
		checked           bool
	}
	var jobs []job
	n := 0
	for _, l := range strings.Split(string(text), "\n") {
		f := strings.Fields(l)
		if len(f) < 4 || f[0] != "==" || f[3] != "emitted" {
			continue
		}
		if n++; n%20 != 0 {
			continue
		}
		ext := map[string]string{"go": "go", "browser": "mjs", "java": "java", "windows": "ll"}[f[2]]
		name := strings.NewReplacer("/", "_", ".oro", "").Replace(f[1]) + "." + f[2] + "." + ext
		// as the sweep compiles it (cmd/check's needsChecked): a case, or a first line that says so, with -checked
		first, _ := os.ReadFile("../../" + f[1])
		line, _, _ := strings.Cut(string(first), "\n")
		checked := strings.HasPrefix(f[1], "gauntlet/differential/cases/") || strings.Contains(line, "BUILT WITH `-checked`")
		jobs = append(jobs, job{f[1], f[2], filepath.Join("../../gauntlet/check/testdata/emitted", name), checked})
	}
	if len(jobs) < 30 {
		t.Fatalf("%d programs: the sample cannot see the memo", len(jobs))
	}
	emit.ForgetLoads()
	emit.WitnessLoads = true
	defer func() { emit.WitnessLoads = false; emit.ForgetLoads() }()
	// ALONE is each program compiled from a load of its own (emit.LoadAlone), as before the memo; the memo's compiles, in a batch
	// sharing each load, must emit the same, byte for byte. Read from the compiler, never from the baseline, which an accept writes
	// only after the compiler's tests pass: a change of emission in the sample would otherwise never be accepted.
	alone := map[job][]byte{}
	compile := func(j job, dir string) ([]byte, error) {
		out := filepath.Join(dir, filepath.Base(j.want)) // the sweep's name: Java's class is the file's
		if err := run("../../targets", "../../"+j.src, j.target, out, "", "../../lib", j.checked, ""); err != nil {
			return nil, err
		}
		return os.ReadFile(out)
	}
	emit.LoadAlone = true
	for _, j := range jobs {
		got, err := compile(j, t.TempDir())
		if err != nil {
			t.Fatalf("%s on %s alone: %v", j.src, j.target, err)
		}
		alone[j] = got
	}
	emit.LoadAlone = false
	differ := func(jobs []job) (bad []string) {
		dir := t.TempDir()
		for _, j := range jobs {
			got, err := compile(j, dir)
			if err != nil {
				bad = append(bad, j.src+" on "+j.target+": "+err.Error())
				continue
			}
			if string(got) != string(alone[j]) {
				bad = append(bad, j.src+" on "+j.target)
			}
		}
		return bad
	}
	if bad := differ(jobs); len(bad) > 0 {
		t.Errorf("%d of %d programs emit otherwise than alone: %s", len(bad), len(jobs), strings.Join(bad[:min(len(bad), 8)], "; "))
	}
	written, held := emit.WrittenLoads()
	if len(written) > 0 || held < 4 {
		t.Errorf("of %d loads witnessed, a compile wrote %s", held, strings.Join(written, ", "))
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantOverlayWritesTheLoad = true
	differ(jobs[:6])
	emit.PlantOverlayWritesTheLoad = false
	if written, _ := emit.WrittenLoads(); len(written) == 0 {
		t.Error("with the overlay writing the load, some load's declarations should change, so the witness can fail")
	}
	// a declaration's signature shared with the load: fnv's ReadFile on the JVM, its result.Result given its tag and slots in place
	emit.ForgetLoads()
	emit.PlantCopySharesSigs = true
	if err := run("../../targets", "../../examples/hash/fnv.oro", "java", filepath.Join(t.TempDir(), "Fnv.java"), "", "../../lib", false, ""); err != nil {
		t.Fatal(err)
	}
	emit.PlantCopySharesSigs = false
	if written, _ := emit.WrittenLoads(); len(written) == 0 {
		t.Error("with the signatures shared, a compile giving a variant its tag and slots should write the load, so the witness can fail")
	}
	emit.ForgetLoads()
	emit.PlantCopyLosesAliases = true
	defer func() { emit.PlantCopyLosesAliases = false }()
	if bad := differ(jobs); len(bad) == 0 {
		t.Error("with a copy that loses the aliases, some program's emission should change, so the witness can fail")
	}
}
