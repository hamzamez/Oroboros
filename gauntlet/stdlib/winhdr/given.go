package winhdr

import (
	"slices"
	"strings"
)

// A RECORD THAT HOLDS THE ADDRESS OF A TABLE, GIVEN (winthirteen-2026-12-27). `CRYPT_INTEGER_BLOB { DWORD cbData; BYTE *pbData; }` with SAL's `_Field_size_bytes_(cbData)` on pbData is a table b as the pair (len(b), &b): the pair says no more than b
// does, so a program gives b, and the layout writes both. It is what a block's record is told by (there, freed.go), read the other way: there the host has the pair and a program the table, here a program the table and the host the pair.
//
// T_given is T with each of its addresses in place: a table where the header, or a person's `bytes F N`, ties it to a count beside it, which is then the layout's; a text where it is a C string; a record that is given in its turn; and 0 where a person says `zero`.
// Where one address is none of these, T is not given, and the reason is what it was.
// `_In_` says that the host does not write the record, and nothing of the tables it points at, nor how long either is kept: a function is given a T_given only where a person read `reads P`, that the host reads what P holds in the call, writes none of it and keeps none of it.

// giveMode is the mode of leaves in which a record's addresses are what a program gives.
const giveMode = "given"

// tableOf is the count, a field of the record, that ties field f to so many bytes, or nothing.
func (m *Model) tableOf(c class, rec *Rec, f Param) string {
	k := m.classOf(f.Type)
	if k.K != cPtr {
		return ""
	}
	to := m.classOf(k.To)
	count, bytes, _ := fieldSize(f.SAL)
	for _, a := range m.claimsOf(c.Mod+"."+c.Name, "bytes") {
		if n, by, ok := strings.Cut(a, " "); ok && n == f.Name {
			count, bytes = by, true
		}
	}
	if count == "" || !(to.K == cVoid && bytes || to.K == cInt && to.Size.S == 1) {
		return ""
	}
	if slices.ContainsFunc(rec.Fields, func(x Param) bool { q := m.classOf(x.Type); return x.Name == count && q.K == cInt }) {
		return count
	}
	return ""
}

// countOf is the table whose length field f of a record is, or nothing; one that counts two tables is neither's.
func (m *Model) countOf(c class, rec *Rec, f Param) string {
	at := ""
	for _, x := range rec.Fields {
		if m.tableOf(c, rec, x) == f.Name {
			if at != "" {
				out("its %s counts two tables", f.Name)
			}
			at = x.Name
		}
	}
	return at
}

// given declares T_given and is its name, or nothing where no program can give a T.
func (m *Model) given(c class) string {
	key, name := c.Mod+"."+c.Name, c.Name+"_"+giveMode
	if done, ok := m.gives[key]; ok {
		return done
	}
	m.gives[key] = ""
	rec := m.R.Recs[c.Tag]
	if rec == nil || rec.Union || m.Hand[c.Mod].has(name) != "" {
		return ""
	}
	if why := catch(func() {
		l := m.layout(c.Tag)
		if l.err != nil || m.differs[c.Tag] {
			out("its layout is not known")
		}
		as := c
		as.Name = name
		m.CPath[c.Mod+"."+name], m.CName[c.Mod+"."+name] = m.CPath[key], m.CName[key]
		m.set(c.Mod, name, m.layoutText(as, m.leaves(c, rec, l, [2]int{}, giveMode, map[string]bool{}, ""), l))
	}); why != "" {
		return ""
	}
	m.gives[key] = name
	return name
}
