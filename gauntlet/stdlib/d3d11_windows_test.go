package stdlib

import (
	"bytes"
	"math"
	"syscall"
	"unsafe"
)

// Two of TestWhatIsLentMayBeTakenAway's cases: Direct3D's. Their pages say of UpdateSubresource alone that what it is given is copied.

// method calls the one at a place of an object's table.
//
//go:uintptrescapes
func method(p ptr, place int, a ...uintptr) uintptr {
	table := *(*ptr)(p)
	f := *(*uintptr)(unsafe.Add(table, uintptr(place)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(f, append([]uintptr{uintptr(p)}, a...)...)
	return r
}

// compiledText is D3DCompile's code and what it says of a text, taken away before either is read, or not.
func compiledText(entry, model, src string, take bool) (code, said []byte) {
	text, gone := lentPage([]byte(src))
	name, gone1 := lentPage([]byte(entry))
	as, gone2 := lentPage([]byte(model))
	file, gone3 := lentPage([]byte("a.hlsl")) // without one, what is said names the text's address
	var c, m ptr
	w32("d3dcompiler_47", "D3DCompile", text, uintptr(len(src)), file, 0, 0, name, as, 0, 0, uintptr(ptr(&c)), uintptr(ptr(&m)))
	if take {
		gone()
		gone1()
		gone2()
		gone3()
	}
	blob := func(p ptr) []byte {
		if p == nil {
			return nil
		}
		b := make([]byte, method(p, 4))
		w32("ntdll", "RtlMoveMemory", uintptr(ptr(&b[0])), method(p, 3), uintptr(len(b)))
		return b
	}
	return blob(c), blob(m)
}

// compiledOfAPage is whether the code and what is said are what they are with the text left where it is, of a text that is right, one that is wrong and one that is warned of.
func compiledOfAPage() bool {
	for _, src := range []string{"float4 ps(float4 colour : COLOUR) : SV_TARGET { return colour; }", "float4 ps() : SV_TARGET { return wrong; }", "float4 ps() : SV_TARGET { int i = 1.5; return i; }"} {
		code, said := compiledText("ps", "ps_4_0", src, false)
		c, m := compiledText("ps", "ps_4_0", src, true)
		if code == nil && said == nil || !bytes.Equal(c, code) || !bytes.Equal(m, said) {
			return false
		}
	}
	return true
}

// drawnOfAPage is whether a picture is the one asked for, and an object's private data what was given, where all that the device's methods were given is taken away before anything is drawn: the shaders' code, the input layout's record and
// the name it points to, a buffer's description and its first numbers, the textures' descriptions, and the data.
func drawnOfAPage() bool {
	var goes []func()
	page := func(b []byte) uintptr {
		p, gone := lentPage(b)
		goes = append(goes, gone)
		return p
	}
	words := func(ws ...uint32) uintptr { return page(unsafe.Slice((*byte)(ptr(&ws[0])), 4*len(ws))) }
	vs, _ := compiledText("vs", "vs_4_0", "float4 vs(float2 p : PLACE) : SV_POSITION { return float4(p, 0, 1); }", false)
	ps, _ := compiledText("ps", "ps_4_0", "float4 ps() : SV_TARGET { return float4(1, 0, 1, 1); }", false)
	var dev, ctx ptr
	w32("d3d11", "D3D11CreateDevice", 0, 5, 0, 0, 0, 0, 7, uintptr(ptr(&dev)), 0, uintptr(ptr(&ctx)))
	if vs == nil || ps == nil || dev == nil || ctx == nil {
		return false
	}
	made := func(place int, a ...uintptr) ptr {
		var p ptr
		if method(dev, place, append(a, uintptr(ptr(&p)))...); p == nil {
			panic(place)
		}
		return p
	}
	f := math.Float32bits
	corners := uint64(words(f(-1), f(1), f(3), f(1), f(-1), f(-3))) // the whole picture is inside
	buffer := made(3, words(24, 0, 1, 0, 0, 0), words(uint32(corners), uint32(corners>>32), 0, 0))
	name := uint64(page([]byte("PLACE")))
	layout := made(11, words(uint32(name), uint32(name>>32), 0, 16, 0, 0, 0, 0), 1, page(vs), uintptr(len(vs)))
	vertex, pixel := made(12, page(vs), uintptr(len(vs)), 0), made(15, page(ps), uintptr(len(ps)), 0)
	target := made(5, words(4, 4, 1, 1, 87, 1, 0, 0, 32, 0, 0), 0)
	staging := made(5, words(4, 4, 1, 1, 87, 1, 0, 3, 0, 0x20000, 0), 0)
	view := made(9, uintptr(target), 0)
	guid, data := []uint32{1, 2, 3, 4}, []byte("what it is called")
	method(dev, 35, words(guid...), uintptr(len(data)), page(data))
	for _, gone := range goes {
		gone()
	}
	got, n := make([]byte, 64), uint32(64)
	if method(dev, 34, uintptr(ptr(&guid[0])), uintptr(ptr(&n)), uintptr(ptr(&got[0]))); n > 64 || !bytes.Equal(got[:n], data) {
		return false
	}
	stride, offset, port := uint32(8), uint32(0), []uint32{0, 0, f(4), f(4), 0, f(1)}
	method(ctx, 17, uintptr(layout))
	method(ctx, 18, 0, 1, uintptr(ptr(&buffer)), uintptr(ptr(&stride)), uintptr(ptr(&offset)))
	method(ctx, 24, 4)
	method(ctx, 11, uintptr(vertex), 0, 0)
	method(ctx, 9, uintptr(pixel), 0, 0)
	method(ctx, 44, 1, uintptr(ptr(&port[0])))
	method(ctx, 33, 1, uintptr(ptr(&view)), 0)
	method(ctx, 13, 3, 0)
	method(ctx, 47, uintptr(staging), uintptr(target))
	var at struct {
		rows       uintptr
		pitch, all uint32
	}
	if method(ctx, 14, uintptr(staging), 0, 1, 0, uintptr(ptr(&at))); at.rows == 0 {
		return false
	}
	for y := range uintptr(4) {
		row := make([]byte, 16)
		w32("ntdll", "RtlMoveMemory", uintptr(ptr(&row[0])), at.rows+y*uintptr(at.pitch), 16)
		if !bytes.Equal(row, bytes.Repeat([]byte{255, 0, 255, 255}, 4)) {
			return false
		}
	}
	return true
}
