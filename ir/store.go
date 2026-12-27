package ir

import (
	"bytes"
	"encoding/gob"
	"fmt"
)

// AN INSTANCE STORED IS THE ONE BUILT (instancecache-research.md §2): a function's every field, the statements' and regions'
// as they are (their fields are exported), the function's own through a mirror. The facts are the decision's answer D(f), a
// function of f that every reader recomputes where they are absent, so they are not stored; `marks` and `elemMarks` are keyed by
// a term's address, which no encoding keeps, so a function holding either is not stored (Storable). gob reads an empty map back
// as nil, so the maps that were non-nil are made again.

type storedFunc struct {
	Name         string
	Params       []V
	ParamNames   []string
	Results      []string
	Body         *Region
	Types        []string
	Taken        int
	ExactDemand  map[V]bool
	KeyStride    map[V]int
	ExactResults map[int]bool
	Undecided    int
	Unstated     bool
	Callback     string
	Internal     bool
	Pure         bool
	Final        bool
	Same         map[V]V
	Origin       []V
	PredictedE   map[V]bool
	ResultTok    []V
	Made         []bool
	Words        []bool
	Holds        []bool
	Long         map[V][2]int64
	NonNil       []string // the maps that were non-nil, made again on reading
}

// PlantStoreDropsHeld stores every statement as not Held: an instance read back then decides again what was decided, or
// counts it otherwise (TestAnInstanceReadBackIsTheOneBuilt).
var PlantStoreDropsHeld bool

// Storable says f can be stored: it holds no map keyed by a term's address.
func Storable(f *Func) bool { return len(f.marks) == 0 && len(f.elemMarks) == 0 }

// EncodeFunc is f's every field but its facts, as bytes.
func EncodeFunc(f *Func) ([]byte, error) {
	if !Storable(f) {
		return nil, fmt.Errorf("%s holds a map keyed by a term's address", f.Name)
	}
	body := f.Body
	if PlantStoreDropsHeld {
		body = cloneRegion(f.Body)
		(&Func{Body: body}).Walk(func(r *Region) {
			for i := range r.Stmts {
				r.Stmts[i].Held = false
			}
		})
	}
	s := storedFunc{Name: f.Name, Params: f.Params, ParamNames: f.ParamNames, Results: f.Results, Body: body, Types: f.Types,
		Taken: f.taken, ExactDemand: f.exactDemand, KeyStride: f.keyStride, ExactResults: f.exactResults, Undecided: f.undecided,
		Unstated: f.unstated, Callback: f.Callback, Internal: f.Internal, Pure: f.pure, Final: f.final, Same: f.same, Origin: f.origin,
		PredictedE: f.predictedE, ResultTok: f.ResultTok, Long: f.Long, Made: f.made, Words: f.words, Holds: f.holds}
	for name, nonNil := range map[string]bool{"exactDemand": f.exactDemand != nil, "keyStride": f.keyStride != nil,
		"exactResults": f.exactResults != nil, "same": f.same != nil, "predictedE": f.predictedE != nil} {
		if nonNil {
			s.NonNil = append(s.NonNil, name)
		}
	}
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(&s); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DecodeFunc is EncodeFunc's inverse, the facts absent.
func DecodeFunc(b []byte) (*Func, error) {
	var s storedFunc
	if err := gob.NewDecoder(bytes.NewReader(b)).Decode(&s); err != nil {
		return nil, err
	}
	f := &Func{Name: s.Name, Params: s.Params, ParamNames: s.ParamNames, Results: s.Results, Body: s.Body, Types: s.Types,
		taken: s.Taken, exactDemand: s.ExactDemand, keyStride: s.KeyStride, exactResults: s.ExactResults, undecided: s.Undecided,
		unstated: s.Unstated, Callback: s.Callback, Internal: s.Internal, pure: s.Pure, final: s.Final, same: s.Same, origin: s.Origin,
		predictedE: s.PredictedE, ResultTok: s.ResultTok, Long: s.Long, made: s.Made, words: s.Words, holds: s.Holds}
	if f.Body == nil {
		f.Body = &Region{}
	}
	for _, name := range s.NonNil {
		switch name {
		case "exactDemand":
			if f.exactDemand == nil {
				f.exactDemand = map[V]bool{}
			}
		case "keyStride":
			if f.keyStride == nil {
				f.keyStride = map[V]int{}
			}
		case "exactResults":
			if f.exactResults == nil {
				f.exactResults = map[int]bool{}
			}
		case "same":
			if f.same == nil {
				f.same = map[V]V{}
			}
		case "predictedE":
			if f.predictedE == nil {
				f.predictedE = map[V]bool{}
			}
		}
	}
	return f, nil
}
