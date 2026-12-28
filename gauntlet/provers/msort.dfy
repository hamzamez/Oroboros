ghost predicate preorder(c: (int, int) -> int) { (forall x, y :: c(x, y) <= 0 || c(y, x) <= 0) && (forall x, y, z :: c(x, y) <= 0 && c(y, z) <= 0 ==> c(x, z) <= 0) }

method mergeRuns(a: array<int>, b: array<int>, lo: nat, mid: nat, hi: nat, c: (int, int) -> int)
  requires preorder(c) && a != b && lo <= mid <= hi <= a.Length == b.Length
  requires forall p, q :: lo <= p <= q < mid ==> c(a[p], a[q]) <= 0
  requires forall p, q :: mid <= p <= q < hi ==> c(a[p], a[q]) <= 0
  modifies b
  ensures forall k :: 0 <= k < lo || hi <= k < b.Length ==> b[k] == old(b[k])
  ensures forall p, q :: lo <= p <= q < hi ==> c(b[p], b[q]) <= 0
{
  var i, j := lo, mid;
  while i < mid || j < hi
    invariant lo <= i <= mid <= j <= hi
    invariant forall k :: 0 <= k < lo || hi <= k < b.Length ==> b[k] == old(b[k])
    invariant forall p, q :: lo <= p <= q < i + (j - mid) ==> c(b[p], b[q]) <= 0
    invariant forall p, s :: lo <= p < i + (j - mid) && i <= s < mid ==> c(b[p], a[s]) <= 0
    invariant forall p, s :: lo <= p < i + (j - mid) && j <= s < hi ==> c(b[p], a[s]) <= 0
    decreases mid - i + hi - j
  {
    var at := i + (j - mid);
    if i < mid && (j >= hi || c(a[i], a[j]) <= 0) { b[at] := a[i]; i := i + 1; }
    else { b[at] := a[j]; j := j + 1; }
  }
}

method sortBy(t: array<int>, c: (int, int) -> int) returns (r: array<int>)
  requires preorder(c)
  ensures r.Length == t.Length && forall p, q :: 0 <= p <= q < r.Length ==> c(r[p], r[q]) <= 0
{
  var n := t.Length;
  var a := new int[n](k requires 0 <= k < n reads t => t[k]);
  var b := new int[n];
  ghost var rs := seq(n, k => k);
  var w := 1;
  while w < n
    invariant 1 <= w && a.Length == n && b.Length == n && |rs| == n && a != b && fresh(a) && fresh(b)
    invariant forall i :: 0 <= i < n ==> 0 <= rs[i] <= i < rs[i] + w
    invariant forall i, j :: 0 <= i < n && 0 <= j < n && rs[i] <= j < rs[i] + w ==> rs[j] == rs[i]
    invariant forall i, j :: 0 <= i <= j < n && rs[i] == rs[j] ==> c(a[i], a[j]) <= 0
    decreases n - w
  {
    ghost var rt := seq(n, k => 0);
    var lo := 0;
    while lo < n
      modifies b
      invariant 0 <= lo <= n && |rt| == n
      invariant lo == n || rs[lo] == lo
      invariant forall i :: 0 <= i < lo ==> 0 <= rt[i] <= i < rt[i] + 2 * w
      invariant lo == n || forall i :: 0 <= i < lo ==> rt[i] + 2 * w <= lo
      invariant forall i, j :: 0 <= i < lo && 0 <= j < lo && rt[i] <= j < rt[i] + 2 * w ==> rt[j] == rt[i]
      invariant forall i, j :: 0 <= i <= j < lo && rt[i] == rt[j] ==> c(b[i], b[j]) <= 0
    {
      var mid := if w < n - lo then lo + w else n;
      var hi := if w < n - mid then mid + w else n;
      assert forall p :: lo <= p < mid ==> rs[p] == lo;
      assert mid == n || rs[mid - 1] == lo;
      assert mid == n || rs[mid] == mid;
      assert forall p :: mid <= p < hi ==> rs[p] == mid;
      assert forall p, q :: lo <= p <= q < mid ==> rs[p] == rs[q] && c(a[p], a[q]) <= 0;
      assert forall p, q :: mid <= p <= q < hi ==> rs[p] == rs[q] && c(a[p], a[q]) <= 0;
      mergeRuns(a, b, lo, mid, hi, c);
      ghost var was := rt;
      rt := seq(n, k requires 0 <= k < n => if lo <= k < hi then lo else rt[k]);
      assert hi == n || rs[hi - 1] == mid;
      assert forall i :: 0 <= i < lo ==> rt[i] == was[i] && rt[i] + 2 * w <= lo;
      assert forall i :: lo <= i < hi ==> rt[i] == lo && i < lo + 2 * w;
      assert forall i, j :: 0 <= i < lo && 0 <= j < lo && rt[i] <= j < rt[i] + 2 * w ==> rt[j] == rt[i];
      assert forall i, j :: 0 <= i < lo && lo <= j < hi ==> rt[i] != rt[j] && j >= rt[i] + 2 * w;
      assert forall i, j :: lo <= i <= j < hi ==> c(b[i], b[j]) <= 0;
      lo := hi;
    }
    a, b := b, a;
    rs := rt;
    w := if w < n - w then 2 * w else n;
  }
  return a;
}
