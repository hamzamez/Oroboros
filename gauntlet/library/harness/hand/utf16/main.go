// utf16 by hand: a text's bytes made units of 16 bits and the units bytes, and both back (oro/utf16.oro).
package main

import "library/hand/bench"

func encode(s string) []uint16 {
	u := make([]uint16, len(s))
	p := 0
	for i := 0; i < len(s); {
		b := uint32(s[i])
		switch {
		case b < 0x80:
			u[p] = uint16(b)
			i++
		case b >= 0xF0:
			c := (b&7<<18 | uint32(s[i+1])&63<<12 | uint32(s[i+2])&63<<6 | uint32(s[i+3])&63) - 0x10000
			u[p], u[p+1] = uint16(0xD800+c>>10), uint16(0xDC00+c&1023)
			i += 4
			p++
		case b >= 0xE0:
			u[p] = uint16(b&15<<12 | uint32(s[i+1])&63<<6 | uint32(s[i+2])&63)
			i += 3
		default:
			u[p] = uint16(b&31<<6 | uint32(s[i+1])&63)
			i += 2
		}
		p++
	}
	return u[:p]
}

func decode(u []uint16) (string, bool) {
	b := make([]byte, 0, 3*len(u))
	for i := 0; i < len(u); i++ {
		c := uint32(u[i])
		switch {
		case c < 0x80:
			b = append(b, byte(c))
		case c < 0x800:
			b = append(b, byte(0xC0|c>>6), byte(0x80|c&63))
		case c < 0xD800 || c > 0xDFFF:
			b = append(b, byte(0xE0|c>>12), byte(0x80|c>>6&63), byte(0x80|c&63))
		case c <= 0xDBFF && i+1 < len(u) && u[i+1]>>10 == 0x37:
			i++
			c = 0x10000 + (c-0xD800)<<10 + uint32(u[i]) - 0xDC00
			b = append(b, byte(0xF0|c>>18), byte(0x80|c>>12&63), byte(0x80|c>>6&63), byte(0x80|c&63))
		default:
			return "", false
		}
	}
	return string(b), true
}

func main() { bench.Units(encode, decode) }
