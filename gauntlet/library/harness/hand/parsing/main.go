// grammar by hand: the parsing machine of Medeiros and Ierusalimschy, running the program the library's grammar is (oro/parsing.oro).
package main

import (
	_ "embed"
	"fmt"
	"strings"

	"library/hand/bench"
)

//go:embed json.inc
var program string

const (
	char = iota
	set
	span
	anyone
	choice
	commit
	call
	ret
	open
	closed
	failtwice
	fail
	end
	next
)

var whats = map[string]uint8{"byte": char, "set": set, "span": span, "any": anyone, "choice": choice, "commit": commit, "call": call,
	"ret": ret, "open": open, "close": closed, "failtwice": failtwice, "fail": fail, "end": end, "next": next}

type ins struct {
	what, arg, class uint8
	far              int16
}

var (
	code   []ins
	starts [256]uint8
	in     [8][256]bool
)

func load() {
	for _, l := range strings.Split(program, "\n") {
		l = strings.NewReplacer("(", " ", ",", " ", ")", " ", "u,", " ", "u)", " ").Replace(l)
		var what string
		var i ins
		var r, x int
		var b [4]uint64
		switch {
		case strings.HasPrefix(l, "INS"):
			fmt.Sscanf(l, "INS %s %d %d %d", &what, &i.arg, &i.class, &i.far)
			i.what = whats[what]
			code = append(code, i)
		case strings.HasPrefix(l, "START"):
			fmt.Sscanf(l, "START %d %d", &r, &x)
			starts[r] = uint8(x)
		case strings.HasPrefix(l, "CLASS"):
			fmt.Sscanf(l, "CLASS %d %v %v %v %v", &r, &b[0], &b[1], &b[2], &b[3])
			for c := range in[r] {
				in[r][c] = b[c/64]>>(c%64)&1 == 1
			}
		}
	}
}

const room = 1024

type frame struct{ pc, pos, ne int32 }
type event struct{ what, at uint32 }

// parse is whether src is of the grammar, and its events, of which there is room for four a byte.
func parse(src []byte) (bool, []event) {
	var stack [room]frame
	ev := make([]event, 4*len(src)+64)
	pc, pos, sp, ne := 0, 0, 0, 0
	for sp < room && ne < len(ev) {
		i := code[pc]
		failed := false
		switch i.what {
		case char, next:
			if pos < len(src) && src[pos] == i.arg {
				pos++
				pc++
			} else {
				failed = true
			}
		case set:
			if pos < len(src) && in[i.class&7][src[pos]] {
				pos++
				pc++
			} else {
				failed = true
			}
		case span:
			c := &in[i.class&7]
			for pos < len(src) && c[src[pos]] {
				pos++
			}
			pc++
		case anyone:
			if pos < len(src) {
				pos++
				pc++
			} else {
				failed = true
			}
		case choice:
			stack[sp] = frame{int32(pc) + int32(i.far), int32(pos), int32(ne)}
			sp++
			pc++
		case commit:
			sp--
			pc += int(i.far)
		case call:
			stack[sp] = frame{int32(pc + 1), -1, 0}
			sp++
			pc = int(starts[i.arg])
		case ret:
			sp--
			pc = int(stack[sp].pc)
		case open, closed:
			ev[ne] = event{2*uint32(i.arg) + uint32(i.what-open), uint32(pos)}
			ne++
			pc++
		case end:
			return pos == len(src), ev[:ne]
		case failtwice:
			sp--
			failed = true
		case fail:
			failed = true
		}
		if failed {
			for sp > 0 && stack[sp-1].pos < 0 {
				sp--
			}
			if sp == 0 {
				return false, ev[:ne]
			}
			sp--
			f := &stack[sp]
			pc, pos, ne = int(f.pc), int(f.pos), int(f.ne)
		}
	}
	return false, ev[:ne]
}

func main() {
	load()
	n := bench.Size()
	const one = ` {"id": 1000, "name": "some \"one\"", "tags": [1, 2.5, -3e2], "on": true},`
	w := len(one)
	f := []byte("[" + strings.Repeat(one, n) + " ")
	f[n*w] = ']'
	bench.Times(func(r int) int {
		f[r%n*w+9] = byte('1' + r%9)
		ok, ev := parse(f)
		a := 2 * len(ev)
		if ok {
			a++
		}
		if len(ev) > 0 {
			a += int(ev[len(ev)/2].at)
		}
		return a & bench.Mod31
	})
}
