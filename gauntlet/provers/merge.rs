use vstd::prelude::*;
verus! {
pub open spec fn le(c: spec_fn(i64, i64) -> int, x: i64, y: i64) -> bool { c(x, y) <= 0 }
pub open spec fn preorder(c: spec_fn(i64, i64) -> int) -> bool {
    &&& forall|x: i64, y: i64| #[trigger] le(c, x, y) || le(c, y, x)
    &&& forall|x: i64, y: i64, z: i64| #[trigger] le(c, x, y) && #[trigger] le(c, y, z) ==> le(c, x, z)
}

fn merge<F: Fn(i64, i64) -> i64>(x: &Vec<i64>, y: &Vec<i64>, f: F, Ghost(c): Ghost<spec_fn(i64, i64) -> int>) -> (b: Vec<i64>)
    requires
        preorder(c),
        forall|u: i64, v: i64| f.requires((u, v)),
        forall|u: i64, v: i64, r: i64| f.ensures((u, v), r) ==> r == c(u, v),
        x.len() + y.len() <= usize::MAX,
        forall|p: int, q: int| 0 <= p <= q < x.len() ==> le(c, x[p], x[q]),
        forall|p: int, q: int| 0 <= p <= q < y.len() ==> le(c, y[p], y[q]),
    ensures
        b.len() == x.len() + y.len(),
        forall|p: int, q: int| 0 <= p <= q < b.len() ==> le(c, b[p], b[q]),
{
    let n = x.len() + y.len();
    let mut b: Vec<i64> = vec![0; n];
    let mut i: usize = 0;
    let mut j: usize = 0;
    while i < x.len() || j < y.len()
        invariant
            preorder(c),
            forall|u: i64, v: i64| f.requires((u, v)),
            forall|u: i64, v: i64, r: i64| f.ensures((u, v), r) ==> r == c(u, v),
            i <= x.len(), j <= y.len(), n == x.len() + y.len(), b.len() == n,
            forall|p: int, q: int| 0 <= p <= q < x.len() ==> le(c, x[p], x[q]),
            forall|p: int, q: int| 0 <= p <= q < y.len() ==> le(c, y[p], y[q]),
            forall|p: int, q: int| 0 <= p <= q < i + j ==> le(c, b[p], b[q]),
            forall|p: int, s: int| 0 <= p < i + j && i <= s < x.len() ==> le(c, b[p], x[s]),
            forall|p: int, s: int| 0 <= p < i + j && j <= s < y.len() ==> le(c, b[p], y[s]),
        decreases x.len() - i + y.len() - j,
    {
        if i < x.len() && (j >= y.len() || f(x[i], y[j]) <= 0) {
            proof { if j < y.len() { assert(le(c, x[i as int], y[j as int])); } }
            let ghost was = b@;
            b.set(i + j, x[i]);
            proof {
                assert forall|p: int, s: int| 0 <= p <= i + j && j <= s < y.len() implies le(c, b[p], y[s]) by {
                    if p == i + j { assert(le(c, x[i as int], y[j as int])); assert(le(c, y[j as int], y[s])); } else { assert(b[p] == was[p]); }
                }
                assert forall|p: int, s: int| 0 <= p <= i + j && i <= s < x.len() implies le(c, b[p], x[s]) by {
                    if p < i + j { assert(b[p] == was[p]); }
                }
                assert forall|p: int, q: int| 0 <= p <= q < i + j + 1 implies le(c, b[p], b[q]) by {
                    assert(b[p] == if p == i + j { x[i as int] } else { was[p] });
                    if q == i + j && p < q { assert(le(c, was[p], x[i as int])); }
                }
            }
            i = i + 1;
        } else {
            proof { if i < x.len() { assert(!le(c, x[i as int], y[j as int])); } }
            let ghost was = b@;
            b.set(i + j, y[j]);
            proof {
                assert forall|p: int, s: int| 0 <= p <= i + j && i <= s < x.len() implies le(c, b[p], x[s]) by {
                    if p == i + j { assert(le(c, y[j as int], x[i as int])); assert(le(c, x[i as int], x[s])); } else { assert(b[p] == was[p]); }
                }
                assert forall|p: int, s: int| 0 <= p <= i + j && j <= s < y.len() implies le(c, b[p], y[s]) by {
                    if p < i + j { assert(b[p] == was[p]); }
                }
                assert forall|p: int, q: int| 0 <= p <= q < i + j + 1 implies le(c, b[p], b[q]) by {
                    assert(b[p] == if p == i + j { y[j as int] } else { was[p] });
                    if q == i + j && p < q { assert(le(c, was[p], y[j as int])); }
                }
            }
            j = j + 1;
        }
    }
    b
}
fn main() {}
}
