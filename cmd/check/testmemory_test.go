package main

import (
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// holdsEnv has this test program be the two tests that TestATestsMemoryIsMeasured looks at, or what one of them starts.
const holdsEnv = "ORO_HOLDS_HELPER"

func TestHoldsLittleHelper(t *testing.T) {
	if os.Getenv(holdsEnv) == "" {
		return
	}
	time.Sleep(6 * lookEvery)
}

func TestHoldsMuchHelper(t *testing.T) {
	switch os.Getenv(holdsEnv) {
	case "parent": // what a test starts is its own too
		c := exec.Command(os.Args[0], "-test.run=^TestHoldsMuchHelper$")
		c.Env = append(os.Environ(), holdsEnv+"=child")
		if b, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, b)
		}
	case "child":
		b := make([]byte, 300<<20)
		for i := 0; i < len(b); i += 4096 {
			b[i] = 1
		}
		time.Sleep(6 * lookEvery)
		runtime.KeepAlive(b)
	}
}

// WHAT A TEST HOLDS IS MEASURED, with the programs it starts, and is no other's of its group.
func TestATestsMemoryIsMeasured(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the job is built for Windows")
	}
	cmd := exec.Command("go", "tool", "test2json", "-t", "-p", "p", os.Args[0], "-test.v=test2json", "-test.run=^(TestHoldsLittleHelper|TestHoldsMuchHelper)$")
	cmd.Env = append(os.Environ(), holdsEnv+"=parent")
	var r running
	done, err := watched(cmd, &r)
	if err != nil {
		t.Fatal(err)
	}
	err = cmd.Wait()
	done()
	if err != nil {
		t.Fatalf("%v\n%s", err, r.said.String())
	}
	little, much := r.most["TestHoldsLittleHelper"], r.most["TestHoldsMuchHelper"]
	if little <= 0 || little > 250 || much < little+290 || len(r.most) != 2 || len(r.now) != 0 {
		t.Errorf("a test that holds little %.0f MB, one that starts a program of 300 MB %.0f; %d told, %d running still", little, much, len(r.most), len(r.now))
	}
	if _, report := readTestJSON(r.said.Bytes()); len(report) != 2 {
		t.Errorf("%d of the two tests reported", len(report))
	}
}

// A GROUP CLAIMS WHAT ITS TESTS HELD, the most of them and the margin; its package's claim where one was not measured, and more than that where they held more.
func TestAGroupClaimsWhatItsTestsHeld(t *testing.T) {
	const pkg = "github.com/hamzamez/oroboros/cmd/build"
	held := map[testKey]float64{{pkg, "A"}: 200, {pkg, "B"}: 400, {pkg, "C"}: 9000, {pkg, "D"}: 10}
	claims := func(tests ...string) uint64 { return group{pkg: pkg, tests: tests}.claimOf(held) >> 20 }
	whole := groupClaim(pkg) >> 20
	ask := func() [5]uint64 {
		return [5]uint64{claims("A", "B"), claims("A", "new"), claims("C", "B"), claims("D"), group{pkgs: []string{pkg}}.claimOf(held) >> 20}
	}
	if got, want := ask(), ([5]uint64{540, whole, 12150, 256, groupClaim("") >> 20}); got != want {
		t.Errorf("the claims are %v MB, want %v", got, want)
	}
	if !planted.Due(t) {
		return
	}
	PlantClaimsByPackage = true
	defer func() { PlantClaimsByPackage = false }()
	if got := ask(); got[0] != whole {
		t.Errorf("PlantClaimsByPackage claims %d MB of a group that holds 400, so the test cannot fail", got[0])
	}
}
