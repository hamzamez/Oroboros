use vstd::prelude::*;
verus! {
spec fn sum(t: Seq<i64>, n: int) -> int decreases n { if n <= 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }

proof fn bounded(t: Seq<i64>, n: int)
    requires 0 <= n <= t.len(), forall|i: int| 0 <= i < t.len() ==> 0 <= #[trigger] t[i] <= 100,
    ensures 0 <= sum(t, n) <= 100 * n,
    decreases n,
{ if n > 0 { bounded(t, n - 1); } }

fn total(t: &Vec<i64>) -> (r: i64)
    requires t.len() <= 1000, forall|i: int| 0 <= i < t.len() ==> 0 <= #[trigger] t[i] <= 100,
    ensures r == sum(t@, t.len() as int), 0 <= r <= 100000,
{
    let mut i: usize = 0;
    let mut s: i64 = 0;
    while i < t.len()
        invariant i <= t.len() <= 1000, s == sum(t@, i as int), forall|i: int| 0 <= i < t.len() ==> 0 <= #[trigger] t[i] <= 100,
        decreases t.len() - i,
    {
        proof { bounded(t@, i as int); }
        s = s + t[i];
        i = i + 1;
    }
    proof { bounded(t@, i as int); }
    s
}
fn main() {}
}
