package build

import (
	"strings"
	"testing"
)

// lentPrograms read a word out of a table or a map and then write its place over, or remove it: the word read is the one that was there (the book session's review, B67). Each says what it prints.
var lentPrograms = []struct{ what, src, want string }{
	{"a text read after its place in a buffer is written over", `use io
use int

fn name(i ∈ 0..99) (String) { "the text number " ++ int.decimal(i) }

export fn main() {
    var b := array { name(k) : k ∈ 0..3 }
    s = b[1]
    b[1] := name(50)
    junk = "another text of the size " ++ int.decimal(len(b)) ++ int.decimal(7)
    ignore(io.print_line(junk))
    ignore(io.print_line(s))
    ignore(io.print_line(b[1]))
}
`, "another text of the size 47\nthe text number 1\nthe text number 50"},
	{"a key read after it is removed", `use io
use int

fn name(i ∈ 0..99) (String) { "the key number " ++ int.decimal(i) }

export fn main() {
    var m := map(8)
    loop i = 0 { i >= 4 -> (); else -> { m[name(i)] := i; again(i + 1) } }
    ks = keys(m)
    if len(ks) > 0 {
        k = ks[0]
        remove(m, k)
        junk = "another text of the same size " ++ int.decimal(len(m)) ++ int.decimal(7)
        ignore(io.print_line(junk))
        ignore(io.print_line(k))
    } else { () }
}
`, "another text of the same size 37\nthe key number 0"},
	{"a map's value read after it is stored over", `use io
use int

fn name(i ∈ 0..99) (String) { "the value number " ++ int.decimal(i) }

export fn main() {
    var m := map(8)
    loop i = 0 { i >= 4 -> (); else -> { m[i] := name(i); again(i + 1) } }
    case m[2] {
        'none -> ()
        'some(v) -> {
            m[2] := name(77)
            junk = "another text of this size " ++ int.decimal(len(m)) ++ int.decimal(7)
            ignore(io.print_line(junk))
            ignore(io.print_line(v))
        }
    }
}
`, "another text of this size 47\nthe value number 2"},
	{"a map's value read after its key is removed", `use io
use int

fn name(i ∈ 0..99) (String) { "the value number " ++ int.decimal(i) }

export fn main() {
    var m := map(8)
    loop i = 0 { i >= 4 -> (); else -> { m[i] := name(i); again(i + 1) } }
    case m[2] {
        'none -> ()
        'some(v) -> {
            remove(m, 2)
            junk = "another text of this size " ++ int.decimal(len(m)) ++ int.decimal(7)
            ignore(io.print_line(junk))
            ignore(io.print_line(v))
        }
    }
}
`, "another text of this size 37\nthe value number 2"},
	{"a key read after its removal, many times", `use io
use int

fn name(i ∈ 0..99999) (String) { "the key number " ++ int.decimal(i) }

// takes the first key out, puts another in, and says whether the key taken out still reads as it was written
fn turn(m ∈ Map(String, 0..99999) inout, i ∈ 0..99999) (Bool) where len(m) < 16 {
    ks = keys(m)
    if len(ks) > 0 {
        k = ks[0]
        was = case m[k] { 'some(v) -> v; 'none -> 0 }
        remove(m, k)
        if len(m) < 16 { m[name(i)] := i } else { () }
        other = name(i + 1)
        k == name(was) && other != k
    } else { false }
}

export fn main() {
    var m := map(16)
    loop i = 0 { i >= 4 -> (); else -> { m[name(i)] := i; again(i + 1) } }
    loop i = 4, bad = 0 {
        i >= 20000 -> ignore(io.print_int(bad))
        else -> {
            if len(m) < 16 { again(i + 1, if turn(m, i) { bad } else { bad + 1 }) } else { again(i + 1, bad + 1) }
        }
    }
}
`, "0"},
	{"a table with a word twice, a literal and another's", `use io
use int
fn name(i ∈ 0..2000) (String) { "the text number " ++ int.decimal(i) }
export fn main() {
    total = loop i = 0, z = 0 {
        i >= 2000 || z > 2^39 || z < 0 -> z
        else -> {
            s = name(i)
            t = array { s, "literal", name(i / 2), s }
            again(i + 1, z + len(utf8_encode(t[i mod 4])) + len(utf8_encode(s)))
        }
    }
    ignore(io.print_line(int.decimal(total)))
}
`, "71280"},
}

func TestAWordReadOutlivesItsPlace(t *testing.T) {
	t.Parallel()
	for _, p := range lentPrograms {
		for _, target := range []string{"go", "windows"} {
			got, err := runOn(t, p.src, target)
			if err != nil {
				t.Fatalf("%s, on %s: %v", p.what, target, err)
			}
			if got = strings.Join(strings.Fields(got), " "); got != strings.Join(strings.Fields(p.want), " ") {
				t.Errorf("%s, on %s: %q, want %q", p.what, target, got, p.want)
			}
		}
	}
}
