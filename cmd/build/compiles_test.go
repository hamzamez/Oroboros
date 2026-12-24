package build

import (
	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// compiledBeside compiles each program for each target, all at once or one after another, and is each one's text.
func compiledBeside(t *testing.T, atOnce bool) map[string]string {
	dir := t.TempDir()
	out := map[string]string{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, src := range []string{"examples/logic/eratosthenes.oro", "examples/case/calendar.oro", "examples/num/heron.oro"} {
		for _, target := range []string{"go", "browser", "windows"} {
			one := func() {
				defer wg.Done()
				key := target + " " + src
				to := filepath.Join(dir, strings.NewReplacer("/", "_", " ", "_").Replace(key))
				text := ""
				if err := gen.Run(gen.Options{Targets: "../../targets", Path: "../../lib", Src: "../../" + src, Target: target, Name: "gen", Package: "gauntlet", Out: to}); err != nil {
					text = "refused: " + err.Error()
				} else if b, err := os.ReadFile(to); err == nil {
					text = string(b)
				}
				mu.Lock()
				out[key] = text
				mu.Unlock()
			}
			wg.Add(1)
			if atOnce {
				go one()
			} else {
				one()
			}
		}
	}
	wg.Wait()
	return out
}

// TestTheCompilesRaced is the run the next test makes of this package built with the race detector. Four rounds: in the first every compile waits for the targets to be loaded, and one that waits for another races with none.
func TestTheCompilesRaced(t *testing.T) {
	if os.Getenv("ORO_RACED") == "" {
		t.Skip("run by TestCompilesBesideEachOther")
	}
	core.PlantsFromEnv()
	for range 4 {
		compiledBeside(t, true)
	}
}

// TWO COMPILES SHARE NOTHING THEY WRITE (sideby-2026-12-23): nine at once in a process give what nine in turn give. What is wrong only sometimes is asked of Go's race detector, which sees two of them reach one place and one of them write,
// whatever came of it: at night, and where a file that holds what is shared is changed. The one that shipped: the pass that unfolds a target's type names wrote them into the lists of the loaded target, which every compile's copy reads.
func TestCompilesBesideEachOther(t *testing.T) {
	t.Parallel()
	want := compiledBeside(t, false)
	for k, got := range compiledBeside(t, true) {
		if got != want[k] {
			t.Errorf("%s: compiled beside others it is not what it is alone", k)
		}
		if strings.HasPrefix(got, "refused") || got == "" {
			t.Errorf("%s: %q, so the test compares nothing", k, got)
		}
	}
	planted.Nightly(t, "emit/alias.go", "emit/loadmemo.go", "emit/host.go", "ir/registry.go", "ir/progfunc.go")
	clang := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "LLVM", "bin", "clang.exe")
	if _, err := os.Stat(clang); err != nil {
		t.Skip("the race detector's runtime is linked by a C compiler, and there is no clang")
	}
	exe := filepath.Join(t.TempDir(), "raced.exe")
	cmd := exec.Command("go", "test", "-race", "-c", "-o", exe, ".")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=1", "CC=clang", "PATH="+os.Getenv("PATH")+string(os.PathListSeparator)+filepath.Dir(clang))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("building with the race detector: %v\n%s", err, out)
	}
	raced := func(plants string) string {
		cmd := exec.Command(exe, "-test.run", "^TestTheCompilesRaced$")
		cmd.Env = append(os.Environ(), "ORO_RACED=1", "ORO_PLANTS="+plants, "GOMEMLIMIT=2000MiB")
		out, err := cmd.CombinedOutput()
		if err == nil {
			return ""
		}
		if i := strings.Index(string(out), "WARNING: DATA RACE"); i >= 0 {
			return string(out[i:min(len(out), i+1500)])
		}
		return "ended otherwise: " + string(out[max(0, len(out)-600):])
	}
	if got := raced(""); got != "" {
		t.Errorf("compiles beside each other share what one of them writes:\n%s", got)
	}
	// two compiles race only where they run at once, which a machine with every processor taken may not give in one process
	got := ""
	for i := 0; i < 4 && !strings.Contains(got, "DATA RACE"); i++ {
		got = raced("emit.PlantAliasWritesShared")
	}
	if !strings.Contains(got, "DATA RACE") {
		t.Errorf("PlantAliasWritesShared: the detector sees nothing, so its silence above says nothing: %q", got)
	}
}
