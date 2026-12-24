package build

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
	"testing"
	"time"
)

// UUIDS MADE AND READ (examples/win/uuid.oro): one made is of version 4 and its variant, and no two are the same; one read is said again in small letters, its version the thirteenth digit, and one of version 1 of the day its ticks are, RFC 9562's own example (22 February 2022) among them.
func TestUUIDsAreMadeAndRead(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	args := []string{"C232AB00-9414-11EC-B3C8-9F6BDECED846", "919108f7-52d1-4320-9bac-f847db4148a8", "nope", "", "{919108f7-52d1-4320-9bac-f847db4148a8}"}
	want := []string{"c232ab00-9414-11ec-b3c8-9f6bdeced846 version 1 of 2022-02-22", "919108f7-52d1-4320-9bac-f847db4148a8 version 4", "no UUID", "no UUID", "no UUID"}
	epoch := time.Date(1582, 10, 15, 0, 0, 0, 0, time.UTC)
	for range 40 {
		a, b, c, d, e := r.Uint32(), uint16(r.Uint32()), 0x1000|r.Uint32()&0xfff, uint16(r.Uint32()), r.Uint64()>>16
		s := fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", a, b, c, d, e)
		ticks := uint64(c&0xfff)<<48 | uint64(b)<<32 | uint64(a)
		day := epoch.AddDate(0, 0, int(ticks/864e9))
		says := s + " version 1 of " + day.Format("2006-01-02")
		if day.Year() < 1601 {
			says = s + " version 1 of before 1601"
		}
		args, want = append(args, strings.ToUpper(s)), append(want, says)
	}
	four, made := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\n$`), map[string]bool{}
	for _, target := range []string{"windows", "windows32"} {
		if got, w := winRunWith(t, "uuid", target, ".", args...), strings.Join(want, "\n")+"\n"; got != w {
			t.Errorf("%s:\n%s\nwant\n%s", target, got, w)
		}
		for range 2 {
			u := winRun(t, "uuid", target, ".")
			if !four.MatchString(u) || made[u] {
				t.Errorf("%s: made %q", target, u)
			}
			made[u] = true
		}
	}
}
