package llvm

import (
	"fmt"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// A HOST STRUCT'S CELL (llvm.md §6b, ADR 0128 items 9–11).
//
// Its value is its leaves, in the record view's canonical order, and its
// reference is a region laid out by the struct's C definition (emit.Layout):
// `alloca [N x i8], align A`, zero filled, so padding is 0 and an encoding is
// a function of the record. Each leaf at offset o is written and read at its C
// type through `getelementptr i8, ptr %c, i64 o`, aligned min(A, o & −o): the
// region is A-aligned and o's lowest set bit is the largest power of two the
// field's address is known to keep (records-research §3.2's corollary), so a
// larger `align` would be a claim no proof stands behind.

// isCStruct reports a C type with a layout.
func (p *printer) isCStruct(ty string) bool {
	if ty == "" {
		return false
	}
	_, _, ok := p.tg.CStruct(ty)
	return ok
}

// leafAlign is min(A, o & −o), A when o is 0.
func leafAlign(a, o int64) int64 {
	if o == 0 {
		return a
	}
	if lb := o & -o; lb < a {
		return lb
	}
	return a
}

// PlantCStringHeader passes a C string field's string itself, its length
// first, where C reads its bytes: RegisterClassA registers a class under
// another name, which UnregisterClassA then cannot find.
var PlantCStringHeader bool

// PlantNoDeterminedSize leaves a determined size unwritten, the zero fill's 0:
// GlobalMemoryStatusEx must refuse a MEMORYSTATUSEX whose dwLength is 0.
var PlantNoDeterminedSize bool

// PlantNoDeterminedLength leaves a determined length unwritten, the zero
// fill's 0: GetMenuItemInfoA then copies no text into a buffer of capacity 0.
var PlantNoDeterminedLength bool

// PlantStructUnread reads a struct cell's leaves from a fresh zeroed region,
// as if the host's write were lost: TestAStructIsWrittenByTheHost must see
// GetClientRect's desktop come back 0 by 0.
var PlantStructUnread bool

// PlantLeafAlignNatural states each leaf's natural alignment, its size, where
// the layout proves only min(A, o & −o): FINDTEXTEXA's pointer at offset 8
// under pack(4) would claim 8.
var PlantLeafAlignNatural bool

// structCell prints a struct cell's statement, or reports it is not one.
func (p *printer) structCell(s *ir.Stmt) bool {
	switch {
	case (s.Op == ir.OCellRef || s.Op == ir.OCellFresh) && p.isCStruct(s.Type):
		lay, err := p.tg.Layout(s.Type)
		if err != nil {
			p.fail("%v", err)
			return true
		}
		c := "%" + p.fresh("st")
		p.allocas = append(p.allocas, fmt.Sprintf("  %s = alloca [%d x i8], align %d", c, lay.Extent, lay.Align))
		p.line("store [%d x i8] zeroinitializer, ptr %s, align %d", lay.Extent, c, lay.Align)
		// A NESTED STRUCT'S ADDRESS (ADR 0136 item 2), in the region after the
		// struct, whether the host reads the cell or only fills it
		for _, k := range lay.Ptrs {
			if PlantNestedUnpointed {
				break
			}
			to, g := "%"+p.fresh("c"), "%"+p.fresh("f")
			p.line("%s = getelementptr i8, ptr %s, i64 %d", to, c, k.To)
			p.line("%s = getelementptr i8, ptr %s, i64 %d", g, c, k.Offset)
			p.line("store ptr %s, ptr %s, align %d", to, g, leafAlign(lay.Align, k.Offset))
		}
		// THE FIELDS THE DECLARATION DETERMINES (Theorem F): a size is the
		// layout's N, written whether the host reads the cell or only fills it
		// (GlobalMemoryStatusEx reads dwLength before it writes); a 0 is the
		// zero fill's.
		for _, k := range lay.Consts {
			if PlantNoDeterminedSize {
				break
			}
			g := "%" + p.fresh("f")
			p.line("%s = getelementptr i8, ptr %s, i64 %d", g, c, k.Offset)
			p.line("store %s %d, ptr %s, align %d", k.LL, k.Value, g, leafAlign(lay.Align, k.Offset))
		}
		if s.Op == ir.OCellRef {
			if len(s.Args) != len(lay.Leaves) {
				p.fail("a struct cell written with %d values, and %s has %d leaves", len(s.Args), core.ShowSet(s.Type), len(lay.Leaves))
				return true
			}
			vals := make([]string, len(lay.Leaves))
			for j, lf := range lay.Leaves {
				v := p.val(s.Args[j])
				vals[j] = v
				if lf.Inline > 0 {
					// an inline array: the copy's bytes into the struct itself
					if !PlantInlineUnwritten {
						p.bytes(v, 8, c, lf.Offset, lf.Inline)
					}
					continue
				}
				if lf.Elems {
					// a table field (ADR 0136 item 1): the bytes of its copy, after
					// its length (llvm.md §4)
					r := "%" + p.fresh("c")
					p.line("%s = getelementptr inbounds i8, ptr %s, i64 8", r, v)
					v = r
				}
				if lf.CStr && !PlantCStringHeader {
					// a C string field: the string's bytes, after its length
					// (llvm.md §4), as a C-string parameter's (§6a)
					r := "%" + p.fresh("c")
					p.line("%s = getelementptr inbounds i8, ptr %s, i64 8", r, v)
					v = r
				}
				if lf.Trunc {
					r := "%" + p.fresh("c")
					p.line("%s = trunc i64 %s to %s", r, v, lf.LL)
					v = r
				}
				g := "%" + p.fresh("f")
				p.line("%s = getelementptr i8, ptr %s, i64 %d", g, c, lf.Offset)
				p.line("store %s %s, ptr %s, align %d", lf.LL, v, g, p.alignOf(lay.Align, lf))
			}
			// A DETERMINED LENGTH (ADR 0136 item 1): its table's, the header's
			// i64, claimed inside the field's C type at the call (core/outcell.go)
			for _, k := range lay.Lens {
				if PlantNoDeterminedLength {
					break
				}
				n := "%" + p.fresh("c")
				p.line("%s = load i64, ptr %s, align 8", n, vals[k.Of])
				if k.LL != "i64" {
					r := "%" + p.fresh("c")
					p.line("%s = trunc i64 %s to %s", r, n, k.LL)
					n = r
				}
				g := "%" + p.fresh("f")
				p.line("%s = getelementptr i8, ptr %s, i64 %d", g, c, k.Offset)
				p.line("store %s %s, ptr %s, align %d", k.LL, n, g, leafAlign(lay.Align, k.Offset))
			}
		}
		p.line("%%v%d = getelementptr i8, ptr %s, i64 0", s.Res[0], c)
		return true
	case s.Op == ir.OCellGet && s.Lit != nil:
		st := core.CellElem(p.f.Types[p.pl.Res(s.Args[0])])
		lay, err := p.tg.Layout(st)
		if err != nil {
			p.fail("%v", err)
			return true
		}
		j := int(s.Lit.Int)
		if j < 0 || j >= len(lay.Leaves) {
			p.fail("leaf %d of %s, which has %d", j, core.ShowSet(st), len(lay.Leaves))
			return true
		}
		lf := lay.Leaves[j]
		if lf.CStr {
			p.fail("a C string read back from a struct is ADR 0091's C string into ours, not built")
			return true
		}
		from := p.val(s.Args[0])
		if PlantStructUnread {
			// the planted fault: a fresh zeroed region, not the one the host wrote
			from = "%" + p.fresh("lost")
			p.allocas = append(p.allocas, fmt.Sprintf("  %s = alloca [%d x i8], align %d", from, lay.Extent, lay.Align))
			p.line("store [%d x i8] zeroinitializer, ptr %s, align %d", lay.Extent, from, lay.Align)
		}
		if lf.Elems {
			// A TABLE FIELD IS READ BACK AS ITS COPY (ADR 0136 item 1): the
			// pointer is the layout's, not data, so the table is the one at the
			// region the layout chose, the copy the reference was written with,
			// whatever the host left in the field. The read stays opaque on the
			// IR, so the host's writes into the copy are never assumed away.
			// Loaded from the field, a host that rewrites the pointer
			// (GetMenuItemInfoA with cch 0) handed the program its own address.
			ref := p.structRef(s.Args[0])
			if ref == nil || j >= len(ref.Args) || PlantTableFieldPointerRead {
				g := "%" + p.fresh("f")
				p.line("%s = getelementptr i8, ptr %s, i64 %d", g, from, lf.Offset)
				r := "%" + p.fresh("c")
				p.line("%s = load ptr, ptr %s, align %d", r, g, p.alignOf(lay.Align, lf))
				p.line("%%v%d = getelementptr inbounds i8, ptr %s, i64 -8", s.Res[0], r)
				return true
			}
			if lf.Inline > 0 && !PlantInlineUnread {
				// the host wrote the struct's own bytes: into the copy, whose
				// length is the declarator's
				p.bytes(from, lf.Offset, p.val(ref.Args[j]), 8, lf.Inline)
			}
			p.line("%%v%d = getelementptr i8, ptr %s, i64 0", s.Res[0], p.val(ref.Args[j]))
			return true
		}
		g := "%" + p.fresh("f")
		p.line("%s = getelementptr i8, ptr %s, i64 %d", g, from, lf.Offset)
		if !lf.Trunc {
			p.line("%%v%d = load %s, ptr %s, align %d", s.Res[0], lf.LL, g, p.alignOf(lay.Align, lf))
			return true
		}
		r := "%" + p.fresh("c")
		p.line("%s = load %s, ptr %s, align %d", r, lf.LL, g, p.alignOf(lay.Align, lf))
		ext := "zext"
		if lf.Signed {
			ext = "sext"
		}
		p.line("%%v%d = %s %s %s to i64", s.Res[0], ext, lf.LL, r)
		return true
	}
	return false
}

// PlantNestedUnpointed leaves a nested struct's pointer null: the host then writes
// nothing the program reads back (TestANestedStructByPointer).
var PlantNestedUnpointed bool

// PlantInlineUnwritten leaves an inline array's bytes out of the struct the host
// reads, and PlantInlineUnread leaves what the host wrote out of the table read
// back (TestAnInlineArrayIsTheStructsOwn).
var PlantInlineUnwritten, PlantInlineUnread bool

// bytes copies n bytes from a + ao to b + bo, words first: a struct's inline
// array is a constant number of them, and nothing links a memcpy (llvm.md §2).
func (p *printer) bytes(a string, ao int64, b string, bo, n int64) {
	for i := int64(0); i < n; {
		w := int64(8)
		for w > n-i {
			w /= 2
		}
		f, v, t := "%"+p.fresh("c"), "%"+p.fresh("c"), "%"+p.fresh("c")
		p.line("%s = getelementptr i8, ptr %s, i64 %d", f, a, ao+i)
		p.line("%s = load i%d, ptr %s, align 1", v, 8*w, f)
		p.line("%s = getelementptr i8, ptr %s, i64 %d", t, b, bo+i)
		p.line("store i%d %s, ptr %s, align 1", 8*w, v, t)
		i += w
	}
}

// structRef is the statement that made a struct cell's reference v, or nil.
func (p *printer) structRef(v ir.V) *ir.Stmt {
	var found *ir.Stmt
	p.f.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == ir.OCellRef && s.Type != "" && len(s.Res) == 1 && s.Res[0] == v {
				found = s
			}
		}
	})
	return found
}

// PlantTableFieldPointerRead reads a table field back through the pointer the
// struct holds after the call: a host that rewrites it hands the program
// another region (TestATableFieldIsCopiedWithItsStruct, cch 0).
var PlantTableFieldPointerRead bool

func (p *printer) alignOf(a int64, lf emit.LeafLayout) int64 {
	if PlantLeafAlignNatural {
		// the fault: the scalar's own size, as if every field kept it
		return map[string]int64{"i8": 1, "i16": 2, "i32": 4, "i64": 8, "ptr": 8}[lf.LL]
	}
	return leafAlign(a, lf.Offset)
}
