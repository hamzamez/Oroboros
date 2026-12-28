package main

// WHAT A STOPPED RUN HAD FOUND STANDS (stopped-2026-12-28). A run from scratch wrote its record when it ended, so one that was stopped, by a person, a restart or a crash, left nothing, and two hours were run again.
// A verdict is a statement of its key, "under key K, test t passed", true when it is computed and not when the run ends: so each group's tests and each step are written down as they end, in .check/sofar.json, and the next
// run from scratch within the day continues from there, as it continues one that failed (resumes). The run's own record, once written, replaces it.
//
// Two conditions make a statement true of its key. The tree is asked again before each writing, and nothing is written once the base moved, since a test that passed may have read the edit. And a test's key holds the files its
// package was seen to open beside those the key says (testreads.go), those seen so far.

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// savedEvery is how often what ended since is written.
const savedEvery = 20 * time.Second

// soFar is what has ended in this run.
type soFar struct {
	mu       sync.Mutex
	tier2    bool
	began    time.Time
	follows  string            // when the record on disk was written, which this run began from
	passed   map[string]string // each test that passed, with its key but for its package's strangers
	failed   map[string]bool   // each that did not
	steps    map[string]result
	chapters map[string]chapterRecord
	asked    *asked
	new      bool
	quit     chan struct{}
	done     chan struct{}
}

func (c *checker) soFarPath() string { return filepath.Join(c.work, "sofar.json") }

// readSoFar is what the run that began from the record of follows had found, where it was stopped.
func (c *checker) readSoFar(follows string) (runRecord, bool) {
	var v runRecord
	b, err := os.ReadFile(c.soFarPath())
	if err != nil || json.Unmarshal(b, &v) != nil || !v.Stopped || v.Follows != follows && !PlantSoFarOfAnyRun {
		return runRecord{}, false
	}
	return v, true
}

// PlantSoFarOfAnyRun reads what a run wrote before one that ended after it (TestAStoppedRunIsContinued).
var PlantSoFarOfAnyRun bool

// saves begins the writing, follows the record on disk's time.
func (c *checker) saves(follows string, tier2 bool) {
	s := &soFar{tier2: tier2, began: time.Now(), follows: follows, passed: map[string]string{}, failed: map[string]bool{}, steps: map[string]result{}, quit: make(chan struct{}), done: make(chan struct{})}
	c.found = s
	go func() {
		defer close(s.done)
		tick := time.NewTicker(savedEvery)
		defer tick.Stop()
		for {
			select {
			case <-s.quit:
				return
			case <-tick.C:
				c.save()
			}
		}
	}()
}

// saved ends it: the run's own record follows.
func (c *checker) saved() {
	if c.found != nil {
		close(c.found.quit)
		<-c.found.done
		c.found = nil
	}
}

// foundTests is a group's report, once what the group read is known.
func (c *checker) foundTests(a *asked, report map[testKey]testEvent) {
	s := c.found
	if s == nil {
		return
	}
	a.mu.Lock() // which holds the keys (asked.took)
	keys := map[string]string{}
	for k := range report {
		keys[k.pkg+" "+k.test] = c.testKeys[k.pkg+" "+k.test]
	}
	a.mu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.asked, s.new = a, true
	for k, e := range report {
		t := k.pkg + " " + k.test
		if keys[t] == "" {
			continue
		}
		delete(s.passed, t)
		delete(s.failed, t)
		if e.Action == "pass" {
			s.passed[t] = keys[t]
		} else {
			s.failed[t] = true
		}
	}
}

// foundStep is a step's result. The emission's is left out: its outcomes have a memo of their own (sweepmemo.go), and the record of it is with its digest.
func (c *checker) foundStep(name string, r result) {
	s := c.found
	if s == nil || r.status == skip || r.reused || name == "emission" || name == "emission-windows32" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.steps[name], s.new = r, true
	if name == "book" {
		s.chapters = maps.Clone(c.chapterRuns)
	}
}

// save writes what ended, where the tree is the one the run began on.
func (c *checker) save() {
	s := c.found
	s.mu.Lock()
	if !s.new {
		s.mu.Unlock()
		return
	}
	s.new = false
	v, ours := c.soFarRecord(s), s.chapters
	s.mu.Unlock()
	end, err := c.treeKeys(s.tier2)
	if err != nil || end.base != c.keys.base && !PlantSoFarOfAMovedTree {
		return
	}
	for ch, r := range v.Chapters {
		if _, ran := ours[ch]; ran && end.chapters[ch] != r.Key {
			delete(v.Chapters, ch) // edited during the run
		}
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return
	}
	if part := c.soFarPath() + ".part"; os.WriteFile(part, b, 0o644) == nil {
		_ = os.Rename(part, c.soFarPath())
	}
}

// PlantSoFarOfAMovedTree writes it all the same (TestAStoppedRunIsContinued).
var PlantSoFarOfAMovedTree bool

// soFarRecord is the record of what ended, over the one this run continues.
func (c *checker) soFarRecord(s *soFar) runRecord {
	prior := c.prior
	if !c.resuming {
		prior = runRecord{Scratch: prior.Scratch, Faults: prior.Faults}
	}
	now := time.Now().Format(time.RFC3339)
	v := runRecord{When: now, Follows: s.follows, Stopped: true, Steps: copied(prior.Steps), Details: copied(prior.Details), Emission: copied(prior.Emission), Keys: copied(prior.Keys), Ran: copied(prior.Ran),
		Chapters: copied(prior.Chapters), Packages: copied(prior.Packages), Tests: copied(prior.Tests), Strangers: copied(prior.Strangers),
		Scratch: prior.Scratch, Faults: prior.Faults, Attempt: prior.Attempt, Resumable: prior.Resumable, Draws: c.drawn()}
	if !c.resuming {
		if v.Attempt, v.Resumable = s.began.Format(time.RFC3339), "full"; c.night {
			v.Resumable = "night"
		}
	}
	for name, r := range s.steps {
		v.Steps[name], v.Details[name], v.Ran[name], v.Keys[name] = r.status, r.detail, now, c.keys.of(name)
		if name == "endings" {
			v.Keys[name] = c.keys.tree
		}
	}
	if s.asked != nil {
		s.asked.mu.Lock()
		maps.Copy(v.Strangers, s.asked.seen())
		s.asked.mu.Unlock()
	}
	for t, k := range s.passed {
		p, _, _ := strings.Cut(t, " ")
		v.Tests[t] = k + c.keys.also(v.Strangers[p])
	}
	for t := range s.failed {
		p, _, _ := strings.Cut(t, " ")
		delete(v.Tests, t)
		delete(v.Packages, p)
	}
	maps.Copy(v.Chapters, s.chapters)
	return v
}

// copied is a map of its own, never nil.
func copied[K comparable, V any](m map[K]V) map[K]V {
	out := make(map[K]V, len(m))
	maps.Copy(out, m)
	return out
}
