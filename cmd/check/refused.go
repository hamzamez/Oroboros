package main

import (
	"fmt"
	"sort"
	"strings"
)

// A PROGRAM OF THE EXAMPLES THAT HAS ALL ITS NAMES ON A TARGET COMPILES THERE, or is written down in gauntlet/check/refused.txt with why it does not. A program that came with a batch had no baseline, so its refusal was one more thing to
// review among hundreds: `text/expenses` was refused on Go by a later step of the batch it came with, and `win/secret` on the one target it is for, and neither was seen for a day (modular-2026-12-26). A line whose program compiles is refused too: the list says what is.

// notItsOwn are what a refusal says where the program is not the target's: a name the target has not, and what a target is not built for.
var notItsOwn = []string{"is not bound", "is not made into a program of this target's yet", "provides T M { … }", "there is no program here to build"}

// refusals compares the examples' refusals with the list. A test's texts are the arguments.
func refusals(outs []outcome, list string) error {
	listed, used := map[string]bool{}, map[string]bool{}
	for i, l := range strings.Split(list, "\n") {
		if l = strings.TrimSpace(l); l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		f := strings.Fields(l)
		if len(f) < 3 {
			return fmt.Errorf("gauntlet/check/refused.txt: line %d: a program, a target and why it is refused there", i+1)
		}
		listed[f[0]+" "+f[1]] = true
	}
	var bad []string
	for _, o := range outs {
		if o.Emitted || !strings.HasPrefix(o.Source, "examples/") || PlantNewRefusalUnseen {
			continue
		}
		text := strings.Join(o.Lines, "\n")
		own := true
		for _, s := range notItsOwn {
			own = own && !strings.Contains(text, s)
		}
		switch {
		case !own:
		case listed[o.key()]:
			used[o.key()] = true
		default:
			why := ""
			for _, l := range o.Lines {
				if strings.HasPrefix(l, "oro: ") {
					why = strings.TrimPrefix(l, "oro: ")
					break
				}
			}
			bad = append(bad, fmt.Sprintf("%s is refused, and has every name it asks for: %s", o.key(), why))
		}
	}
	for k := range listed {
		if !used[k] && !PlantNewRefusalUnseen {
			bad = append(bad, k+" is listed, and is not refused there, or not for a reason of its own")
		}
	}
	if len(bad) == 0 {
		return nil
	}
	sort.Strings(bad)
	return fmt.Errorf("%d example(s) not as gauntlet/check/refused.txt has them (mend the program or the compiler, or say there why): %s", len(bad), strings.Join(bad, "; "))
}

// PlantNewRefusalUnseen compares nothing, as before (TestANewProgramsRefusalIsSeen).
var PlantNewRefusalUnseen bool
