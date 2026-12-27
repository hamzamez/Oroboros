package main

import (
	"maps"
	"slices"
)

// maySkip are the tests that a run from scratch may skip: each is a measurement or a search run by hand, by an ORO_ switch, or the night's. Any other test that skips has asked nothing, a shell with no node or no
// Chrome on its path among the causes, and was counted as passed (reviewed-2026-12-25). PlantASkipPasses.
var maySkip = map[string]bool{
	"TestBook": true, "TestCases": true, "TestCorpus": true, "TestOutcomes": true, "TestSeeds": true,
	"TestRandomProgramsAtScale": true, "TestWriteRandomPrograms": true,
	"TestRhoDoubleWordPredicted": true, "TestRhoFactsAcrossThePasses": true, "TestWhatIsProvenIsTrue": true,
	"TestTheCompilesRaced": true, "TestWhoMayRunBeside": true, "TestTheLoadMemoChangesNoEmission": true,
	"TestReadsHelperA": true, "TestReadsHelperBuilt": true, "TestReadsHelperChild": true, "TestReadsHelperLists": true, // run by TestWhatATestReadsOfItsTargets, each in a process of its own
	"TestCompilesBesideEachOther": true, "TestWhatThrowsSaysSoOfAll": true, // planted.Nightly, where the merge changes none of what they ask of
	"TestReadsHelperOnce": true, "TestReadsHelperOpens": true, "TestReadsHelperWhole": true,
}

// PlantASkipPasses counts a skipped test as one that passed (TestASkipIsNoPass).
var PlantASkipPasses bool

// failedStep is the first step, by name, that failed, "" where none did.
func failedStep(results map[string]result) string {
	for _, n := range slices.Sorted(maps.Keys(results)) {
		if results[n].status == fail && !PlantAcceptBesideAFailure {
			return n
		}
	}
	return ""
}

// PlantAcceptBesideAFailure accepts whatever another step said (TestNothingIsAcceptedBesideAFailure).
var PlantAcceptBesideAFailure bool

// mayNotSkip says a test of a run from scratch was skipped that may not be.
func mayNotSkip(c *checker, k testKey, e testEvent) bool {
	return e.Action == "skip" && c.everything && !maySkip[k.test] && !PlantASkipPasses
}
