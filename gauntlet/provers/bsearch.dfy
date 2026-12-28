method search(a: array<int>, t: int) returns (r: int)
  requires a.Length <= 1000000 && forall i, j :: 0 <= i <= j < a.Length ==> a[i] <= a[j]
  ensures (r >= 0 ==> r < a.Length && a[r] == t) && (r < 0 ==> forall k :: 0 <= k < a.Length ==> a[k] != t)
{
  var lo, hi := 0, a.Length;
  while lo < hi
    invariant 0 <= lo <= hi <= a.Length
    invariant forall k :: 0 <= k < lo ==> a[k] < t
    invariant forall k :: hi <= k < a.Length ==> t < a[k]
  {
    var m := lo + (hi - lo) / 2;
    if a[m] < t { lo := m + 1; } else if a[m] > t { hi := m; } else { return m; }
  }
  return -1;
}
