use vstd::prelude::*;
verus! {
fn search(a: &Vec<i64>, t: i64) -> (r: i64)
    requires a.len() <= 1000000, forall|i: int, j: int| 0 <= i <= j < a.len() ==> a[i] <= a[j],
    ensures r >= 0 ==> r < a.len() && a[r as int] == t, r < 0 ==> forall|k: int| 0 <= k < a.len() ==> a[k] != t,
{
    let mut lo: usize = 0;
    let mut hi: usize = a.len();
    while lo < hi
        invariant
            lo <= hi <= a.len() <= 1000000,
            forall|i: int, j: int| 0 <= i <= j < a.len() ==> a[i] <= a[j],
            forall|k: int| 0 <= k < lo ==> a[k] < t,
            forall|k: int| hi <= k < a.len() ==> t < a[k],
        decreases hi - lo,
    {
        let m = lo + (hi - lo) / 2;
        if a[m] < t { lo = m + 1; } else if a[m] > t { hi = m; } else { return m as i64; }
    }
    -1
}
fn main() {}
}
