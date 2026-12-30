package emit

// WHAT A DECLARATION SAYS OF A PARAMETER IS SAID OF ITS PLACE, and a declaration derived from it, at a segment of a table, has others: at(i) is where the i-th parameter is in the derived one. Every
// claim is carried along at, all of them here: with some moved and some not, HttpCreateRequestQueue at a segment of its name said that its flags' place was given, and a queue that was never
// closed was accepted (places-2026-12-27). TestEveryPlaceOfAPrimIsMoved asks that a field of Prim that holds places be here, or be said to hold none.
func (q Prim) movedTo(at func(int) int) Prim {
	v := q
	each := func(xs []int) []int {
		var out []int
		for _, x := range xs {
			if x >= 0 { // −1 says of an arrow's parameter that it is of no table
				x = at(x)
			}
			out = append(out, x)
		}
		return out
	}
	v.Value, v.COf = at(q.Value), at(q.COf)
	if q.CellList >= 0 {
		v.CellList = at(q.CellList)
	}
	v.InStructs, v.ByValue, v.Outs, v.OutOpts, v.OptArgs, v.CellParams = each(q.InStructs), each(q.ByValue), each(q.Outs), each(q.OutOpts), each(q.OptArgs), each(q.CellParams)
	v.Over, v.CallsLen = keysTo(q.Over, at, each), keysTo(q.CallsLen, at, each)
	v.Kept, v.InTurn, v.Takes, v.Alone = keysTo(q.Kept, at, nil), keysTo(q.InTurn, at, nil), keysTo(q.Takes, at, nil), keysTo(q.Alone, at, nil)
	v.Holding = keysTo(q.Holding, at, nil) // each its component of the answer, which stays
	v.Rows = keysTo(q.Rows, at, nil)
	v.OutNew, v.OutWhen, v.Unions = keysTo(q.OutNew, at, nil), keysTo(q.OutWhen, at, nil), keysTo(q.Unions, at, nil)
	v.InPlace = nil
	for _, ip := range q.InPlace {
		v.InPlace = append(v.InPlace, InPlace{Result: ip.Result, Arg: at(ip.Arg)})
	}
	v.Objs = nil
	for _, o := range q.Objs {
		o.At = each(o.At)
		v.Objs = append(v.Objs, o)
	}
	if PlantPlacesUnmoved {
		v.COf, v.OutOpts, v.CellParams, v.CellList, v.Kept, v.InTurn = q.COf, q.OutOpts, q.CellParams, q.CellList, q.Kept, q.InTurn
		v.Takes, v.Alone, v.Holding, v.OutNew, v.OutWhen = q.Takes, q.Alone, q.Holding, q.OutNew, q.OutWhen
	}
	return v
}

// keysTo is m with each key where at puts it, and its values with to.
func keysTo[T any](m map[int]T, at func(int) int, to func(T) T) map[int]T {
	if m == nil {
		return nil
	}
	out := map[int]T{}
	for k, x := range m {
		if to != nil {
			x = to(x)
		}
		out[at(k)] = x
	}
	return out
}

// PlantPlacesUnmoved leaves at the places they had the eleven that a segment's rewriting did not move (TestEveryPlaceOfAPrimIsMoved, TestWhatASegmentsCallGivesIsOwed).
var PlantPlacesUnmoved bool
