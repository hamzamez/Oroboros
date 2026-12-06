package eval

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
	"oroboros/ir/golang"
	"oroboros/ir/java"
	"oroboros/ir/js"
	"oroboros/ir/llvm"
)

// Unit is an entry point compiled.
type Unit struct {
	Name string
	Func *ir.Func
	Code string
	// Local is the export's own name, a triple's runtime entry's symbol (ADR 0123)
	Local string
	// Leg is what the decision proved of the entry, every instance counted (cmd/intervals reads it)
	Leg *ir.Legality
}

// outlineAt is the size below which a block is spliced back: every block where the printer is not LLVM's, for now.
func (p *Program) outlineAt(backend string) int {
	if !p.blocks {
		return 0
	}
	if backend != "llvm" {
		return 1 << 30
	}
	return OutlineAt
}

// OutlineAt is the LLVM printer's size below which a block is spliced back; a test sets 1 to keep every block a function, as the
// old compiler's ir.KeepThreshold kept every definition (reducerdel-2026-12-06 §4b).
var OutlineAt = 8

// Compile takes every entry point of a program through staging, the decision, the representations and the target's printer.
func Compile(tg *emit.Target, r *core.Resolved, prefix string, checked bool, note func(string)) ([]Unit, error) {
	us, err := compile(tg, r, prefix, checked, note, true)
	if err != nil && byBlocks(tg) && !PlantGeneralVerdict { // the size dial never changes a verdict (general)
		ir.ForgetBlocked(tg)
		return compile(tg, r, prefix, checked, note, false)
	}
	return us, err
}

// A LOADING REFUSAL IS THE FILE'S: what the program's environment and the checks before staging refuse (a name no module
// binds, an address, a spread) is said with the file the program is, as the old route's loading said it; a refusal staging
// finds says the definition it is in. cmd/gen and cmd/build put the file before a FileError. PlantLoadingUnfiled.
type FileError struct{ Err error }

func (e *FileError) Error() string { return e.Err.Error() }
func (e *FileError) Unwrap() error { return e.Err }

func loading(err error) error {
	if err == nil || PlantLoadingUnfiled {
		return err
	}
	return &FileError{err}
}

// PlantLoadingUnfiled says a loading refusal without its file (TestALoadingRefusalSaysTheFile).
var PlantLoadingUnfiled bool

// PlantUncanonical prints an entry as the outlining left its numbers: the check's ir step then finds its file no print of its
// text (step 5(d)'s item 1).
var PlantUncanonical bool

// PlantGeneralVerdict lets the size dial refuse a program that its specialized code would compile.
var PlantGeneralVerdict bool

func compile(tg *emit.Target, r *core.Resolved, prefix string, checked bool, note func(string), general bool) ([]Unit, error) {
	backend, err := tg.ResolveBackend()
	if err != nil {
		return nil, err
	}
	env, err := tg.EnvResolved(r)
	if err != nil {
		return nil, loading(err)
	}
	if err := env.CheckProgram(r.Terms); err != nil {
		return nil, loading(err)
	}
	if err := r.CheckAddresses(tg); err != nil {
		return nil, loading(err)
	}
	if err := r.CheckSpread(); err != nil {
		return nil, loading(err)
	}
	p := New(tg, r)
	p.env = env
	p.general = p.general && general
	var sigs []*core.Sig
	for _, s := range r.Sigs {
		sigs = append(sigs, s)
	}
	var out []Unit
	p.keeping(sigs, note)
	if err := p.Claims(); err != nil {
		return nil, err
	}
	for _, q := range r.Exports {
		local := strings.TrimSuffix(q[strings.LastIndex(q, ".")+1:], core.OwnSuffix)
		u := Unit{Name: prefix + "-" + local, Local: local}
		if d := r.Defs[q]; r.Sigs[q] == nil && d != nil && d.Kind == core.KFn && len(d.Params) > 0 && !core.IsTupleBinder(d.Params[0]) {
			return nil, fmt.Errorf("%s: its parameter %s states no set: a compiled entry point is called from outside the program, which cannot see what is asked of it (ADR 0206)", u.Name, core.ShowName(d.Params[0]))
		}
		if s := r.Sigs[q]; s != nil {
			for _, x := range s.Params {
				if x.Type == "" || x.Unstated || x.Type == "any" && PlantAnyIsUnstated {
					return nil, fmt.Errorf("%s: its parameter %s states no set: a compiled entry point is called from outside the program, which cannot see what is asked of it (ADR 0206)", u.Name, core.ShowName(x.Name))
				}
			}
		}
		if _, err := ir.EntryHeader(tg, u.Name, r.Sigs[q]); err != nil {
			return nil, err
		}
		f, sig, err := p.Entry(q, u.Name)
		if err != nil {
			return nil, err
		}
		f, leg, err := ir.Complete(tg, f, sig, sigs, checked, func(n ir.Note) {
			if s := n.Say(f.Name); note != nil && s != "" {
				note(s)
			}
		})
		if err != nil {
			return nil, err
		}
		// EACH ENTRY DECIDED, its representations chosen and not yet final, a file of its own (ir's tests, ADR 0038)
		if d := os.Getenv("ORO_IRC_DIR"); d != "" {
			os.WriteFile(filepath.Join(d, f.Name+".ir"), []byte(ir.Print(&ir.Program{Target: tg.Name, Stage: ir.StageA,
				Funcs: []*ir.Func{f}})), 0o644)
		}
		if err := ir.AddressInferred(tg, u.Name, r.Sigs[q], f); err != nil {
			return nil, err
		}
		if err := leg.RefusalUnder(u.Name, tg, checked); err != nil {
			return nil, err
		}
		if err := leg.SizeRefusal(u.Name, tg); err != nil {
			return nil, err
		}
		if note != nil && (leg.Ops > 0 || leg.Loops > 0) {
			note(fmt.Sprintf("%s: %d of %d integer operations bounded; %d of %d loop(s) proven terminating", u.Name, leg.Proven, leg.Ops, leg.Halts, leg.Loops))
		}
		ir.SelectShifts(tg, f)
		if p.blocks {
			if err := ir.Final(tg, f); err != nil {
				return nil, err
			}
		}
		u.Func, u.Leg = f, leg
		out = append(out, u)
	}
	// the blocks of every entry point are calls, then each is printed
	if p.blocks {
		if _, err := ir.Outline(tg, p.outlineAt(backend)); err != nil {
			return nil, err
		}
	}
	for i := range out {
		f := out[i].Func
		// THE FILE IS ITS TEXT'S PRINT (ADR 0038): numbered as the text is, in definition order, once the outlining has made its
		// calls, so printing the text read back writes this file (the old path's lowering ends so)
		if !PlantUncanonical {
			ir.Canonicalize(f)
		}
		switch backend {
		case "go":
			out[i].Code, err = golang.FromFunc(tg, f)
		case "js":
			out[i].Code, err = js.FromFunc(tg, f)
		case "java":
			out[i].Code, err = java.FromFunc(tg, f)
		case "llvm":
			out[i].Code, err = llvm.FromFunc(tg, f)
		default:
			return nil, fmt.Errorf("no code generator for backend %q", backend)
		}
		if err != nil {
			return nil, err
		}
	}
	if err := p.Kinds(); err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// PlantAnyIsUnstated reads a stated `Any` as no set, as before (TestAnEntryPointsAnyIsAStatedSet).
var PlantAnyIsUnstated bool
