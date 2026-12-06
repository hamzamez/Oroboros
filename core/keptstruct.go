package core

import (
	"strconv"
	"strings"
)

// A STRUCT THE HOST KEEPS THE ADDRESS OF (ADR 0191, views-finish-research §4: FindTextA keeps &fr, writes the
// text into fr's buffer as the user types, and posts the window a message that carries &fr).
//
// THE ALGEBRA. `fr ∈ T inout kept` is {fr ↦ _} F {emp}: the view is taken and not given back, so the memory must
// outlive every message, and it is the entry point's own block's, as a kept function's state is (core/kept.go,
// Theorem 1): one, static, ADR 0133's slot. What is new is that the host reads and writes the slot too, so the slot
// is held AS THE HOST HOLDS IT: T's C layout (Theorem L), its determined fields the layout's, its buffers static. A
// slot's leaf is then a load or a store at the layout's offset, an Option's section and retraction (ADR 0164), and a
// table field's read its copy, a value, since what the host writes next is another.
//
// THE PROTOCOL NEEDS NO EPOCH. The host runs inside a call the program makes (Theorem L of the window note): every
// write of the host's is inside one, and a slot's read is an effect in program order, so what a read finds is what the
// last call left. A field the program writes is written in place, and the rest of the struct is as it was.

// SAddrName is a slot's address, (#saddr (#sref N)), at a parameter the host keeps.
const SAddrName = "#saddr"

// hostMark separates a host slot's name from its C type and its tables' lengths: the name carries both, so a
// program reprints from its text alone (ADR 0038).
const hostMark = "@"

// IsHostSlot says slot n is held in a C struct's layout.
func IsHostSlot(n string) bool { return strings.Contains(n, hostMark) }

// HostSlotName is slot n's primitive op of the whole struct: its address or its constants' store.
func HostSlotName(n, op string) string { return n + "~0~" + op }

// HostSlot reads a host slot's name: its C type, and by leaf each table's length.
func HostSlot(n string) (ctype string, lens map[int]int64, ok bool) {
	parts := strings.Split(n, hostMark)
	if len(parts) != 3 {
		return "", nil, false
	}
	lens = map[int]int64{}
	for _, f := range strings.Split(parts[2], "_") {
		if f == "" {
			continue
		}
		a, b, _ := strings.Cut(f, ".")
		j, e1 := strconv.Atoi(a)
		l, e2 := strconv.ParseInt(b, 10, 64)
		if e1 != nil || e2 != nil {
			return "", nil, false
		}
		lens[j] = l
	}
	return parts[1], lens, true
}

// tableMark separates a program slot's name from the lengths of its tables, `main~slot1=1.128`, as hostMark does a host
// slot's: a table [0, N) → V is N cells, so a leaf that is one is N of them, and N is in the name, which an IR file's calls carry.
const tableMark = "="

// SlotTables are the lengths of slot n's tables, by leaf.
func SlotTables(n string) map[int]int64 {
	if _, lens, ok := HostSlot(n); ok {
		return lens
	}
	_, ls, ok := strings.Cut(n, tableMark)
	if !ok {
		return nil
	}
	_, lens, _ := HostSlot("x" + hostMark + "x" + hostMark + strings.ReplaceAll(ls, ":", "."))
	return lens
}

// IsTableSlot says slot n has a table among its leaves.
func IsTableSlot(n string) bool { return strings.Contains(n, tableMark) }
