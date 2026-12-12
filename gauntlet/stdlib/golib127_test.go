//go:build go1.27

// The references of packages Go 1.27 added. The module's language is 1.26, and this line raises the file's alone; the surveys and the hand
// declarations are of the 1.27 toolchain already.
package stdlib

import (
	"bytes"
	"fmt"
	"strings"
	"uuid"
)

// uuidReference is acceptance/uuid.oro's expected output: the same sections in Go.
func uuidReference() []string {
	return lines(func(p func(a ...any)) {
		sample := func(n int) (u uuid.UUID) {
			for j := range u {
				u[j] = byte((n*(2*j+37) + 11*j) % 256)
			}
			return
		}
		text := func(u uuid.UUID) string { // the definition, by fmt
			return fmt.Sprintf("%x-%x-%x-%x-%x", u[0:4], u[4:6], u[6:8], u[8:10], u[10:])
		}
		reads := func(s string, u uuid.UUID) bool { v, err := uuid.Parse(s); return err == nil && v == u }
		fails := func(s string) bool { _, err := uuid.Parse(s); return err != nil }
		made := func(u uuid.UUID, v byte) bool { return u[6]>>4 == v && u[8]>>6 == 2 }
		same, texts, back := 0, 0, 0
		for n := range 64 {
			u := sample(n)
			b := [16]byte(u)
			if uuid.UUID(b[:]) == u {
				same++
			}
			if u.String() == text(u) {
				texts++
			}
			if reads(u.String(), u) {
				back++
			}
		}
		p(same, texts, back)
		f := uuid.MustParse("f81d4fae-7dec-11d0-a765-00a0c91e6bf6")
		p(f.String(), reads("{f81d4fae-7dec-11d0-a765-00a0c91e6bf6}", f), reads("urn:uuid:f81d4fae-7dec-11d0-a765-00a0c91e6bf6", f))
		p(reads("f81d4fae7dec11d0a76500a0c91e6bf6", f), reads("F81D4FAE-7DEC-11D0-A765-00A0C91E6BF6", f))
		p(fails("g81d4fae-7dec-11d0-a765-00a0c91e6bf6"), fails("f81d4fae7-dec-11d0-a765-00a0c91e6bf6"), fails("f81d4fae-7dec-11d0-a765-00a0c91e6bf"))
		lex, mono, ends := 0, 0, 0
		for n := range 256 {
			u := sample(n % 16)
			v := u
			v[n/16] = byte(n % 7 * 41)
			c := u.Compare(v)
			if c == bytes.Compare(u[:], v[:]) {
				lex++
			}
			if c == strings.Compare(u.String(), v.String()) {
				mono++
			}
			if uuid.Nil().Compare(u) <= 0 && u.Compare(uuid.Max()) <= 0 {
				ends++
			}
		}
		p(lex, mono, ends)
		four, seven, up := 0, 0, 0
		for range 100 {
			if made(uuid.New(), 4) && made(uuid.NewV4(), 4) {
				four++
			}
		}
		last := uuid.Nil()
		for range 100 {
			u := uuid.NewV7()
			if made(u, 7) {
				seven++
			}
			if last.Compare(u) < 0 {
				up++
			}
			last = u
		}
		p(four, seven, up, last.Compare(uuid.Max()))
	})
}
