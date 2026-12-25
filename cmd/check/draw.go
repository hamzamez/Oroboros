package main

import (
	"maps"
	"os"
	"sync"
)

// WHAT A RANDOM SEARCH DRAWS FROM (draws-2026-12-25). A search's seed is of the key of the code it reads, so that a verdict is a function of its key (planted.Seed). Two things were wrong. The tooling and acceptance
// steps were given no key, and their searches drew from the clock. And a run that continues a failed one drew again, of the mended code: so the case that failed was not asked again, and
// other cases were, and a search that finds one thing in a few thousand failed run after run, each mend of a line costing the step.

// drawing is held while a checker's draws are read or written: the compiler step's groups run beside each other, and a checker is copied in its tests.
var drawing sync.Mutex

// PlantDrawAgain draws anew in a run that continues a failed one (TestAContinuedRunDrawsWhatTheFailedOneDrew).
var PlantDrawAgain bool

// drawOf is what the searches of a package, or of a step, draw from: in a run that continues a failed one, what they drew from there, and else key.
func (c *checker) drawOf(what, key string) string {
	drawing.Lock()
	defer drawing.Unlock()
	if d := c.prior.Draws[what]; d != "" && c.resuming && !PlantDrawAgain {
		key = d
	}
	if c.draws == nil {
		c.draws = map[string]string{}
	}
	c.draws[what] = key
	return key
}

// drawn is the record of them: a run that continues another keeps what that one drew for what this one did not run.
func (c *checker) drawn() map[string]string {
	drawing.Lock()
	defer drawing.Unlock()
	d := map[string]string{}
	if c.resuming {
		maps.Copy(d, c.prior.Draws)
	}
	maps.Copy(d, c.draws)
	return d
}

// surveyEnv is the environment of a step that runs a survey's tests: at night they draw as they like.
func (c *checker) surveyEnv(step string) []string {
	if c.night {
		return os.Environ()
	}
	return append(os.Environ(), "ORO_DRAW="+c.drawOf(step, c.keys.of(step)))
}
