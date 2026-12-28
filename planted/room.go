package planted

import (
	"os"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"strconv"
)

// A TEST'S ROOM IS OF WHAT LIVES IN IT (testroom-2026-12-28). The check has the collector run a quarter as often, and bounds what a process may fill by it. The bound was one number, 1,200 MB, and where more than that LIVES the collector never
// reaches it: it ran without end on every processor there was, and one test took 871 s of processor where it takes 47. So the bound is said again after each collection: the room given, or what lives and as much again,
// at most aGigabyte of it, where that is more: about where Go's own collector would begin the next. What a process holds is then of its test, and not of what the last run gave it.

// RoomEnv is the room of a test process, in MB, said by the check (cmd/check/groups.go); none, and Go's own settings hold.
const RoomEnv = "ORO_ROOM"

// PlantRoomFixed keeps the bound as it was given, as before (TestATestsRoomIsOfWhatLives).
var PlantRoomFixed = os.Getenv("ORO_ROOM_FIXED") != ""

// PlantRoomTwice lets what lives be filled as much again however much it is, as before: tests of one process hold what they hold together, and 3 GB of them might fill 6 (TestATestsRoomIsOfWhatLives).
var PlantRoomTwice = os.Getenv("ORO_ROOM_TWICE") != ""

const aGigabyte = 1 << 30

// roomOf is what a process whose tests hold live bytes may fill.
func roomOf(given, live int64, twice bool) int64 {
	more := live
	if !twice {
		more = min(live, aGigabyte)
	}
	return max(given, live+more)
}

type tick struct{ _ *int }

func init() {
	n, err := strconv.Atoi(os.Getenv(RoomEnv))
	if err != nil || n <= 0 {
		return
	}
	given := int64(n) << 20
	debug.SetMemoryLimit(given)
	if PlantRoomFixed {
		return
	}
	// what is not reached is finalized once a collection has ended, and this makes itself not reached again each time: no goroutine waits and no clock is asked
	now := given
	live := []metrics.Sample{{Name: "/gc/heap/live:bytes"}}
	var again func(*tick)
	again = func(*tick) {
		metrics.Read(live)
		room := roomOf(given, int64(live[0].Value.Uint64()), PlantRoomTwice)
		if room > now+now/16 || room < now-now/16 { // the world stops for a moment where the bound is said
			now = room
			debug.SetMemoryLimit(room)
		}
		runtime.SetFinalizer(&tick{new(int)}, again)
	}
	runtime.SetFinalizer(&tick{new(int)}, again)
}
