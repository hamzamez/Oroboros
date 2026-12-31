//go:build windows

// The library beside its hand-written equals: every form is a program that takes a size and how many times, and prints one number.
//
//	go run -C gauntlet/library/harness .                 build all, check all, time all, about a quarter of an hour
//	go run -C gauntlet/library/harness . -smoke          build and check all at small sizes, time nothing
//	go run -C gauntlet/library/harness . -rough          and time one short round, which is no result
//	go run -C gauntlet/library/harness . -only=heap,csv  those alone
//	go run -C gauntlet/library/harness . -plant=heap     the Go and the C of heap by hand answer wrongly, and it must stop and say so
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// A bench is one module's program: its size when timed and when only checked, and whether Go's own library has the same.
type bench struct {
	name, module string
	size, small  int
	std          string // what of Go's library hand/NAME-std calls, "" where there is none
}

// A size is large enough that the processor cannot learn a round's branches from the round before, which had the same input: fenwick of 3,000 took 16 or 34 µs a round, the
// same instructions, by where the code landed, and of 100,000 always the same. heap of 1,000 and texts of 1,000 did likewise (leavingnext-2026-12-31).
var benches = []bench{
	{"heap", "heap", 10000, 50, "container/heap"},
	{"keyed", "next/keyed", 10000, 50, ""},
	{"ring", "next/ring", 1000, 50, ""},
	{"fenwick", "next/fenwick", 100000, 50, ""},
	{"union", "next/union", 100000, 50, ""},
	{"relation", "relation", 10000, 50, "slices.Sort, another algorithm"},
	{"reach", "reach", 100000, 50, ""},
	{"fold", "fold", 100000, 50, ""},
	{"sequence", "sequence", 10000, 50, "append"},
	{"matrix", "matrix", 64, 7, ""},
	{"hex", "hex", 100000, 51, "encoding/hex"},
	{"csv", "next/csv", 2000, 5, "encoding/csv, a text a field"},
	{"format", "format", 1000, 50, "strconv and fmt"},
	{"texts", "text", 10000, 50, "strings, every alphabet"},
	{"letters", "chars", 100000, 50, ""},
	{"random", "next/random", 10000, 50, ""},
	{"sorting", "sort", 10000, 50, "slices.SortStableFunc, another algorithm"},
	{"parsing", "grammar", 200, 5, ""},
	{"gcd", "int", 1000, 50, ""},
	{"calendar", "calendar", 1000, 50, "time"},
	{"split", "split", 10000, 50, "strings.Split and Join, no law asked"},
	{"utf16", "utf16", 10000, 50, "unicode/utf16"},
	{"ways", "ways", 128, 7, ""},
}

// The forms of a bench, in the order of the table. Each target's is held to the one by hand beside it.
const (
	goHand = iota
	goLib
	goStd
	cHand
	winLib
	forms
)

var formNames = [forms]string{"Go by hand", "the library on Go", "Go's library", "C by hand", "the library on Windows"}
var handOf = [forms]int{goHand, goHand, goHand, cHand, cHand}

const (
	startUp = 0.05 // how much of a run may be its start
	longest = 2000 * time.Millisecond
	apart   = 1.15 // no difference under it is called one
	limit   = time.Minute
)

// least is how long the fastest form of a bench runs, at least.
var least = 300 * time.Millisecond

var (
	work   = flag.String("work", filepath.Join(os.TempDir(), "oro-library"), "where the programs are built")
	only   = flag.String("only", "", "the benches to run, NAME,NAME")
	rounds = flag.Int("rounds", 11, "how many rounds, 9 at least")
	smoke  = flag.Bool("smoke", false, "build and check, and time nothing")
	rough  = flag.Bool("rough", false, "one short round, to see that all is well: no result")
	built  = flag.Bool("built", false, "take the programs that a run before this one built")
	plant  = flag.String("plant", "", "the bench whose forms by hand are to answer wrongly")
	into   = flag.String("into", "", "a Markdown file whose lines between <!-- numbers --> and <!-- /numbers --> the table replaces")
)

func main() {
	if os.Getenv(calibrating) != "" {
		calibration()
		return
	}
	flag.Parse()
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "FAILED:", err)
		os.Exit(1)
	}
}

func run() error {
	if *rough {
		*rounds, least = 1, 30*time.Millisecond
	} else if *rounds < 9 {
		return fmt.Errorf("%d rounds: 9 at least", *rounds)
	}
	todo := benches
	if *only != "" {
		todo = nil
		for _, name := range strings.Split(*only, ",") {
			i := slices.IndexFunc(benches, func(b bench) bool { return b.name == name })
			if i < 0 {
				return fmt.Errorf("no bench %q", name)
			}
			todo = append(todo, benches[i])
		}
	}
	root, err := filepath.Abs("../../..")
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(root, "lib", "next")); err != nil {
		return fmt.Errorf("run it in gauntlet/library/harness, or with go run -C gauntlet/library/harness: %v", err)
	}
	if err := os.MkdirAll(*work, 0o755); err != nil {
		return err
	}
	begun := time.Now()
	if !*built {
		if err := buildAll(root, todo); err != nil {
			return err
		}
		fmt.Printf("built in %.0f s\n", time.Since(begun).Seconds())
	}
	for _, b := range todo {
		for _, times := range []int{1, 7} {
			if _, err := agreed(b, b.small, times); err != nil {
				return err
			}
		}
	}
	fmt.Printf("%d programs answer alike at small sizes\n", len(todo))
	if *smoke {
		return nil
	}

	// from here on this process and all it starts are on one P-core
	cpu, err := pin()
	if err != nil {
		return err
	}
	perMs := cyclesPerMs()
	reference, err := readReference(root)
	if err != nil {
		return err
	}
	before, err := calibrate(perMs)
	if err != nil {
		return err
	}
	fmt.Printf("processor %d; the calibration took %.0f ms, its reference is %.0f\n", cpu, before, reference)
	var rows []row
	for _, b := range todo {
		r, err := timed(b, perMs)
		if err != nil {
			return err
		}
		rows = append(rows, r)
		fmt.Println(r.markdown())
	}
	after, err := calibrate(perMs)
	if err != nil {
		return err
	}
	text := report(rows, cpu, before, after, reference, time.Since(begun))
	fmt.Println("\n" + text)
	if err := os.WriteFile(filepath.Join(*work, "table.md"), []byte(text), 0o644); err != nil {
		return err
	}
	if *into != "" {
		return replaceNumbers(*into, text)
	}
	return nil
}

// --- the programs ----------------------------------------------------------------------------------------------------

func exe(b bench, form int) string {
	return filepath.Join(*work, fmt.Sprintf("%s-%s.exe", b.name, [forms]string{"go-hand", "go-lib", "go-std", "c-hand", "win-lib"}[form]))
}

func has(b bench, form int) bool { return form != goStd || b.std != "" }

func buildAll(root string, todo []bench) error {
	oro := filepath.Join(*work, "oro.exe")
	if err := command(root, "go", "build", "-tags", "tree", "-o", oro, "./cmd/oro"); err != nil {
		return err
	}
	clang := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "LLVM", "bin", "clang.exe")
	if _, err := os.Stat(clang); err != nil {
		clang = "clang"
	}
	for _, b := range todo {
		at := time.Now()
		link, define := "", "-UPLANTED"
		if b.name == *plant {
			link, define = "-X library/hand/bench.planted=1", "-DPLANTED"
		}
		source := "gauntlet/library/oro/" + b.name + ".oro"
		steps := [][]string{
			{oro, "build", "-root=.", "-target=go", "-o=" + exe(b, goLib), source},
			{oro, "build", "-root=.", "-target=windows", "-o=" + exe(b, winLib), source},
			// at the flags the target's own build gives its LLVM IR (emit/target.go)
			{clang, "--target=x86_64-pc-windows-msvc", "-O2", "-std=c17", "-D_CRT_SECURE_NO_WARNINGS", define, "-o", exe(b, cHand), "gauntlet/library/harness/hand/c/" + b.name + ".c"},
		}
		for _, s := range steps {
			if err := command(root, s...); err != nil {
				return err
			}
		}
		hand := [][2]string{{exe(b, goHand), "./hand/" + b.name}}
		if b.std != "" {
			hand = append(hand, [2]string{exe(b, goStd), "./hand/" + b.name + "-std"})
		}
		for _, h := range hand {
			if err := command(filepath.Join(root, "gauntlet", "library", "harness"), "go", "build", "-ldflags="+link, "-o", h[0], h[1]); err != nil {
				return err
			}
		}
		fmt.Printf("%s built, %.0f s\n", b.name, time.Since(at).Seconds())
	}
	return nil
}

func command(dir string, args ...string) error {
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Minute)
	defer stop()
	c := exec.CommandContext(ctx, args[0], args[1:]...)
	c.Dir = dir
	if out, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return nil
}

// --- one run ---------------------------------------------------------------------------------------------------------

// ran is one run of a form: what it printed, and the cycles the system charged to it.
func ran(b bench, form, size, times int) (answer string, cycles uint64, err error) {
	ctx, stop := context.WithTimeout(context.Background(), limit)
	defer stop()
	c := exec.CommandContext(ctx, exe(b, form), strconv.Itoa(size), strconv.Itoa(times))
	var out, bad bytes.Buffer
	c.Stdout, c.Stderr = &out, &bad
	if err := c.Start(); err != nil {
		return "", 0, err
	}
	h, err := opened(c.Process.Pid)
	if err != nil {
		return "", 0, err
	}
	defer h.close()
	err = c.Wait()
	answer = strings.TrimSpace(out.String())
	if err == nil {
		_, err = strconv.ParseInt(answer, 10, 64)
	}
	if err != nil {
		return "", 0, fmt.Errorf("%s, %s, of size %d, %d times: %v\n%s%s", b.name, formNames[form], size, times, err, out.String(), bad.String())
	}
	cycles, err = h.cycles()
	return answer, cycles, err
}

// agreed runs every form once and fails where two answer differently: whichever is wrong, nothing of them is timed.
func agreed(b bench, size, times int) (cycles [forms]uint64, err error) {
	var said [forms]string
	same := true
	for f := range forms {
		if !has(b, f) {
			continue
		}
		if said[f], cycles[f], err = ran(b, f, size, times); err != nil {
			return cycles, err
		}
		same = same && said[f] == said[goHand]
	}
	if same {
		return cycles, nil
	}
	text := fmt.Sprintf("%s of size %d, %d times: THE FORMS ANSWER DIFFERENTLY", b.name, size, times)
	for f := range forms {
		if has(b, f) {
			text += fmt.Sprintf("\n  %-24s %s", formNames[f], said[f])
		}
	}
	return cycles, fmt.Errorf("%s", text)
}

// --- the timing ------------------------------------------------------------------------------------------------------

// A row is a bench's times, milliseconds, start-up taken off.
type row struct {
	b      bench
	times  int
	least  [forms]float64
	median [forms]float64
	ratio  [forms]float64 // of the leasts, to the form by hand
	middle [forms]float64 // the median of the rounds' own ratios
	start  float64        // the greatest share of a run that its start is
	slow   bool           // some form ran for longer than the machine stays the same
}

func timed(b bench, perMs float64) (row, error) {
	r := row{b: b}
	ms := func(c uint64) float64 { return float64(c) / perMs }
	// the start: a run that does the work no times, the inputs' making with it
	var zero [forms]float64
	for i := range 5 {
		c, err := agreed(b, b.size, 0)
		if err != nil {
			return r, err
		}
		for f := range forms {
			if t := ms(c[f]); i == 0 || t < zero[f] {
				zero[f] = t
			}
		}
	}
	// how many times: one number for all forms, so that every run of theirs has one answer
	var once [forms]float64
	for times := 1; ; times *= 4 {
		c, err := agreed(b, b.size, times)
		if err != nil {
			return r, err
		}
		enough := true
		for f := range forms {
			if has(b, f) {
				once[f] = (ms(c[f]) - zero[f]) / float64(times)
				enough = enough && ms(c[f])-zero[f] > 20
			}
		}
		if enough {
			break
		}
	}
	// the fastest runs for `least`, but no form past `longest`, and every start is a small part whatever that takes
	wanted, room, needed := 0.0, math.Inf(1), 0.0
	for f := range forms {
		if has(b, f) {
			wanted = max(wanted, float64(least/time.Millisecond)/once[f])
			room = min(room, float64(longest/time.Millisecond)/once[f])
			needed = max(needed, 1.25*zero[f]/startUp/once[f])
		}
	}
	r.times = int(max(min(wanted, room), needed)) + 1
	r.slow = float64(r.times) > 1.25*room

	var all [forms][]float64
	for i := range *rounds {
		first := ""
		for k := range forms {
			f := (i + k) % forms // each round begins with another
			if !has(b, f) {
				continue
			}
			said, c, err := ran(b, f, b.size, r.times)
			if err != nil {
				return r, err
			}
			if first == "" {
				first = said
			}
			if said != first {
				_, err := agreed(b, b.size, r.times)
				return r, fmt.Errorf("a timed run answered %s where another answered %s: %v", said, first, err)
			}
			r.start = max(r.start, zero[f]/ms(c))
			all[f] = append(all[f], ms(c)-zero[f])
		}
	}
	for f := range forms {
		if !has(b, f) {
			continue
		}
		h := handOf[f]
		var of []float64
		for i := range all[f] {
			of = append(of, all[f][i]/all[h][i])
		}
		r.least[f], r.median[f] = slices.Min(all[f])/float64(r.times), middle(all[f])/float64(r.times)
		r.ratio[f], r.middle[f] = slices.Min(all[f])/slices.Min(all[h]), middle(of)
	}
	return r, nil
}

func middle(t []float64) float64 {
	t = slices.Sorted(slices.Values(t))
	n := len(t)
	return (t[(n-1)/2] + t[n/2]) / 2
}

// --- the table -------------------------------------------------------------------------------------------------------

func (r row) markdown() string {
	time := func(f int) string {
		if !has(r.b, f) {
			return ""
		}
		return fmt.Sprintf("%s / %s", figures(r.least[f]*1000), figures(r.median[f]*1000))
	}
	ratio := func(f int) string {
		switch {
		case !has(r.b, f):
			return ""
		case (r.ratio[f] > apart) != (r.middle[f] > apart):
			return fmt.Sprintf("%.2f (%.2f) ?", r.ratio[f], r.middle[f])
		case r.ratio[f] > apart:
			return fmt.Sprintf("**%.2f** (%.2f)", r.ratio[f], r.middle[f])
		}
		return fmt.Sprintf("%.2f (%.2f)", r.ratio[f], r.middle[f])
	}
	name := "`" + r.b.module + "`"
	if r.slow {
		name += " †"
	}
	if r.start > startUp {
		name += fmt.Sprintf(" (start %.0f%%)", 100*r.start)
	}
	return fmt.Sprintf("| %s | %d | %d | %s | %s | %s | %s | %s | %s | %s | %s |", name, r.b.size, r.times,
		time(goHand), time(goLib), ratio(goLib), ratio(goStd), time(cHand), time(winLib), ratio(winLib), fmt.Sprintf("%.2f", r.least[winLib]/r.least[goLib]))
}

// figures is x with three figures that count.
func figures(x float64) string {
	switch {
	case x >= 100:
		return fmt.Sprintf("%.0f", x)
	case x >= 10:
		return fmt.Sprintf("%.1f", x)
	}
	return fmt.Sprintf("%.2f", x)
}

func report(rows []row, cpu int, before, after, reference float64, took time.Duration) string {
	var s strings.Builder
	quiet := max(before, after) <= apart*reference
	if *rough {
		s.WriteString("**ONE SHORT ROUND, AND NO RESULT.**\n\n")
	}
	if !quiet {
		fmt.Fprintf(&s, "**THE MACHINE WAS NOT QUIET, and nothing here is a result**: the calibration should take %.0f ms, within %.2f times.\n\n", reference, apart)
	}
	fmt.Fprintf(&s, "Taken %s, on processor %d alone, %d rounds, %.0f minutes in all. The calibration took %.0f ms before and %.0f after; its reference is %.0f.\n\n",
		time.Now().Format("2006-01-02 15:04"), cpu, *rounds, took.Minutes(), before, after, reference)
	s.WriteString("Microseconds for the work done once, the least / the median. A ratio is of the leasts, to the same algorithm by hand in the same column's language, and in brackets the median of the rounds' own; above 1.15 it is set **bold**, and `?` says that the two do not agree on that.\n\n")
	s.WriteString("| module | size | times | Go by hand | the library on Go | ratio | Go's own library, ratio | C by hand | the library on Windows | ratio | Windows to Go |\n")
	s.WriteString("|---|---|---|---|---|---|---|---|---|---|---|\n")
	slow := false
	var logs [forms][]float64
	for _, r := range rows {
		s.WriteString(r.markdown() + "\n")
		slow = slow || r.slow
		for _, f := range []int{goLib, winLib} {
			logs[f] = append(logs[f], r.ratio[f])
		}
	}
	fmt.Fprintf(&s, "\nGeometric mean of the ratios: Go %.3f, Windows %.3f.", geometric(logs[goLib]), geometric(logs[winLib]))
	if slow {
		fmt.Fprintf(&s, " † a form of it ran past %.1f s, where this laptop slows any code: its slower form reads too slow.", longest.Seconds())
	}
	s.WriteString(" The start of a program, and the making of what it reads, is taken off each time; it is under 5% of a run, or what it is is said.\n")
	return s.String()
}

const opening, closing = "<!-- numbers -->\n", "<!-- /numbers -->"

func replaceNumbers(file, text string) error {
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	head, rest, ok := strings.Cut(string(b), opening)
	_, tail, end := strings.Cut(rest, closing)
	if !ok || !end {
		return fmt.Errorf("%s has no lines between %s and %s; the table is in %s", file, strings.TrimSpace(opening), closing, filepath.Join(*work, "table.md"))
	}
	return os.WriteFile(file, []byte(head+opening+"\n"+text+"\n"+closing+tail), 0o644)
}
