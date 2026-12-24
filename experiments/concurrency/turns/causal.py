# The meaning with one law more, that what was sent because of a message arrives after it: writes DIR/world.go, ir/world.go so changed, and DIR/overlay.json, with which orders.go is built and nothing of the tree is touched.
#
#   python -I -X utf8 experiments/concurrency/turns/causal.py DIR
#   go build -overlay DIR/overlay.json -o DIR/causal.exe experiments/concurrency/turns/orders.go
import json, os, sys

out = sys.argv[1]
s = open('ir/world.go', encoding='utf8').read()


def r(a, b):
    global s
    assert s.count(a) == 1, (a, s.count(a))
    s = s.replace(a, b)


r("	watch []watched\n}", "	watch []watched\n	past  []map[int]bool // by message, those sent before it that who sent it knew of\n	knows map[int]map[int]bool\n}")
r("			if len(w.links[i].sent) > 0 {\n", "			if len(w.links[i].sent) > 0 && w.first(i) {\n")
r("func (w *Processes) send(from, to int, m []cval) {\n	if w.procs[to].did == nil {\n		return\n	}\n", '''// first says no message on its way to the same process was sent before the first of link i, by who knew of it.
func (w *Processes) first(i int) bool {
	m := w.links[i].sent[0]
	past := w.past[m[len(m)-1].i.Int64()]
	for j := range w.links {
		if j != i && w.links[j].to == w.links[i].to {
			for _, x := range w.links[j].sent {
				if past[int(x[len(x)-1].i.Int64())] {
					return false
				}
			}
		}
	}
	return true
}

func (w *Processes) learn(p int, ids map[int]bool) {
	if w.knows == nil {
		w.knows = map[int]map[int]bool{}
	}
	if w.knows[p] == nil {
		w.knows[p] = map[int]bool{}
	}
	for k := range ids {
		w.knows[p][k] = true
	}
}

// numbered is m with its number after its parts, where nothing reads it.
func (w *Processes) numbered(from int, m []cval) []cval {
	id := len(w.past)
	x := map[int]bool{}
	for k := range w.knows[from] {
		x[k] = true
	}
	w.past = append(w.past, x)
	w.learn(from, map[int]bool{id: true})
	return append(append([]cval(nil), m...), intv(int64(id)))
}

func (w *Processes) send(from, to int, m []cval) {
	if w.procs[to].did == nil {
		return
	}
	m = w.numbered(from, m)
''')
r("[][]cval{args[1 : len(args)-1]}}", "[][]cval{p.w.numbered(-1000, args[1:len(args)-1])}}")
r("			m := p.waiting[p.seen]\n", "			m := p.waiting[p.seen]\n			id := int(m[len(m)-1].i.Int64())\n			p.w.learn(p.id, p.w.past[id])\n			p.w.learn(p.id, map[int]bool{id: true})\n")
r("intv(int64(p.w.begin(of, args)))", "intv(int64(func() int { q := p.w.begin(of, args); p.w.learn(q, p.w.knows[p.id]); return q }()))")
open(os.path.join(out, 'world.go'), 'w', encoding='utf8', newline='\n').write(s)
json.dump({"Replace": {os.path.abspath('ir/world.go'): os.path.abspath(os.path.join(out, 'world.go'))}}, open(os.path.join(out, 'overlay.json'), 'w'))
