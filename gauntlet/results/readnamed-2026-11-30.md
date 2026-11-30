# A read named before a store: 2026-11-30

The book's finding 175: correct programs refused, and for reasons not theirs.

    r = m[5]           // the map's read, an option
    m[5] := 2
    case r { … }       // refused: "5 < len(m) does not follow"

and its neighbour, met writing the test, `p = t[0]; t[0] := (5, 6); (a, b) = p` over a buffer of tuples, refused as a closure.

## 1. The algebra

A read that a store follows is bound where it is written, (let (m 5) (fn (r) B)) (ADR 0010, readorder). Its value is a
product, the option's tag and payload or the tuple's components, and a product has no one name: it is known by its
eliminations (η, ADR 0042). So the let of it **is** the elimination,

    (let (m 5) (fn (r) B))   =   ((m 5) (fn (ē) B[r := λk. k ē])),

the read in its own place, each use of r by β the components. It is decided by the use: some occurrence of r in B is applied
to a λ of two or more names, which nothing but a product is.

For a buffer of tuples the elimination is the continuation applied to its projections, a redex, and **a redex's
arguments are evaluated before its body**, as a let's value is. The linearity check walked the body first and found the
buffer read after the store that follows the read.

## 2. Faults

`emit.PlantReadNamedWhole`, `emit.PlantRedexBodyFirst`, each refused by its reason; three programs run on four targets
(`cmd/build/readnamed_test.go`).

## Paid and bought

| | |
|---|---|
| bought | a map's and a tuple's read kept across a store |
| refusals | fewer |
| emitted text | none of the corpus's |
| compiler | 100 lines |
