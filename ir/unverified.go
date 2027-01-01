package ir

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/hamzamez/oroboros/emit"
)

// A TEXT THAT DOES NOT VERIFY IS NO VERDICT ON THE PROGRAM (unverified-2027-01-01). A refusal says what the program does not show, and another way of compiling it may show it, so the next is tried. What the verifier refuses is this compiler's own
// text: two of its passes say two things, whatever the program is. The next way was tried for that too, and said nothing: a rule that read a table after it was given back was seen by nobody where the whole form stood. So each is kept on the target, of
// this compile as the target is, and is told where the program is taken all the same.

type unverifiedKey struct{}

type unverified struct {
	mu   sync.Mutex
	said []string
}

// PlantUnverifiedUntold keeps none of them, as before (TestAnUnverifiedTextIsTold).
var PlantUnverifiedUntold bool

// notVerified is the error that f's text, what of it says, does not verify, kept to be told.
func notVerified(tg *emit.Target, f, what string, err error) error {
	out := fmt.Errorf("%s: %s does not verify:\n%v", f, what, err)
	if PlantUnverifiedUntold {
		return out
	}
	v, _ := tg.Cache().LoadOrStore(unverifiedKey{}, &unverified{})
	u := v.(*unverified)
	first, _, _ := strings.Cut(strings.TrimSpace(err.Error()), "\n")
	u.mu.Lock()
	defer u.mu.Unlock()
	if s := f + ": " + first; !slices.Contains(u.said, s) {
		u.said = append(u.said, s)
	}
	return out
}

// Unverified are the functions of tg's compile whose texts did not verify, each with the first thing said of it, in order of their names.
func Unverified(tg *emit.Target) []string {
	v, ok := tg.Cache().Load(unverifiedKey{})
	if !ok {
		return nil
	}
	u := v.(*unverified)
	u.mu.Lock()
	defer u.mu.Unlock()
	out := slices.Clone(u.said)
	slices.Sort(out)
	return out
}
