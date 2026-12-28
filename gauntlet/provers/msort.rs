use vstd::prelude::*;
verus! {
pub open spec fn le(c: spec_fn(i64, i64) -> int, x: i64, y: i64) -> bool { c(x, y) <= 0 }
pub open spec fn preorder(c: spec_fn(i64, i64) -> int) -> bool {
    &&& forall|x: i64, y: i64| #[trigger] le(c, x, y) || le(c, y, x)
    &&& forall|x: i64, y: i64, z: i64| #[trigger] le(c, x, y) && #[trigger] le(c, y, z) ==> le(c, x, z)
}

fn merge_runs<F: Fn(i64, i64) -> i64>(a: &Vec<i64>, b: &mut Vec<i64>, lo: usize, mid: usize, hi: usize, f: &F, Ghost(c): Ghost<spec_fn(i64, i64) -> int>)
    requires
        preorder(c),
        forall|u: i64, v: i64| f.requires((u, v)),
        forall|u: i64, v: i64, r: i64| f.ensures((u, v), r) ==> r == c(u, v),
        lo <= mid <= hi <= a.len(), old(b).len() == a.len(),
        forall|p: int, q: int| lo <= p <= q < mid ==> le(c, a[p], a[q]),
        forall|p: int, q: int| mid <= p <= q < hi ==> le(c, a[p], a[q]),
    ensures
        final(b).len() == old(b).len(),
        forall|k: int| 0 <= k < lo || hi <= k < final(b).len() ==> final(b)[k] == old(b)[k],
        forall|p: int, q: int| lo <= p <= q < hi ==> le(c, final(b)[p], final(b)[q]),
{
    let mut i = lo;
    let mut j = mid;
    while i < mid || j < hi
        invariant
            preorder(c),
            forall|u: i64, v: i64| f.requires((u, v)),
            forall|u: i64, v: i64, r: i64| f.ensures((u, v), r) ==> r == c(u, v),
            lo <= i <= mid <= j <= hi <= a.len(), b.len() == a.len(), b.len() == old(b).len(),
            forall|p: int, q: int| lo <= p <= q < mid ==> le(c, a[p], a[q]),
            forall|p: int, q: int| mid <= p <= q < hi ==> le(c, a[p], a[q]),
            forall|k: int| 0 <= k < lo || hi <= k < b.len() ==> b[k] == old(b)[k],
            forall|p: int, q: int| lo <= p <= q < i + (j - mid) ==> le(c, b[p], b[q]),
            forall|p: int, s: int| lo <= p < i + (j - mid) && i <= s < mid ==> le(c, b[p], a[s]),
            forall|p: int, s: int| lo <= p < i + (j - mid) && j <= s < hi ==> le(c, b[p], a[s]),
        decreases mid - i + hi - j,
    {
        let at = i + (j - mid);
        let ghost was = b@;
        let left = i < mid && (j >= hi || f(a[i], a[j]) <= 0);
        let x = if left { a[i] } else { a[j] };
        proof {
            if i < mid && j < hi { if left { assert(le(c, a[i as int], a[j as int])); } else { assert(!le(c, a[i as int], a[j as int])); assert(le(c, a[j as int], a[i as int])); } }
        }
        b.set(at, x);
        proof {
            assert forall|p: int, s: int| lo <= p <= at && i <= s < mid implies le(c, b[p], a[s]) by {
                if p == at { if !left { assert(le(c, x, a[i as int])); } assert(le(c, a[i as int], a[s])); } else { assert(b[p] == was[p]); }
            }
            assert forall|p: int, s: int| lo <= p <= at && j <= s < hi implies le(c, b[p], a[s]) by {
                if p == at { if left { assert(le(c, x, a[j as int])); } assert(le(c, a[j as int], a[s])); } else { assert(b[p] == was[p]); }
            }
            assert forall|p: int, q: int| lo <= p <= q <= at implies le(c, b[p], b[q]) by {
                assert(b[p] == if p == at { x } else { was[p] });
                if q == at && p < q { assert(le(c, was[p], x)); }
            }
        }
        if left { i = i + 1; } else { j = j + 1; }
    }
}

fn sort_by<F: Fn(i64, i64) -> i64>(t: &Vec<i64>, f: F, Ghost(c): Ghost<spec_fn(i64, i64) -> int>) -> (r: Vec<i64>)
    requires
        preorder(c),
        forall|u: i64, v: i64| f.requires((u, v)),
        forall|u: i64, v: i64, r: i64| f.ensures((u, v), r) ==> r == c(u, v),
    ensures r.len() == t.len(), forall|p: int, q: int| 0 <= p <= q < r.len() ==> le(c, r[p], r[q]),
{
    let n = t.len();
    let mut a: Vec<i64> = vec![0; n];
    let mut b: Vec<i64> = vec![0; n];
    let mut k: usize = 0;
    while k < n invariant k <= n, n == t.len(), a.len() == n decreases n - k { a.set(k, t[k]); k = k + 1; }
    let ghost mut rs: Seq<int> = Seq::new(n as nat, |k: int| k);
    let mut w: usize = 1;
    proof { assert forall|x: i64| le(c, x, x) by { assert(le(c, x, x) || le(c, x, x)); } }
    while w < n
        invariant
            preorder(c),
            forall|u: i64, v: i64| f.requires((u, v)),
            forall|u: i64, v: i64, r: i64| f.ensures((u, v), r) ==> r == c(u, v),
            1 <= w, n == t.len(), a.len() == n, b.len() == n, rs.len() == n,
            forall|i: int| 0 <= i < n ==> 0 <= #[trigger] rs[i] <= i < rs[i] + w,
            forall|i: int, j: int| 0 <= i < n && 0 <= j < n && #[trigger] rs[i] <= j < rs[i] + w ==> #[trigger] rs[j] == rs[i],
            forall|i: int, j: int| 0 <= i <= j < n && #[trigger] rs[i] == #[trigger] rs[j] ==> le(c, a[i], a[j]),
        decreases n - w,
    {
        let ghost mut rt: Seq<int> = Seq::new(n as nat, |k: int| 0);
        let mut lo: usize = 0;
        while lo < n
            invariant
                preorder(c),
                forall|u: i64, v: i64| f.requires((u, v)),
                forall|u: i64, v: i64, r: i64| f.ensures((u, v), r) ==> r == c(u, v),
                1 <= w < n, lo <= n, a.len() == n, b.len() == n, rs.len() == n, rt.len() == n,
                forall|i: int| 0 <= i < n ==> 0 <= #[trigger] rs[i] <= i < rs[i] + w,
                forall|i: int, j: int| 0 <= i < n && 0 <= j < n && #[trigger] rs[i] <= j < rs[i] + w ==> #[trigger] rs[j] == rs[i],
                forall|i: int, j: int| 0 <= i <= j < n && #[trigger] rs[i] == #[trigger] rs[j] ==> le(c, a[i], a[j]),
                lo == n || rs[lo as int] == lo,
                forall|i: int| 0 <= i < lo ==> 0 <= #[trigger] rt[i] <= i < rt[i] + 2 * w,
                lo == n || forall|i: int| 0 <= i < lo ==> #[trigger] rt[i] + 2 * w <= lo,
                forall|i: int, j: int| 0 <= i < lo && 0 <= j < lo && #[trigger] rt[i] <= j < rt[i] + 2 * w ==> #[trigger] rt[j] == rt[i],
                forall|i: int, j: int| 0 <= i <= j < lo && #[trigger] rt[i] == #[trigger] rt[j] ==> le(c, b[i], b[j]),
            decreases n - lo,
        {
            let mid = if w < n - lo { lo + w } else { n };
            let hi = if w < n - mid { mid + w } else { n };
            proof {
                assert forall|p: int| lo <= p < mid implies #[trigger] rs[p] == lo by { assert(rs[lo as int] <= p < rs[lo as int] + w); }
                assert(mid == n || rs[mid as int] == mid) by { if mid < n { assert(rs[mid - 1] == lo); if rs[mid as int] < mid { assert(rs[rs[mid as int]] == rs[mid as int]); } } }
                assert forall|p: int| mid <= p < hi implies #[trigger] rs[p] == mid by { assert(rs[mid as int] <= p < rs[mid as int] + w); }
                assert(hi == n || rs[hi as int] == hi) by { if hi < n { assert(rs[hi - 1] == mid); if rs[hi as int] < hi { assert(rs[rs[hi as int]] == rs[hi as int]); } } }
                assert forall|p: int, q: int| lo <= p <= q < mid implies le(c, a[p], a[q]) by { assert(rs[p] == rs[q]); }
                assert forall|p: int, q: int| mid <= p <= q < hi implies le(c, a[p], a[q]) by { assert(rs[p] == rs[q]); }
            }
            let ghost was = b@;
            merge_runs(&a, &mut b, lo, mid, hi, &f, Ghost(c));
            proof {
                let old_rt = rt;
                rt = Seq::new(n as nat, |k: int| if lo <= k < hi { lo as int } else { old_rt[k] });
                assert forall|i: int, j: int| 0 <= i <= j < hi && #[trigger] rt[i] == #[trigger] rt[j] implies le(c, b[i], b[j]) by {
                    if j < lo { assert(old_rt[i] == old_rt[j]); assert(b[i] == was[i] && b[j] == was[j]); } else if i < lo { assert(old_rt[i] <= i); }
                }
            }
            lo = hi;
        }
        std::mem::swap(&mut a, &mut b);
        proof { rs = rt; }
        w = if w < n - w { 2 * w } else { n };
    }
    proof {
        assert forall|p: int, q: int| 0 <= p <= q < n implies le(c, a[p], a[q]) by { assert(rs[0] == 0); assert(rs[p] == rs[0]); assert(rs[q] == rs[0]); }
    }
    a
}
fn main() {}
}
