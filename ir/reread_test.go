package ir

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A GUARD MADE OF A CALL'S TRUTH VALUE is read through the function called (verifycall.go), of a program read back from its text as of one just compiled: a π under it was refused of the text alone, in two programs of 1,435 (reread-2026-12-26).
func TestAGuardOfACallIsReadBack(t *testing.T) {
	reads := func() error {
		tg, err := emit.LoadTarget("../targets/go")
		if err != nil {
			t.Fatal(err)
		}
		p, err := Read(`(ir 1 (target go) (stage P) (ops const call ne pi if yield)
  (func whole (params (%0 (int 0 9))) (results (int 0 9) (int 0 0) bool) (final) (internal)
    (region (val (%1 (int 0 0)) (const 0)) (val (%2 bool) (ne %0 %1)) (yield %0 %1 %2)))
  (func f (params (%0 (int 0 9))) (results int) (final)
    (region
      (val (%1 (int 0 9)) (%2 (int 0 0)) (%3 bool) (call whole %0))
      (val (%4 (int 0 9)) (if %3 (region (pi %5 (int 1 9) (%1 ne %2)) (yield %5)) (region (yield %2))))
      (yield %4))))`)
		if err != nil {
			t.Fatal(err)
		}
		RegisterProgram(tg, p)
		return Verify(tg, p)
	}
	if err := reads(); err != nil {
		t.Errorf("%v", err)
	}
	if !planted.Due(t) {
		return
	}
	PlantTextsCalleesUnread = true
	err := reads()
	PlantTextsCalleesUnread = false
	if err == nil || !strings.Contains(err.Error(), "does not imply") {
		t.Errorf("with the function called unread: %v", err)
	}
}

// AN UNSIGNED WORD'S LEAST IS SAID where a function's caller has shown it is not 0 (long.go): its type says no range, and an arm for 0 of a block cut out was denied by the text's reader.
func TestAnUnsignedWordsLeastIsSaid(t *testing.T) {
	const src = `(ir 1 (target windows) (stage P) (ops const call pi if yield)
  (func f (params (%0 u64)) (results int) (final) (internal) (long (%0 1))
    (region (val (%1 (int 0 0)) (const 0)) (yield %1))))`
	p, err := Read(src)
	if err != nil {
		t.Fatal(err)
	}
	if l := p.Funcs[0].Long[0]; l != [2]int64{1, NoMost} {
		t.Errorf("read as %v", l)
	}
	if s := Print(p); !strings.Contains(s, "(long (%0 1))") {
		t.Errorf("printed as\n%s", s)
	}
	f := &Func{Types: []string{"u64", "u64", "int"}}
	least := func() map[V][2]int64 {
		f.knowLengths(nil, []fact{{v: iv{lo: ei(3), phi: true}}, {v: iv{lo: ei(0), phi: true}}, {v: iv{lo: ei(5), phi: true}}})
		return f.Long
	}
	if l := least(); len(l) != 1 || l[0] != [2]int64{3, NoMost} {
		t.Errorf("of 3 or more, of any, and of an integer: %v", l)
	}
	if !planted.Due(t) {
		return
	}
	PlantUnsignedLeastUnsaid = true
	l := least()
	PlantUnsignedLeastUnsaid = false
	if len(l) != 0 {
		t.Errorf("with none said: %v", l)
	}
	g := &Func{Long: map[V][2]int64{0: {3, NoMost}, 1: {4, NoMost}}}
	g.joinLengths(&Func{Long: map[V][2]int64{0: {2, NoMost}}})
	if len(g.Long) != 1 || g.Long[0] != [2]int64{2, NoMost} {
		t.Errorf("of two blocks made one: %v", g.Long)
	}
}
