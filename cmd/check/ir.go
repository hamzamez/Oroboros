package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/ir/java"
	"github.com/hamzamez/oroboros/ir/js"
	"github.com/hamzamez/oroboros/ir/judge"
	"github.com/hamzamez/oroboros/ir/llvm"
)

// THE IR STEP (docs/spec/ir.md §11, ADR 0032).
//
// The emission sweep runs gen with -ir, so every program that emits is also
// lowered to the IR, verified (W1–W10) and printed canonically, into .check/ir.
// This step reads what the sweep wrote and checks three properties:
//
//   - TOTALITY: every program that emitted code has an IR. A lowering or a
//     verification that fails is a .err file, named here with its reason.
//   - ONLY WHAT EMITTED: no program that was refused has an IR, because L runs
//     on what a backend receives.
//   - THE PRINTING IS CANONICAL: read ∘ print is the identity on the text, so
//     print ∘ read ∘ print = print for every file.
//   - EVERY PRINTER FACTORS THROUGH THE TEXT (ADR 0038, spec §10.4): the file is
//     the IR_P the printer read, and printing what the reader makes of it, with
//     the target's declarations and nothing else, writes the emitted file byte
//     for byte. emit_T = printer_T ∘ read ∘ print on every program, so the text
//     is the whole interface ADR 0006 promised, and a printer that read anything
//     the text does not carry would fail here.
//
// It needs the sweep and runs after it. It records no baseline of its own: the
// emission baseline is the text's, through this law.

func irDir(work string) string { return filepath.Join(work, "ir") }

func irName(source, target string) string { return emittedName(source, target) + ".ir" }

// claimsDir holds each compile's proven functions, IR_A as the prover hands them over (gen -claims): what the eval step
// runs, the compile done once (readers-2026-12-10).
func claimsDir(work string) string { return filepath.Join(work, "claims") }

func (c *checker) ir() result {
	if !c.emissionRan {
		return result{status: skip, detail: "needs the emission sweep"}
	}
	// WHAT THIS STEP READ IS GIVEN BACK AT ITS END, with its claim: the check waits for its tests from here and collects nothing by itself, so it held
	// 2 GB that no claim counted, and the cap was reached (stdmerge-2026-12-22)
	defer debug.FreeOSMemory()
	defer debug.SetMemoryLimit(debug.SetMemoryLimit(irLimit))
	dir := irDir(c.work)
	var missing, stray, failed, drift, unfactored []string
	targets := map[string]*emit.Target{}
	lowered, funcs, stmts, empty := 0, 0, 0, 0
	var judged judge.Report
	var denied []string
	owed := 0
	memo := c.newItemMemo("ir", c.memoized() && !c.timing)
	for _, o := range c.emitted {
		file := filepath.Join(dir, irName(o.Source, o.Target))
		_, errIR := os.Stat(file)
		errText, errErr := os.ReadFile(file + ".err")
		switch {
		case o.Emitted && errErr == nil:
			failed = append(failed, fmt.Sprintf("%s %s: %s", o.Source, o.Target, firstLines(string(errText), 3)))
		case o.Emitted && errIR != nil:
			missing = append(missing, o.Source+" "+o.Target)
		case !o.Emitted && (errIR == nil || errErr == nil):
			stray = append(stray, o.Source+" "+o.Target)
		case o.Emitted:
			text, err := os.ReadFile(file)
			if err != nil {
				failed = append(failed, fmt.Sprintf("%s %s: %v", o.Source, o.Target, err))
				continue
			}
			emittedText, _ := os.ReadFile(filepath.Join(c.work, "emitted", emittedName(o.Source, o.Target)))
			k := memo.key(o.Target, string(text), string(emittedText))
			var r irItem
			if memo.recall(k, &r) {
				lowered++
				judged.Said, judged.By, judged.Related = judged.Said+r.Said, judged.By+r.By, judged.Related+r.Related
				owed += r.Owed
				denied = append(denied, r.Denied...)
				funcs, stmts = funcs+r.Funcs, stmts+r.Stmts
				if r.Funcs == 0 {
					empty++
				}
				continue
			}
			p, err := ir.Read(string(text))
			if err != nil {
				failed = append(failed, fmt.Sprintf("%s %s: the reader refuses the printer's text: %v", o.Source, o.Target, err))
				continue
			}
			if again := ir.Print(p); again != string(text) {
				drift = append(drift, o.Source+" "+o.Target)
				continue
			}
			want, err := os.ReadFile(filepath.Join(c.work, "emitted", emittedName(o.Source, o.Target)))
			if err != nil {
				failed = append(failed, fmt.Sprintf("%s %s: %v", o.Source, o.Target, err))
				continue
			}
			got, seen, err := printText(targets, o.Source, o.Target, p)
			if err != nil {
				unfactored = append(unfactored, fmt.Sprintf("%s %s: %s", o.Source, o.Target, firstLines(err.Error(), 2)))
				continue
			}
			if got != string(want) {
				unfactored = append(unfactored, o.Source+" "+o.Target+": the printer writes a different file from the text")
				continue
			}
			lowered++
			judged.Said, judged.By, judged.Related = judged.Said+seen.Said, judged.By+seen.By, judged.Related+seen.Related
			owed += len(seen.Owed)
			item := irItem{Said: seen.Said, By: seen.By, Related: seen.Related, Owed: len(seen.Owed), Funcs: len(p.Funcs)}
			for _, w := range seen.Wrong {
				denied = append(denied, o.Source+" "+o.Target+" "+w.String())
				item.Denied = append(item.Denied, o.Source+" "+o.Target+" "+w.String())
			}
			funcs += len(p.Funcs)
			if len(p.Funcs) == 0 {
				empty++
			}
			for _, f := range p.Funcs {
				f.Walk(func(r *ir.Region) { stmts += len(r.Stmts); item.Stmts += len(r.Stmts) })
			}
			memo.store(k, item)
		}
	}
	// A program with no export and no top-level term emits no function at all:
	// the differential cases' `run` is compiled by their own runner. The sweep's
	// scope, named rather than counted as coverage (CLAUDE.md: "the emission
	// sweep compiles EXPORTS").
	memo.trim()
	summary := fmt.Sprintf("%d of %d emitted programs lowered and verified (%d of them emit no function): %d functions, %d operations; round trip exact; every printer reproduces its file from the text",
		lowered, countEmittedN(c.emitted), empty, funcs, stmts)
	summary += fmt.Sprintf("; of %d ranges %d given by their own statement, %d by how values are to each other, %d owed a reason", judged.Said, judged.By, judged.Related, owed)
	var bad []string
	if owed > mostOwed {
		bad = append(bad, fmt.Sprintf("%d ranges are said with no reason in the text, and there were %d (mostOwed): the text is to say why, or the range is not so", owed, mostOwed))
	}
	for _, g := range []struct {
		what string
		list []string
	}{
		{"lowering or verification failed", failed},
		{"emitted but no IR was written", missing},
		{"refused but an IR was written", stray},
		{"print ∘ read ∘ print ≠ print", drift},
		{"the printer does not factor through the text", unfactored},
		{"a range its own statement denies (ir/judge)", denied},
	} {
		if len(g.list) == 0 {
			continue
		}
		sort.Strings(g.list)
		bad = append(bad, fmt.Sprintf("%d %s:", len(g.list), g.what))
		for i, l := range g.list {
			if i == 10 {
				bad = append(bad, fmt.Sprintf("  … and %d more", len(g.list)-10))
				break
			}
			bad = append(bad, "  "+l)
		}
	}
	if len(bad) > 0 {
		for _, l := range bad {
			fmt.Println("   " + l)
		}
		return result{status: fail, detail: summary}
	}
	return result{status: pass, detail: summary}
}

// mostOwed is how many ranges the corpus's texts say that no statement of them gives (ir/judge). It only falls, as the text comes to say the reason (carried-research step 6),
// and a program joining the corpus brings its own: examples/json/peg.oro (grammar.oro then) 7 of 9 a loop-carried count's lower bound on each target (jsongrammar-2026-12-17);
// examples/codec/base32law.oro 263 on the browser, as base64law.oro brings 52 there, and lib/base32 9 (storechain-2026-12-21); totp and sig 7
// (totp-2026-12-21); weblog and request 126 on Go, a day's instants a host gives and a status under two guards, where the rest lost 37 (strorder-2026-12-23);
// the case parts 2 on each target, lo + (m + 1) of a search by halves, below the end by a relation between the two (arms-2026-12-23).
// 1827: payload-parts' `len(t)` in the arm of its table's tag, once a target: another arm leaves the slot empty, and the text says nothing of a tag and its slot (consargs-2026-12-23).
// 1855: the library's second round brings 30 on Go, a counter below 2^63 by how often its loop runs, a host's answer by its `ensure`, a callback's variable by its declaration, and the
// case parts' ways home 14 on its four targets, where the rest lost 16 (golib2-2026-12-23).
// 1873: examples/image/topng.oro's 18, the lower bound of a number read digit by digit, as peg.oro's: each digit is tested in the guard and read again in the sum (handshake-2026-12-23).
// 1887: examples/native/report-win.oro brings 23, 15 of them on windows, `double.decimal`'s products of two words, whose ends the text gives apart; the entries of static data are
// read at their index since, 62 fewer (f64text-2026-12-23).
// 1898: teams 9 and sums 4 on Go, a callback's variables by its claim, a row's place by i*size + k < len, which is between values, and what a map holds by its set (golib3-tools-2026-12-23).
// 1938: the browser's pages, chart 12, mandel 9, tone 8, filter 7, hash 5, a number the host's `safe` decodes and its products, a digest's half bytes; servrpc 1 (hostdouble-2026-12-24).
// 2076: Windows' 36 programs (examples/win) bring 138 on their target: `os/host.argv`'s lengths 3 in most, a number's digits as they are rendered, a counter below 2^63 by how often its loop runs, and the
// lengths a function of Windows writes into its cell; none is a range that does not hold (wintwo-2026-12-24).
// 4137: the five programs of examples/processes bring 2,051 (2,056 as counted outside the check), some 685 on each of three targets: the scheduler's own positions, i*size + k in the memory of its messages and its processes, which the pass that
// makes it writes as exact by how it is built (spec/processes.md §7) and whose loops' variables have no range in the text; the other programs of the batch bring 10. What would say it is owed (not-built.md, processes-scheduler).
// 4244: examples/map/window.oro 20, the range of a map's values, which the text does not say; the rest the scheduler's positions again, in examples/processes/primes.oro, less what the program
// that uses `remove` lost (remove-2026-12-24, processes-itself-2026-12-24).
// 4411: examples/page/reflex.oro's 159, the scheduler's positions on the page as every program of processes has them; examples/processes/late.oro 12 more, a message's time beside its place, where windows lost 1;
// parts 5, mandel 4, patient 1; teams 6 fewer, `rand.Shuffle` saying its places are below n (outside-2026-12-24, later-2026-12-24).
// 4459: fourteen programs join, twelve of them Windows' with 47 (`os/host.argv`'s lengths 3 in most, as those before), examples/os/orders.oro 1; the rest as it was (lentword-2026-12-24).
// 4460: examples/processes/total.oro on windows, the length of a line read again where the line is given back, 1 or more by the test of it above (shares-2026-12-25).
// 4477: examples/big/popcount.oro 15 on windows, its powers made by the program since a constant of more than 2^18 bits is no longer folded, and six programs whose text grows in place 2 each there, the lengths
// `text-add` writes with `or` over a count (digits-2026-12-25, concat-2026-12-25).
// 7940: 84 programs of the library's first modules (2026-12-26). examples/processes/tickets.oro brings 3241 of them, 27 processes in one function: the words a scheduler adds and multiplies to
// find a place, each known to be in its word and by no statement of the text; the rest are parsers' and containers' places. What was proven of a value a process keeps is said since the same day (ir/schedule.go, believes), 275 fewer.
// 8446: twenty programs join with 473, examples/num/balance.oro 115 of them on windows, a reader's and a printer's places, period.oro 40 on a target and infer.oro 29 or fewer; the rest are thirty programs of
// Windows' whose blocks are read through `held` (reread-2026-12-26).
// 8594: ten programs join, examples/net/pages.oro with 75 on two targets, examples/page/links.oro 26, six of Windows' the rest of 122; and examples/types/infer.oro on windows was not read back before and has its 21; five are not found, the programs looked at owing what they did (the batch's changed ones).
// 8597: 120 programs of batch5 say other ranges than they did, and the sum is three more. `expenses` holds its amounts as numerals of any size, whose products and quotients owe 29 more on Windows; six programs are new; `mirror`, `who`, `java`, `gather` and twenty-four others owe fewer.
// 8602: examples/win/lnk.oro brings 4 on windows and schedule.oro 1, `os/host.argv`'s lengths and a number's digits as they are rendered, as those before (handles-2026-12-27).
// 8606: examples/win/outline.oro brings 4 on windows, a number's digits as they are rendered and the lengths a text grown in place writes with `or`, as those before (hkinds-2026-12-27).
// 8748: examples/text/alarms.oro brings 124 on its four targets, a reader's places as peg.oro's; the three programs of certificates 15 on windows, `os/host.argv`'s lengths and a number's digits; 3 of the changed ones
// (places-2026-12-27, grammar2-2026-12-27, winthirteen-2026-12-27).
// 9308: examples/num/lights.oro brings 182 on its four targets and examples/graph/hills.oro 20, products and quotients under a modulus and a table's places; and
// Windows' programs of 300 statements or more hold each body once, where period.oro owes 58 more, expenses 24, signer 16 and seventy others a few each: a body's own text says less of what its callers' was read
// off, the length it is given and a number's digits (closedwin-2026-12-27).
// 9331: examples/win/dated.oro brings 16 on windows and amounts.oro 6, `os/host.argv`'s lengths, a day's number by the host's fields and a text grown in place, as those before; one more is not found (winfifteen-2026-12-27).
// 9997: a table that a loop fills whole holds only what was stored in it, and its text does not say so: 18 on each of Windows' programs that write a number's digits, 52 of base32law on each target, 72 of
// anagram on java, 20 of words; examples/num/unitless.oro brings 177, graph/ladder.oro 32 and json/fleet.oro 18 (wholefill-2026-12-29).
const mostOwed = 9997

func countEmittedN(outs []outcome) int {
	n := 0
	for _, o := range outs {
		if o.Emitted {
			n++
		}
	}
	return n
}

func firstLines(s string, n int) string {
	ls := strings.Split(strings.TrimSpace(s), "\n")
	if len(ls) > n {
		ls = append(ls[:n], "…")
	}
	return strings.Join(ls, " | ")
}

// printText prints a program read from its IR_P text with its target's printer,
// and wraps it as gen does. The target is loaded as gen loads it, once per
// layer set; the printer is handed the reader's program and nothing else.
func printText(targets map[string]*emit.Target, source, target string, p *ir.Program) (string, judge.Report, error) {
	if p.Stage != ir.StageP {
		return "", judge.Report{}, fmt.Errorf("the file is stage %s; a printer reads only P", p.Stage)
	}
	layers, err := emit.SearchPath(source, "targets")
	if err != nil {
		return "", judge.Report{}, err
	}
	libs := []string{filepath.Dir(source), "lib"}
	key := target + "|" + strings.Join(layers, "|") + "|" + strings.Join(libs, "|") + "|" + emit.PartKey(source, target, layers, libs)
	tg := targets[key]
	if tg == nil {
		if tg, _, err = emit.LoadTargetFor(false, source, target, layers, libs); err != nil {
			return "", judge.Report{}, err
		}
		targets[key] = tg
	}
	backend, err := tg.ResolveBackend()
	if err != nil {
		return "", judge.Report{}, err
	}
	// An instance is named by its declaration and its sets, so the text's name
	// is all the printer needs to rebuild it (spec/typevalues.md §5, ADR 0038).
	if err := tg.Instances(p.Calls()); err != nil {
		return "", judge.Report{}, err
	}
	// A PROGRAM FUNCTION IS IN THE TEXT (ADR 0101): registered from its own
	// signature before any call to it is verified or printed.
	ir.RegisterProgram(tg, p)
	if err := ir.Verify(tg, p); err != nil {
		return "", judge.Report{}, err
	}
	if v := leftUntyped(p, backend); v != "" {
		return "", judge.Report{}, fmt.Errorf("%s has no type, which a typed host always gives", v)
	}
	// THE TEXT'S RANGES, READ BY ONE WHO BELIEVES NONE (ir/judge, carried-research step 6): each asked of its own statement
	seen := judge.Read(p, judge.HostOf(tg))
	tg.PrintAnew()
	// the unit gen printed the sweep's files under, which names none (emit.GoUnit)
	tg.Printed().GoUnit = emit.GoUnitOf("")
	funcs := map[string]string{}
	for _, f := range p.Funcs {
		var code string
		switch backend {
		case "js":
			code, err = js.Func(tg, f)
		case "java":
			code, err = java.Func(tg, f)
		case "llvm":
			code, err = llvm.Func(tg, f)
		case "go":
			code, err = golang.Func(tg, f)
		default:
			return "", judge.Report{}, fmt.Errorf("no printer for backend %q", backend)
		}
		if err != nil {
			return "", judge.Report{}, err
		}
		funcs[f.Name] = code
	}
	switch backend {
	case "js":
		return tg.Printed().JSFile(funcs), seen, nil
	case "java":
		return tg.Printed().JavaFile(strings.TrimSuffix(emittedName(source, target), ".java"), funcs), seen, nil
	case "llvm":
		// the functions the text marks internal stay so, as the file has them (the evaluator's callees)
		inner := map[string]bool{}
		for _, f := range p.Funcs {
			if f.Internal {
				inner[f.Name] = true
			}
		}
		return llvm.FileOf(tg, funcs, "", inner), seen, nil
	}
	return tg.Printed().File("gauntlet", funcs), seen, nil
}

// irItem is what the ir step found of one program, kept by its item memo: its ranges by their reasons, its functions and operations.
type irItem struct {
	Said, By, Related, Owed, Funcs, Stmts int
	Denied                                []string
}

// leftUntyped names a value of type `any` in a program of a host with static types: there no equation reached it. Where the host has none (the browser's) it is the faithful type.
func leftUntyped(p *ir.Program, backend string) string {
	if backend != "go" && backend != "java" {
		return ""
	}
	for _, f := range p.Funcs {
		for v, ty := range f.Types {
			if ty == "any" {
				return fmt.Sprintf("%s's %%%d", f.Name, v)
			}
		}
	}
	return ""
}
