package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// switches are the registered switches that are no faults: each changes what a compile costs, never an answer or a verdict, so
// no failing test can witness one; a measurement reads it (witnesses-2026-12-10).
var switches = map[string]string{
	"PlantBodyKeyNoZone":       "the body memo keyed on every zone entry: only hits are lost (bodymemo.go)",
	"PlantDoubleUnspecialized": "the double word's general instance at constant digits too: the same answers, the code's size (expanddouble.go)",
	"PlantKernelWordsExpanded": "a sum, difference or product of two words as the theory's four-digit term: the same answers (jvmtheory §3)",
	"PlantInlineAll":           "every K(ℕ*) instance inlined, as before ADR 0101: a measurement's baseline (limbs.go)",
	"PlantDivisionByKernel":    "a quotient by a constant by the kernel's 2-by-1 division where it is emulated too: the same answers (expanddouble.go)",
	"PlantRelateNoMemo":        "the Omega test asked every time, its memo off: the same verdicts (presburger)",
	"PlantElemUnmemoized":      "a host alias searched for at every call: the same answers (ir/types.go)",
	"PlantPendingAllRoots":     "every pending condition's operands in the body memo's key: only hits are lost (bodymemo-2026-11-28)",
	"PlantNoStaticTables":      "a table of constants made where it is read, not static data: the same values, its code (ADR 0209)",
	"PlantSegmentCopyKept":     "each word's copy kept beside its pair at its store, made and never read: the same answers (segtab)",
}

// owed are the faults no test switches on yet, each with why (witnesses-2026-12-10's census): a witness lost (its named test
// passes with the fault on, most since step 5(e1)), deleted, or never named. Each is owed a witness or, where the fault only
// weakens and nothing tells it from its rule, the rule's deletion. The list only shrinks: a fault listed and switched on is
// stale, and a fault unswitched and not listed fails the census.
var owed = map[string]string{
	"PlantBoundaryClassFree":     "TestATableIsRepresentedPositionByPosition passes with it on: its witness lost",
	"PlantCStmtUUnconverted":     "TestAVoidCallsUnsignedArgumentIsConverted passes with it on: its witness lost",
	"PlantCStmtUnconverted":      "its witness TestAWindowRunsItsMessageLoop was deleted",
	"PlantCallCheckUnread":       "its witness TestAFitsCheckIsItsMeaning was deleted",
	"PlantCallbackCdecl":         "its witness TestACallbackIsAFunctionOfOurs was deleted",
	"PlantCallbackTableUnfixed":  "no witness named",
	"PlantClaimAliasUnresolved":  "TestAClaimOnARecordKeepsItsLabels passes with it on: its witness lost",
	"PlantClaimAtRunTime":        "TestAClaimAboveTheWordIsDecided passes with it on: its witness lost",
	"PlantClaimResultUndemanded": "TestACallbacksOptionIsItsHostsPoint passes with it on: its witness lost",
	"PlantClaimsFieldName":       "TestAClaimReadsARecordsField passes with it on: its witness lost",
	"PlantElementTop":            "TestATablesElementIsAWord passes with it on: its witness lost",
	"PlantFnRegionUnworded":      "TestATableACallbackReadsLivesToItsCall passes with it on: its witness lost",
	"PlantHandedOnUsed":          "its witness TestAKeptTableIsHandedOn was deleted",
	"PlantInPlaceNoLength":       "TestAWriteBorrowKeepsItsLength passes with it on: its witness lost",
	"PlantInsertUnbounded":       "TestAMapsCapacityIsAClaimOnLen passes with it on: its witness lost",
	"PlantKeptCallSink":          "TestAKeptParameterIsNoSink passes with it on: its witness lost",
	"PlantKeptNumeralAsTable":    "no witness named",
	"PlantLatentUnread":          "TestACallOfAnUnknownFunctionIsMade passes with it on: its witness lost",
	"PlantLemmaNoThreshold":      "TestAPowersClaimAboveTheWordIsDecided passes with it on: its witness lost",
	"PlantLentPure":              "no witness named",
	"PlantMapLengthNoUse":        "TestAMapsLengthIsReadWhereItIsWritten passes with it on: its witness lost",
	"PlantMapResultKept":         "no witness named",
	"PlantNeverIsTop":            "TestWhatFollowsALoopThatNeverExitsIsUnreachable passes with it on: its witness lost",
	"PlantNoLenBound":            "TestIntIsTheIntegersAtTheBoundary passes with it on: its witness lost",
	"PlantNumeralOnFixedLimbs":   "TestAKeptNumeralIsAnIntegerAtItsCallers passes with it on: its witness lost",
	"PlantObserverFault":         "no witness named",
	"PlantOneVersion":            "no witness named",
	"PlantPathSpelled":           "TestTwoPathsAreTwoSymbols passes with it on: its witness lost",
	"PlantPowBoundClipped":       "TestAPowerPastTheWordIsHeldInZ passes with it on: its witness lost",
	"PlantProjectionAsImport":    "its witness TestARecordIsAFunctionOnItsLabels was deleted",
	"PlantProvidesOwnNameOnly":   "its witness TestAGluedBasesProvidesServeItsMembers was deleted",
	"PlantRelevanceOff":          "TestAProvenAssertionCostsNothing passes with it on: its witness lost",
	"PlantResultEndsDropped":     "TestAClaimAboveTheWordIsDecided passes with it on: its witness lost",
	"PlantReuseSize":             "no witness named",
	"PlantScopeNoJoin":           "TestAScopesValueIsAJoinOfTheRung passes with it on: its witness lost",
	"PlantSegmentsOverlap":       "TestTwoSegmentsOfOneBuffer passes with it on: its witness lost",
	"PlantSetFnUnfolded":         "TestASetValuedFunctionIsUnfolded passes with it on: its witness lost",
	"PlantSetFnsUnimported":      "TestASetValuedFunctionIsUnfolded passes with it on: its witness lost",
	"PlantSigAliasUnresolved":    "its witness TestAWhereReadsAnImportedName was deleted",
	"PlantSignFault":             "TestASignedSumIsTheGroupCompletions passes with it on: its witness lost",
	"PlantSpecComputed":          "its witness TestASpecIsTheLogics was deleted",
	"PlantSpecInInvariant":       "TestAWindowProcedureReadsWhatItIsLent passes with it on: its witness lost",
	"PlantSrcUnguarded":          "TestADoubleBesideARoundedDecimalIsRefused passes with it on: its witness lost",
	"PlantStaticNumeralEscapes":  "TestAStaticNumeralIsNeverReleased passes with it on: its witness lost",
	"PlantStmtValueApart":        "TestAStatementsValueIsItsArgumentsRow passes with it on: its witness lost",
	"PlantStructCellArmsUnread":  "its witness TestAStructCellInAnArmKeepsItsLeaves was deleted",
	"PlantSumComponentWhole":     "TestAnEnsureNamesAComponent passes with it on: its witness lost",
	"PlantTableInvariant":        "its witness TestUTF was deleted",
	"PlantTablesUnwritten":       "TestATableACallMayWrite passes with it on: its witness lost",
	"PlantTermClosedCounted":     "TestACheckedFormIsATerm passes with it on: its witness lost",
	"PlantTheoryOrdersKept":      "TestTheTheorysOrdersAreS passes with it on: its witness lost",
	"PlantTryCommaReversed":      "its witness TestTryWithSeveralBindsIsNested was deleted",
	"PlantUConstantSupply":       "TestTheSignedReadingOfAnUnsignedWordCompiles passes with it on: its witness lost",
	"PlantUnitIsArgument":        "TestAHostStatementsUnit passes with it on: its witness lost",
	"PlantWidthAtKeptCall":       "no witness named",
	"PlantWidthConflictUnseen":   "no witness named",
}

// EVERY PLANTED FAULT IS SWITCHED ON BY A TEST (witnesses-2026-12-10): "every soundness rule gets a planted fault that fails
// before its witness is trusted", and 69 faults had lost every test that switched them on, most when step 5(e1) deleted the
// paths their tests flipped them on, with nothing to say so. So each fault the registries list (each package's plants_gen.go)
// is switched on somewhere in a test: assigned, its address taken, named through core.SetPlant or cmd/build's witnesses table;
// or it is a switch above. A census of text, not a proof that the switch is asserted on: the witnesses table's check and each
// test's own assertion are that.
func TestEveryPlantedFaultIsSwitchedOn(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	faults, seen := registered(t, root)
	var tests strings.Builder
	filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() && (info.Name() == ".git" || info.Name() == ".check" || info.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if strings.HasSuffix(p, "_test.go") && filepath.Base(p) != "plantcensus_test.go" {
			if b, err := os.ReadFile(p); err == nil {
				// a comment is no switch: a fault named in one is witnessed by nothing (ir/fitterm_test.go's
				// `PlantCallCheckUnread,` in a comment counted as one, the census's first undercount)
				for _, line := range strings.Split(string(b), "\n") {
					if i := strings.Index(line, "//"); i >= 0 {
						line = line[:i]
					}
					tests.WriteString(line)
					tests.WriteByte('\n')
				}
			}
		}
		return nil
	})
	text := tests.String()
	var unswitched []string
	for _, f := range faults {
		if _, ok := switches[f]; ok {
			continue
		}
		on := regexp.MustCompile(`\b` + f + `\s*=\s*true|&([a-z]+\.)?` + f + `\b|[."]` + f + `"|\b` + f + `\s*,\s*[a-zA-Z]*\.?Plant|\b` + f + `\s*=\s*(true|!|func|")`)
		if !on.MatchString(text) {
			unswitched = append(unswitched, f)
		}
	}
	sort.Strings(unswitched)
	off := map[string]bool{}
	for _, f := range unswitched {
		off[f] = true
		if _, ok := owed[f]; !ok {
			t.Errorf("%s is registered and no test switches it on: its check is shown able to fail by nothing", f)
		}
	}
	for f := range owed {
		if !off[f] {
			t.Errorf("%s is listed as owed and a test switches it on now: take it off the list", f)
		}
	}
	for s := range switches {
		if !seen[s] {
			t.Errorf("%s is listed as a switch and no registry has it", s)
		}
	}
}

// registered are the faults the registries list (each package's plants_gen.go), in order, and as a set.
func registered(t *testing.T, root string) ([]string, map[string]bool) {
	t.Helper()
	reg := regexp.MustCompile(`"(Plant[A-Za-z0-9]+)"`)
	var faults []string
	seen := map[string]bool{}
	for _, pkg := range []string{"core", "emit", "eval", "ir", "presburger"} {
		b, err := os.ReadFile(filepath.Join(root, pkg, "plants_gen.go"))
		if err != nil {
			t.Fatalf("%s's registry: %v", pkg, err)
		}
		for _, m := range reg.FindAllStringSubmatch(string(b), -1) {
			if !seen[m[1]] {
				seen[m[1]] = true
				faults = append(faults, m[1])
			}
		}
	}
	if len(faults) < 100 {
		t.Fatalf("the registries list %d faults: the census reads nothing", len(faults))
	}
	return faults, seen
}

// EVERY PLANTED FAULT IS READ BY THE COMPILER (witnesses-2026-12-10). A compile is a function C_F of the faults F switched on,
// and a test witnesses f when it passes against C_∅ and fails against C_{f}; a fault no shipping code reads leaves
// C_{f} = C_∅, so nothing can witness it, and a test that switches it on and asserts a failure passes by some other cause.
// Seventeen of core's were so since the old reducer's deletion, their tests flipping them still, and the census above
// counted them switched on. So each registered fault is named outside a comment in a Go file that is no test, no registry,
// and not its own declaration.
func TestEveryPlantedFaultIsRead(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	faults, _ := registered(t, root)
	decl := regexp.MustCompile(`^\s*(var\s+)?Plant[A-Za-z0-9]+(\s*,\s*Plant[A-Za-z0-9]+)*\s+bool\s*(=\s*(false|true))?\s*$`)
	var src strings.Builder
	filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() && (info.Name() == ".git" || info.Name() == ".check" || info.Name() == "node_modules" || info.Name() == "testdata") {
			return filepath.SkipDir
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") || filepath.Base(p) == "plants_gen.go" {
			return nil
		}
		if b, err := os.ReadFile(p); err == nil {
			for _, line := range strings.Split(string(b), "\n") {
				if i := strings.Index(line, "//"); i >= 0 {
					line = line[:i]
				}
				if decl.MatchString(line) {
					continue
				}
				src.WriteString(line)
				src.WriteByte('\n')
			}
		}
		return nil
	})
	text := src.String()
	for _, f := range faults {
		if !regexp.MustCompile(`\b` + f + `\b`).MatchString(text) {
			t.Errorf("%s is registered and read by no shipping code: switched on, the compiler is the same function, and no test can witness it", f)
		}
	}
}
