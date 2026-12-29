package main

// AN ACCEPT REUSES THE VERDICT OF A PASSING RUN OF THE SAME TREE (CLAUDE.md
// plan item 0, hamza 2026-11-20: "agree, put it in the plan").
//
// The check is a function of what it reads, the tree's files and the toolchain
// that reads them: the emitter is a function of its input, which this check
// verifies (the gauntlet step, the IR's reprinting, byte-identical emission),
// and every other step is a verdict no second run on the same input changes.
// So a run's verdicts are those of every run of the same input, and a step
// that paid a review run and then an accepting run of one tree paid twice for
// one verdict.
//
// THE INPUT is a hash: SHA-256 over every file git would track (tracked, and
// untracked but not ignored), each as its path, a NUL, its length and its bytes,
// in path order; with `go version` and the -tier2 flag. A run that writes no
// baseline records its steps' statuses under the hash taken when it began, and
// only if the hash is the same when it ends (a tree edited during a run was
// not the tree checked). An -accept whose hash is the record's, the record's
// compiler and differential steps passing, runs the emission step alone, for
// the baselines it writes from, and takes every other step's verdict from the
// record. Its emission must be the recorded one, outcome for outcome
// (formatOutcomes' digest): a difference is the emitter not a function of its
// input, and the accept is refused.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// runRecord is a run's record, .check/verdict.json.
type runRecord struct {
	Tree     string            // the input's hash
	When     string            // when the run ended
	Steps    map[string]status // each step's status
	Details  map[string]string // and its detail line
	Emission map[string]string // each emission step's digest of its outcomes
	// Keys is the key each step's verdict was computed under (keys.go), and
	// Chapters each chapter's that held; a step reused keeps its entry, so a
	// record is a set of statements "under key K, step s passed"
	Keys     map[string]string
	Ran      map[string]string // when each step's recorded verdict was computed
	Chapters map[string]chapterRecord
	// Packages is each compiler package whose tests all passed, with the key of what they
	// read (keys.go): a run under that key has their verdict.
	Packages map[string]string
	// Tests is each compiler test that passed, "package test", with the key it passed under (testcorpus.go).
	Tests map[string]string
	// Strangers are the files each package's tests were seen to open that packageReads leaves out: they are in the keys above from then on (testreads.go).
	Strangers map[string][]string `json:",omitempty"`
	// Scratch is when the last run from scratch ended: every step run, none
	// reused, all passing. The memo is trusted for a day after it (keys.go).
	Scratch string
	// Faults is when the last run that planted every fault ended, from scratch and all passing (faults.go).
	Faults string
	// Attempt is when the last run from scratch ended, whatever it gave: every verdict of this record is of it or later.
	Attempt string `json:",omitempty"`
	// Resumable is "full" or "night" where that run failed and nothing but its own continuations wrote here since: the next -full, or -night, runs what it did not pass (resumes).
	Resumable string `json:",omitempty"`
	// Draws is what each package's random searches drew from in that run, which its continuations draw from too (draw.go).
	Draws map[string]string `json:",omitempty"`
	// Stopped says the run did not end, and this is what it had found; Follows is when the record it began from was written (stopped.go).
	Stopped bool   `json:",omitempty"`
	Follows string `json:",omitempty"`
}

// resumes says a run asked from scratch continues the last one, which failed less than a day ago: it takes what passed there under its key, and runs every other test, heavy ones too, as a run from scratch does.
// Until 2026-12-23 one failing test, of 1,859, cost the whole run again (resume-2026-12-23). A -night continues a -night alone, since a -full plants fewer faults.
func resumes(v runRecord, full, night bool, now time.Time) bool {
	if !(full || night) || v.Resumable == "" || night && v.Resumable != "night" {
		return false
	}
	return within(v.Attempt, now) || PlantResumeAnyAge
}

// within says at is a time less than scratchAge ago.
func within(at string, now time.Time) bool {
	t, err := time.Parse(time.RFC3339, at)
	return err == nil && now.Sub(t) <= scratchAge
}

// PlantResumeAnyAge continues a run however old, and PlantResumeKeepsOld lets a run from scratch leave in the record what older runs passed and it did not run (TestAFailedRunFromScratchIsContinued).
var PlantResumeAnyAge, PlantResumeKeepsOld bool

// chapterRecord is a chapter that held, under its key, and its checker's line.
type chapterRecord struct {
	Key     string
	Summary string
	Reused  bool `json:"-"`
}

// PlantVerdictAnyTree reuses a record whatever tree it was taken of
// (TestAVerdictIsReusedOnlyForItsTree).
var PlantVerdictAnyTree bool

// PlantEmissionDigestUnchecked accepts a reused verdict whatever the emission
// rerun gave (TestAVerdictIsReusedOnlyForItsTree).
var PlantEmissionDigestUnchecked bool

// inputHash is the hash of what a run reads, the whole tree's (keys.go).
func (c *checker) inputHash(tier2 bool) (string, error) {
	k, err := c.treeKeys(tier2)
	return k.tree, err
}

// emissionDigest is the hash of a sweep's outcomes as outcomes.txt holds them.
func emissionDigest(outs []outcome) string {
	s := sha256.Sum256([]byte(formatOutcomes(outs)))
	return hex.EncodeToString(s[:])
}

func (c *checker) verdictPath() string { return filepath.Join(c.work, "verdict.json") }

func (c *checker) readVerdict() (runRecord, bool) {
	var v runRecord
	b, err := os.ReadFile(c.verdictPath())
	if err != nil || json.Unmarshal(b, &v) != nil {
		return runRecord{}, false
	}
	return v, true
}

func (c *checker) writeVerdict(v runRecord) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(c.verdictPath(), b, 0o644); err != nil {
		return err
	}
	_ = os.Remove(c.soFarPath()) // of a run before this one, or this one's own
	return nil
}

// reusable says whether record v decides an accept of the tree whose keys
// are k, and why not: the base's verdicts are the record's when its compiler
// and differential steps passed under this base (keys.go), the tree's prose
// free to differ.
func reusable(v runRecord, k treeKeys, differential string) (bool, string) {
	switch {
	case v.Tree == "":
		return false, "no run of this tree is recorded"
	case (v.Keys["compiler"] != k.of("compiler") || v.Keys[differential] != k.of(differential)) && !PlantVerdictAnyTree:
		return false, "the tree's base is not the one the last run checked"
	case v.Steps["compiler"] != pass:
		return false, "the last run's compiler step is " + string(v.Steps["compiler"])
	case v.Steps[differential] != pass:
		return false, "the last run's " + differential + " step is " + string(v.Steps[differential])
	case v.Steps["tooling"] == fail, v.Steps["acceptance"] == fail:
		return false, "the last run's tooling or acceptance step failed"
	}
	return true, ""
}

// sameEmission says whether a rerun's emission is the recorded one.
func sameEmission(v runRecord, step, digest string) bool {
	return PlantEmissionDigestUnchecked || v.Emission[step] == digest
}

// PlantRecordOnTreeMove refuses a record when anything moved, prose included, as
// the whole tree's hash did (TestAProseEditDuringARunKeepsItsRecord).
var PlantRecordOnTreeMove bool

// recordRun writes this run's verdicts, when it read one tree throughout,
// merged with the prior record's: a step this run reused or skipped keeps its
// entry, a statement about its own key, true whatever tree is checked now.
func (c *checker) recordRun(began string, tier2 bool, emissions map[string]string, scratch bool) {
	// A VERDICT IS OF ITS KEY'S PART OF THE TREE (keys.go): the base moved during
	// the run, and the run's verdicts are of no one tree; prose moved, which no
	// verdict read, and they stand (a result written while the check runs)
	end, err := c.treeKeys(tier2)
	if err != nil || (end.base != c.keys.base && !PlantRecordOnTreeMove) {
		return
	}
	if PlantRecordOnTreeMove && end.tree != began {
		return
	}
	prior := c.prior
	if c.everything && !c.incremental && !PlantResumeKeepsOld {
		prior = runRecord{Scratch: prior.Scratch, Faults: prior.Faults} // a test its group did not reach has no verdict, and not an older run's
	}
	v := runRecord{Tree: began, When: time.Now().Format(time.RFC3339), Steps: map[string]status{},
		Details: map[string]string{}, Emission: map[string]string{}, Keys: map[string]string{},
		Ran: map[string]string{}, Chapters: map[string]chapterRecord{}, Scratch: prior.Scratch, Faults: prior.Faults, Attempt: prior.Attempt, Draws: c.drawn()}
	switch {
	case c.everything && c.resuming:
		v.Resumable = prior.Resumable
	case c.everything && !c.incremental:
		if v.Attempt, v.Resumable = v.When, "full"; c.night {
			v.Resumable = "night"
		}
	}
	for name, st := range prior.Steps {
		v.Steps[name], v.Details[name], v.Keys[name], v.Ran[name] = st, prior.Details[name], prior.Keys[name], prior.Ran[name]
		if v.Ran[name] == "" {
			v.Ran[name] = prior.When
		}
	}
	for name, d := range prior.Emission {
		v.Emission[name] = d
	}
	for ch, r := range prior.Chapters {
		v.Chapters[ch] = r
	}
	for name, r := range c.results {
		if r.status == skip || r.reused {
			continue
		}
		v.Steps[name], v.Details[name], v.Ran[name] = r.status, r.detail, v.When
		switch {
		case name == "endings":
			v.Keys[name] = c.keys.tree
		default:
			v.Keys[name] = c.keys.of(name)
		}
	}
	v.Tests = map[string]string{}
	for t, k := range prior.Tests {
		v.Tests[t] = k
	}
	for t, k := range c.testKeys {
		if ok, ran := c.testsPassed[t]; ran {
			if delete(v.Tests, t); ok {
				v.Tests[t] = k
			}
		}
	}
	if v.Strangers = c.strangers; v.Strangers == nil {
		v.Strangers = prior.Strangers
	}
	v.Packages = map[string]string{}
	for p, k := range prior.Packages {
		v.Packages[p] = k
	}
	for p, held := range c.packageRuns {
		if delete(v.Packages, p); held {
			v.Packages[p] = c.keys.pkg(p) + c.keys.also(c.strangers[p])
			if c.lightTier || c.leftOf[p] {
				v.Packages[p] += lightMark // its light tests passed, not its heavy ones, or those of the change and not the night's
			}
		}
	}
	for name, d := range emissions {
		v.Emission[name] = d
	}
	if r, ok := c.results["book"]; ok && r.status != skip {
		for ch, rec := range c.chapterRuns {
			if end.chapters[ch] == rec.Key { // a chapter edited during the run is not recorded
				v.Chapters[ch] = rec
			}
		}
		if r.status == fail {
			for ch := range v.Chapters {
				if _, held := c.chapterRuns[ch]; !held {
					delete(v.Chapters, ch)
				}
			}
		}
	}
	if scratch {
		at := time.Now()
		if t, err := time.Parse(time.RFC3339, v.Attempt); err == nil && c.resuming {
			at = t // as old as the oldest of its verdicts
		}
		v = c.ran(v, at)
	}
	_ = c.writeVerdict(v)
}

// wholeRun is whether every step ran from scratch, here, and passed.
func (c *checker) wholeRun() bool {
	for _, r := range c.results {
		if r.status != pass || r.reused && !c.resuming {
			return false
		}
	}
	return c.resuming || !c.incremental && c.chaptersReused == 0
}

// ran is v with when a run from scratch ended, and where it was the night's, when every fault was planted.
func (c *checker) ran(v runRecord, now time.Time) runRecord {
	v.Scratch, v.Resumable = now.Format(time.RFC3339), ""
	if c.night {
		v.Faults = v.Scratch
	}
	return v
}

// reuseRefusal is why a record does not decide this accept, "" when it does:
// the main tier's steps, and the second tier's differential when -tier2 runs.
func reuseRefusal(v runRecord, tree string, c, c32 *checker) string {
	if ok, why := reusable(v, c.keys, c.differentialStep()); !ok {
		return why
	}
	if c32 != nil && v.Steps[c32.differentialStep()] != pass {
		return "the last run's " + c32.differentialStep() + " step is " + string(v.Steps[c32.differentialStep()])
	}
	return ""
}

// lightMark ends a package's recorded key where only its light tests ran (groups.go's tier).
const lightMark = "#light"

// reusesPackage says a package's recorded key is this run's: its own, or, in a run of the light tier, its own as the light
// tier ran it. A run of every test reuses no light tier's verdict (TestAPlainRunIsTheLightTier).
func (c *checker) reusesPackage(recorded, p string) bool {
	k := c.keys.pkg(p) + c.keys.also(c.prior.Strangers[p])
	return recorded == k || (c.lightTier || PlantLightReusedWhole) && recorded == k+lightMark
}

// PlantLightReusedWhole reuses a light tier's verdict in any run, as a whole package's.
var PlantLightReusedWhole bool
