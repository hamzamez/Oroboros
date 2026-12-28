package planted

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// TestRoomHelper is the process the next test looks at: 160 MB live in it, in small pieces, and 1,600 more come and go.
func TestRoomHelper(t *testing.T) {
	if os.Getenv(RoomEnv) == "" {
		return
	}
	type piece struct {
		next *piece
		_    [120]byte
	}
	var held, passing *piece
	for i := 0; i < 160<<20/128; i++ {
		held = &piece{next: held}
	}
	for i := 0; i < 1600<<20/128; i++ {
		passing = &piece{next: nil}
	}
	runtime.KeepAlive(held)
	runtime.KeepAlive(passing)
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	t.Logf("collections %d", m.NumGC)
}

// A TEST'S ROOM IS OF WHAT LIVES IN IT: given 100 MB, a process in which 160 live collects as often as Go's own would, once each time as much again has been made; with the bound left where it was given, it does nothing else.
func TestATestsRoomIsOfWhatLives(t *testing.T) {
	run := func(fixed string) int {
		c := exec.Command(os.Args[0], "-test.run=^TestRoomHelper$", "-test.v")
		c.Env = append(os.Environ(), RoomEnv+"=100", "GOGC=400", "ORO_ROOM_FIXED="+fixed, "GOMAXPROCS=2")
		b, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, b)
		}
		_, s, _ := strings.Cut(string(b), "collections ")
		n, err := strconv.Atoi(strings.Fields(s + " none")[0])
		if err != nil {
			t.Fatalf("%v\n%s", err, b)
		}
		return n
	}
	if n := run(""); n < 5 || n > 40 {
		t.Errorf("%d collections, want about a dozen: 160 MB live, and 1,600 come and go", n)
	}
	if !Due(t) {
		return
	}
	if n := run("PlantRoomFixed"); n < 80 {
		t.Errorf("PlantRoomFixed: %d collections, so this test cannot see it", n)
	}
}
