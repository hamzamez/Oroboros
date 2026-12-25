package main

import (
	"fmt"
	"os/exec"
	"strings"
	"sync"
)

// THE TREE'S OWN RULES ARE ASKED FIRST (checkmemory-2026-12-25). A few tests read the sources and nothing else: whether each planted fault is switched on by a test and asks whether it is due, whether a test marked to run beside others sets nothing,
// whether a changed word is in the inventory. They take seconds, and what fails them is a line forgotten; run among the others they said so after an hour and a half, twice in one night, and the mend was a run more. Now a tree that breaks one is told
// before anything else starts, and nothing else does.
var rules = map[string][]string{
	"./planted/": {"."},
	"./cmd/check/": {"TestNoVerdictReadsProse", "TestEveryPlantedFaultIsRead", "TestEveryPlantedFaultIsSwitchedOn", "TestEveryCommentReadIsADirective", "TestEveryTestedPackageIsChecked", "TestEveryTestThatBuildsIsAcceptances",
		"TestAHistoryInClaudeMdIsSeen", "TestEveryStepSaysItsMemory", "TestTheWitnessesAreTheTestsThatPlant"},
	"./ir/":   {"TestEveryPlantIsRegistered"},
	"./eval/": {"TestEveryEvalPlantIsRegistered"},
	"./emit/": {"TestTheInventoryIsTheWordsTheCompilerKnows"},
	ledgers: {"TestPublishedCountsAreTheCounts", "TestEveryHandModuleIsListed", "TestWin32sDraftsAreTheirEvidences", "TestTheSurveysModelCallsWhatTheTargetDeclares",
		"TestEveryCallbackMarkerIsItsHostsSentence"},
}

// ledgers are the declarations' own package, whose rules take most of a minute together and are not asked again in the tooling step. TestEverySharedTypeIsItsHostsSentence, minutes by itself, is asked there.
const ledgers = "./gauntlet/stdlib/"

// quickSteps are asked before the rest too, each half a minute at the most: what fails them is a file to format or to write again, and it was said beside an hour of tests.
var quickSteps = map[string]bool{"vet": true, "endings": true, "gauntlet": true}

// brokenRules is what the rules say of the tree at root, "" where it keeps them all.
func brokenRules(root string) string {
	var mu sync.Mutex
	var wg sync.WaitGroup
	var out []string
	for pkg, tests := range rules {
		wg.Add(1)
		go func() {
			defer wg.Done()
			run := "."
			if tests[0] != "." {
				run = "^(" + strings.Join(tests, "|") + ")$"
			}
			cmd := exec.Command("go", "test", "-count=1", "-timeout", "5m", "-run", run, pkg)
			cmd.Dir = root
			if b, err := cmd.CombinedOutput(); err != nil {
				mu.Lock()
				out = append(out, fmt.Sprintf("%s: %v\n%s", pkg, err, tail(failedLines(string(b)), 40)))
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return strings.Join(out, "\n")
}
