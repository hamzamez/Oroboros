package ir

import "slices"

// THE ZONE IS FOUND BY A VALUE OF IT. What is assumed of differences is an entry for each two values (interval.go's assumed), and a program of long choices has thousands at once, while a body reads tens of values. Each evaluation of a body asked the
// whole zone which of its entries the body reads, for its argument (bodymemo.go): of a printer of 1,570 lines, a tenth of the compile (zone-2027-01-02). So each value has the others it stands in an entry with, and the body's own values are asked.

// putZone sets the entry of k; had says it has one.
func (a *intervals) putZone(k [2]V, x iv, had bool) {
	if a.assumed == nil {
		a.assumed = map[[2]V]iv{}
	}
	if a.others == nil {
		a.others = make([][]V, len(a.fs))
	}
	if !had && !PlantZoneUnindexed {
		a.others[k[0]] = append(a.others[k[0]], k[1])
	}
	a.assumed[k] = x
}

// dropZone takes the entry of k away. Entries go as they came, the last first, and it is sought from the end.
func (a *intervals) dropZone(k [2]V) {
	delete(a.assumed, k)
	vs := a.others[k[0]]
	for i := len(vs) - 1; i >= 0; i-- {
		if vs[i] == k[1] {
			a.others[k[0]] = slices.Delete(vs, i, i+1)
			return
		}
	}
}

// PlantZoneUnindexed has no value know what it stands in an entry with (TestTheZoneIsFoundByItsValues).
var PlantZoneUnindexed bool

// zoneOf are the entries an evaluation of info's reads, both of whose values it reaches, in one order.
func (a *intervals) zoneOf(info *bodyInfo, pend []V, reads func(V) bool) [][2]V {
	if len(a.assumed) == 0 {
		return nil
	}
	var ks [][2]V
	if PlantBodyKeyNoZone {
		for k := range a.assumed {
			ks = append(ks, k)
		}
	} else {
		mine := info.reading(len(a.fs))
		of := func(v V) {
			for _, w := range a.others[v] {
				if reads(w) {
					ks = append(ks, [2]V{v, w})
				}
			}
		}
		for _, v := range info.cone {
			of(v)
		}
		for _, v := range info.defs {
			of(v)
		}
		for _, v := range pend {
			if mine[v>>6]&(1<<(v&63)) == 0 {
				of(v)
			}
		}
	}
	slices.SortFunc(ks, func(x, y [2]V) int {
		if x[0] != y[0] {
			return int(x[0]) - int(y[0])
		}
		return int(x[1]) - int(y[1])
	})
	return ks
}
