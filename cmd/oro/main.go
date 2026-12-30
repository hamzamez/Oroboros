// Command oro is the language's one command (ADR 0259): `oro COMMAND [flags] FILE`, the flags before the file or after it, and each flag of one meaning wherever it stands.
//
//	oro run hello.oro
//	oro build -target=windows -o hello.exe hello.oro
//	oro gen hello.oro > hello.go
//	oro check -target=all hello.oro
//	oro stage hello.oro
//
// What is asked for goes to standard output, and what the compiler remarks or refuses to standard error. The library and the targets are the compiler's own (package library), so it is the same in every folder.
package main

import (
	"errors"
	"flag"
	"fmt"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"

	"github.com/hamzamez/oroboros/cmd/build"
	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/library"
)

// command is one of oro's.
type command struct {
	name, args, about string
	run               func(c *command, args []string) error
	more              string // said by `oro help NAME`
}

var commands []*command

func init() {
	commands = []*command{
		{name: "run", args: "FILE [ARGUMENT…]", about: "build a program and run it", run: runCmd,
			more: "The words after FILE are the program's, and so is everything after `--`. It ends as the program ends.\nA program for the browser is run by Node, and one for the JVM by java.\n" +
				"A program that starts processes may have several orders, and is always run in the same one: -order and -orders are how the others are met."},
		{name: "build", args: "FILE", about: "build a program", run: buildCmd,
			more: "The artifact is named for the source where -o says nothing."},
		{name: "gen", args: "FILE", about: "print the host's source a program compiles to", run: genCmd,
			more: "A function's name in it begins with -name, the source's where it says nothing."},
		{name: "check", args: "FILE", about: "say whether a program is accepted, and what of it is proven", run: checkCmd,
			more: "-target takes several, go,browser, or all. It fails where a target that was named refuses the program;\nasked of all, where every one does."},
		{name: "stage", args: "FILE", about: "print what is left of a program once all that is known is computed", run: stageCmd},
		{name: "env", about: "print the version, where the library lies, and which targets' tools are found", run: envCmd},
	}
}

func main() {
	core.PlantsFromEnv() // a test's planted faults, through the environment
	if len(os.Args) < 2 {
		usage(os.Stderr)
		os.Exit(2)
	}
	name, args := os.Args[1], os.Args[2:]
	switch name {
	case "help", "-h", "-help", "--help":
		os.Exit(help(args))
	case "version", "-version", "--version":
		fmt.Println(version())
		return
	}
	c := find(name)
	if c == nil {
		fmt.Fprintf(os.Stderr, "oro: no command %q\n", name)
		if strings.HasSuffix(name, ".oro") {
			fmt.Fprintf(os.Stderr, "  to run it: oro run %s\n", name)
		}
		fmt.Fprintln(os.Stderr)
		usage(os.Stderr)
		os.Exit(2)
	}
	err := c.run(c, args)
	stopProfile()
	var asked *usageError
	var ended *exitError
	switch {
	case err == nil:
	case errors.Is(err, flag.ErrHelp):
		help([]string{name})
	case errors.As(err, &asked):
		fmt.Fprintf(os.Stderr, "oro %s: %v\n  oro help %s says what it takes\n", name, err, name)
		os.Exit(2)
	case errors.As(err, &ended):
		os.Exit(ended.code)
	default:
		fmt.Fprintln(os.Stderr, "oro:", err)
		var refused *eval.Refused
		if errors.As(err, &refused) {
			tellOthers(refused.Others())
		}
		os.Exit(1)
	}
}

func find(name string) *command {
	for _, c := range commands {
		if c.name == name {
			return c
		}
	}
	return nil
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: oro COMMAND [flags] FILE")
	fmt.Fprintln(w)
	for _, c := range commands {
		fmt.Fprintf(w, "  %-7s %s\n", c.name, c.about)
	}
	fmt.Fprintln(w, "\n  oro help COMMAND says what one takes")
}

func help(args []string) int {
	all := false
	var names []string
	for _, a := range args {
		if a == "-all" || a == "--all" {
			all = true
		} else {
			names = append(names, a)
		}
	}
	if len(names) == 0 {
		usage(os.Stdout)
		return 0
	}
	c := find(names[0])
	if c == nil {
		fmt.Fprintf(os.Stderr, "oro: no command %q\n", names[0])
		return 2
	}
	fmt.Printf("usage: oro %s [flags] %s\n\n%s.\n", c.name, c.args, strings.ToUpper(c.about[:1])+c.about[1:])
	if c.more != "" {
		fmt.Printf("%s\n", c.more)
	}
	f := newFlags(c.name)
	hidden := 0
	fmt.Println()
	f.set.VisitAll(func(x *flag.Flag) {
		if f.inner[x.Name] && !all {
			hidden++
			return
		}
		arg, use := flag.UnquoteUsage(x)
		if arg != "" {
			arg = "=" + arg
		}
		fmt.Printf("  %-18s %s\n", "-"+x.Name+arg, use)
	})
	if hidden > 0 {
		fmt.Printf("\n  %d more are for work on the compiler: oro help -all %s\n", hidden, c.name)
	}
	return 0
}

// usageError is a command line that asks for nothing that can be done: exit status 2.
type usageError struct{ what string }

func (e *usageError) Error() string { return e.what }

// exitError is an end already said: the program's own, or a verdict's.
type exitError struct{ code int }

func (e *exitError) Error() string { return fmt.Sprintf("exit status %d", e.code) }

// flags are every flag a command may have, one meaning each.
type flags struct {
	set   *flag.FlagSet
	inner map[string]bool // for work on the compiler, said by `oro help -all`

	target, out, lib, root, layers              string
	draft, checked, verbose, keep, steps, terms bool
	order                                       int64
	orders                                      int
	name, pkg                                   string
	ir, claims, runtime, bigRepr, prof          string
}

func newFlags(command string) *flags {
	f := &flags{set: flag.NewFlagSet(command, flag.ContinueOnError), inner: map[string]bool{}}
	f.set.SetOutput(io.Discard) // what is wrong is said by main
	s := f.set
	inner := func(name string) { f.inner[name] = true }
	if command == "env" {
		s.StringVar(&f.root, "root", "", "read the lib/ and targets/ of `DIR` in place of the compiler's own")
		inner("root")
		return f
	}
	switch command {
	case "check":
		s.StringVar(&f.target, "target", "go", "ask of target `T`, of several, go,browser, or of all")
		s.BoolVar(&f.verbose, "v", false, "each definition, and each operation that is not proven")
	default:
		s.StringVar(&f.target, "target", "go", "for target `T`: go, browser, java or windows")
	}
	s.StringVar(&f.lib, "lib", "", "look for modules in `DIR` too, before the compiler's own")
	switch command {
	case "build", "gen":
		s.StringVar(&f.out, "o", "", "write what is made to `OUT`")
	}
	if command != "stage" && command != "check" {
		s.BoolVar(&f.checked, "checked", false, "an integer operation that cannot be proven inside the machine's word stops the program, where it leaves it")
	}
	if command != "stage" {
		s.BoolVar(&f.draft, "draft", false, "what is not proven is run where it stands, and what cannot be run is said and not taken as known: for a program still being written")
	}
	if command == "run" || command == "build" {
		s.Int64Var(&f.order, "order", 0, "take the messages of the program's processes in the order drawn from `SEED`, one that the program may have")
	}
	switch command {
	case "run":
		s.IntVar(&f.orders, "orders", 0, "run the program in `N` orders, and say whether two of them give two answers")
		s.BoolVar(&f.verbose, "v", false, "say what the compiler remarks")
	case "build":
		s.BoolVar(&f.keep, "keep", false, "keep the host's source, and say where it is")
		s.StringVar(&f.ir, "ir", "", "write the IR's text to `FILE`, or the reason to FILE.err")
		inner("ir")
	case "gen":
		s.StringVar(&f.name, "name", "", "begin each function's name with `NAME`")
		s.StringVar(&f.pkg, "package", "", "declare the Go package `NAME`")
		s.StringVar(&f.ir, "ir", "", "write the IR's text to `FILE`, or the reason to FILE.err")
		s.StringVar(&f.claims, "claims", "", "write each function whose claims are proven, as the prover has it, to `FILE`")
		s.StringVar(&f.runtime, "runtime", "", "print each export at its own name too, by LLVM's calling convention `CC`")
		for _, n := range []string{"ir", "claims", "runtime"} {
			inner(n)
		}
	case "stage":
		s.BoolVar(&f.steps, "steps", false, "print each definition before what is left of it")
		s.BoolVar(&f.terms, "core", false, "print the core's terms, where the language is printed")
		inner("core")
	}
	if command == "build" || command == "gen" || command == "run" {
		s.StringVar(&f.bigRepr, "big-repr", "", "hold an integer above the word by `R`, limbs or host, in place of what the target says")
		s.BoolVar(&ir.WordsOnly, "words", false, "hold no integer exactly for its size: an operation past the machine's words is refused (ir/exact.go)")
		inner("big-repr")
		inner("words")
	}
	s.StringVar(&f.root, "root", "", "read the lib/ and targets/ of `DIR` in place of the compiler's own")
	s.StringVar(&f.prof, "cpuprofile", "", "write a CPU profile of the compile to `FILE` (go tool pprof)")
	s.StringVar(&f.layers, "layers", "", "read targets' declarations from `DIRS`, nearest first, in place of the library's targets/")
	inner("root")
	inner("layers")
	inner("cpuprofile")
	return f
}

// said says whether a flag was given.
func (f *flags) said(name string) bool {
	found := false
	f.set.Visit(func(x *flag.Flag) { found = found || x.Name == name })
	return found
}

// parse reads a command's words: its flags wherever they stand, and the others in order. What follows `--` is no flag.
func (f *flags) parse(args []string) (words []string, err error) {
	for len(args) > 0 {
		if err := f.set.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil, err
			}
			return nil, &usageError{strings.Replace(err.Error(), "flag provided but not defined: ", "no flag ", 1)}
		}
		rest := f.set.Args()
		if at := len(args) - len(rest); at > 0 && args[at-1] == "--" {
			return append(words, rest...), f.profile()
		}
		if len(rest) == 0 {
			break
		}
		words, args = append(words, rest[0]), rest[1:]
	}
	return words, f.profile()
}

var profiled *os.File

func (f *flags) profile() error {
	if f.prof == "" {
		return nil
	}
	var err error
	if profiled, err = os.Create(f.prof); err != nil {
		return err
	}
	return pprof.StartCPUProfile(profiled)
}

func stopProfile() {
	if profiled != nil {
		pprof.StopCPUProfile()
		profiled.Close()
	}
}

// one is the one file a command is asked of.
func one(words []string) (string, error) {
	switch {
	case len(words) == 0:
		return "", &usageError{"no file is named"}
	case len(words) > 1:
		return "", &usageError{fmt.Sprintf("one file is asked of, and there are %d: %s", len(words), strings.Join(words, ", "))}
	}
	return words[0], nil
}

// folders are where the targets' declarations lie and where a module is looked for: the folder -lib names, then the library's. The source's own comes before them all (emit.SearchPath). NO FOLDER IS THE CURRENT ONE'S: what a
// program means is of it and the compiler, and not of where one stands (ADR 0259).
func (f *flags) folders() (targets, path string, err error) {
	root := f.root
	if root == "" {
		if root, err = library.Root(); err != nil {
			return "", "", err
		}
	} else if st, serr := os.Stat(filepath.Join(root, "targets")); serr != nil || !st.IsDir() {
		return "", "", &usageError{fmt.Sprintf("-root=%s holds no targets/: it is a folder with the compiler's lib/ and targets/ in it", root)}
	}
	path = filepath.Join(root, "lib")
	if f.lib != "" {
		for _, d := range filepath.SplitList(f.lib) {
			if st, serr := os.Stat(d); serr != nil || !st.IsDir() {
				return "", "", &usageError{fmt.Sprintf("-lib=%s is no folder", d)}
			}
		}
		path = f.lib + string(os.PathListSeparator) + path
	}
	if targets = f.layers; targets == "" {
		targets = filepath.Join(root, "targets")
	}
	return targets, path, nil
}

func stem(src string) string { return strings.TrimSuffix(filepath.Base(src), ".oro") }

func (f *flags) buildOptions(src, out string) (build.Options, error) {
	targets, path, err := f.folders()
	o := build.Options{Targets: targets, Path: path, Src: src, Target: f.target, Out: out, IR: f.ir, BigRepr: f.bigRepr, Checked: f.checked, Draft: f.draft, Keep: f.keep}
	if err == nil && f.said("order") {
		if f.order < 0 || f.order > emit.LastSeed {
			return o, &usageError{fmt.Sprintf("-order=%d: a seed is from 0 to %d", f.order, emit.LastSeed)}
		}
		o.Orders = &emit.Orders{Seed: f.order}
	}
	return o, err
}

func buildCmd(c *command, args []string) error {
	f := newFlags(c.name)
	words, err := f.parse(args)
	if err != nil {
		return err
	}
	src, err := one(words)
	if err != nil {
		return err
	}
	out := f.out
	if out == "" {
		out = stem(src) + extension(f.target)
	}
	o, err := f.buildOptions(src, out)
	if err != nil {
		return err
	}
	return build.Run(o)
}

// extension is what an artifact's name ends with, so that the machine runs it by it.
func extension(target string) string {
	switch {
	case strings.HasPrefix(target, "windows"), target == "go" && runtime.GOOS == "windows":
		return ".exe"
	case target == "browser", target == "js":
		return ".mjs"
	}
	return ""
}

func genCmd(c *command, args []string) error {
	f := newFlags(c.name)
	words, err := f.parse(args)
	if err != nil {
		return err
	}
	src, err := one(words)
	if err != nil {
		return err
	}
	targets, path, err := f.folders()
	if err != nil {
		return err
	}
	name, pkg := f.name, f.pkg
	if name == "" && !f.said("name") {
		name = word(stem(src))
	}
	if pkg == "" {
		pkg = packageOf(src)
	}
	return gen.Run(gen.Options{Printed: build.Printed, Targets: targets, Path: path, Src: src, Target: f.target, Out: f.out, Name: name, Package: pkg, PackageSaid: f.said("package"),
		BigRepr: f.bigRepr, IR: f.ir, Claims: f.claims, Runtime: f.runtime, Checked: f.checked, Draft: f.draft})
}

// packageOf is the Go package a source's file declares where none is said: its name, or `oro` before it where that is Go's own word (goto.oro) or the package of a program, which a file of functions is none of.
func packageOf(src string) string {
	p := strings.ToLower(word(stem(src)))
	if token.IsKeyword(p) || p == "main" {
		p = "oro" + p
	}
	return p
}

// word is a source's name as a host's: its letters and digits, begun by a letter.
func word(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || b.Len() > 0 && r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "oro"
	}
	return b.String()
}

func stageCmd(c *command, args []string) error {
	f := newFlags(c.name)
	words, err := f.parse(args)
	if err != nil {
		return err
	}
	src, err := one(words)
	if err != nil {
		return err
	}
	targets, path, err := f.folders()
	if err != nil {
		return err
	}
	return stage(os.Stdout, targets, src, f.target, f.steps, path, !f.terms)
}

// othersMost is how many refusals are printed after the first: a program of many is mended from the top.
const othersMost = 9

// tellOthers prints a program's refusals after its first.
func tellOthers(rs []string) {
	for i, r := range rs {
		if i == othersMost {
			fmt.Fprintf(os.Stderr, "oro: and %d more\n", len(rs)-i)
			return
		}
		fmt.Fprintln(os.Stderr, "oro:", r)
	}
}
