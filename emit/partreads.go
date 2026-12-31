package emit

import (
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// WHICH FILES OF A TARGET A PROGRAM'S LOAD READS, ASKED OF MANY PROGRAMS (testreads-2026-12-25). partFor answers it of one, reading the folders again each time; the check asks it of every test of the compiler, whose programs are written in its strings. The part is a
// closure, monotone in the paths and the words it begins from: what a text that holds many programs reaches holds what each of them reaches (TestWhatManyProgramsReadHoldsWhatEachDoes).

// Reads is a target's files as they stood when it was made, for many programs. One caller at a time.
type Reads struct {
	base  *basePart
	words map[string]bool // those that may keep a declaration the base leaves
	asked map[string][]string
}

// ReadsOf is target name's in the folders dirs, nil where every load of it reads all of it.
func ReadsOf(name string, dirs, libDirs []string) *Reads {
	b := partBase(core.NewFolders(), name, dirs, libDirs)
	if b == nil {
		return nil
	}
	rs := &Reads{base: b, words: map[string]bool{"record": true}, asked: map[string][]string{}}
	for k := range b.products {
		rs.words[k] = true
	}
	for _, f := range b.files {
		f.read()
		for _, m := range f.of {
			for _, d := range m.decls {
				for _, w := range append(d.labels(), d.name, d.calls()) {
					if w != "" && !b.words[w] {
						rs.words[w] = true
					}
				}
			}
		}
	}
	return rs
}

// Mentions is what a text says of a target: its paths and its words, each once.
type Mentions struct{ Paths, Words []string }

// MentionsOf are a text's.
func MentionsOf(text string) Mentions {
	m := Mentions{Paths: mentions(text)}
	seen := map[string]bool{}
	wordsOf(text, func(w string) {
		if !seen[w] {
			seen[w] = true
			m.Words = append(m.Words, w)
		}
	})
	return m
}

// moves says the path p may open what the base leaves closed: a module's, or of what stands in one, or one an axiom puts below another.
func (rs *Reads) moves(p string) bool {
	b := rs.base
	if b.asked[p] {
		return false
	}
	if len(b.up[p]) > 0 {
		return true
	}
	for {
		if len(b.owner[p]) > 0 {
			return true
		}
		i := strings.LastIndexByte(p, '/')
		if i < 0 {
			return false
		}
		p = p[:i]
	}
}

// Of is the files a load reads whose program says no more than these, those that every load reads among them.
func (rs *Reads) Of(ms []Mentions) []string {
	b := rs.base
	paths, words := map[string]bool{}, map[string]bool{}
	for _, m := range ms {
		for _, p := range m.Paths {
			if !paths[p] && rs.moves(p) && !PlantReadsUnsaid {
				paths[p] = true
			}
		}
		for _, w := range m.Words {
			if rs.words[w] {
				words[w] = true
			}
		}
	}
	ps, ws := slices.Sorted(maps.Keys(paths)), slices.Sorted(maps.Keys(words))
	key := strings.Join(ps, " ") + "\x00" + strings.Join(ws, " ")
	if out, ok := rs.asked[key]; ok {
		return out
	}
	// a closure of its own over the base's, which is put back as it was
	r := *b.reached
	r.words, r.named, r.asked, r.up, r.waiting = maps.Clone(r.words), maps.Clone(r.named), maps.Clone(r.asked), maps.Clone(r.up), maps.Clone(r.waiting)
	for k, v := range r.waiting {
		r.waiting[k] = slices.Clip(v)
	}
	for k, v := range r.up {
		r.up[k] = slices.Clip(v)
	}
	r.own, r.did = map[string]bool{}, &undo{}
	for _, p := range ps {
		r.path(p)
	}
	for _, w := range ws {
		r.word(w, nil)
	}
	r.follow()
	out := slices.Clone(b.read)
	for _, f := range b.files {
		for _, m := range f.of {
			if m.open {
				out = append(out, f.path)
				break
			}
		}
	}
	for _, m := range r.did.opened {
		m.open = false
	}
	for _, d := range r.did.kept {
		d.kept = false
	}
	sort.Strings(out)
	rs.asked[key] = out
	return out
}

// PlantReadsUnsaid leaves out the paths a text says (TestWhatManyProgramsReadHoldsWhatEachDoes).
var PlantReadsUnsaid bool

// undo is what a closure set in the files that others read too.
type undo struct {
	opened []*modText
	kept   []*decl
}

// LibraryTexts is each module under dir by its path, its text and those of the modules it uses.
func LibraryTexts(dir string) map[string]string {
	out := map[string]string{}
	filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err == nil && !e.IsDir() && strings.HasSuffix(p, ".oro") {
			t := &libTexts{dirs: []string{dir}, read: map[string]bool{}}
			t.file(p)
			rel, _ := filepath.Rel(dir, p)
			out[strings.TrimSuffix(filepath.ToSlash(rel), ".oro")] = strings.Join(t.said, "\n")
		}
		return nil
	})
	return out
}
