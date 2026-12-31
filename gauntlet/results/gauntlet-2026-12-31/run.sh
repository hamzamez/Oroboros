#!/usr/bin/env bash
# The gauntlet on four hosts, one after another, each case in its own process, the generated code and the hand-written
# in turn in the same minutes (gauntlet-2026-11-16's method, of one tree):  bash run.sh TREE OUT
# OUT receives the programs, built before anything is timed, and HOST.csv of round,case,ns.
set -u
W=$(cd "$1" && pwd); mkdir -p "$2"; O=$(cd "$2" && pwd)
if [ ! -e $O/bench.exe ]; then
  (cd $W/gauntlet/go && go test -c -o "$(cygpath -w $O/go.test.exe)" .) || exit 1
  (cd $W/gauntlet/java && javac -nowarn -d "$(cygpath -w $O/classes)" NativeBench.java NativeBench2.java JsonTokBench.java JsonTreeBench.java $(find gen -name '*.java')) || exit 1
  bash $W/gauntlet/windows/bench-build.sh $O || exit 1
fi
[ "${BUILD:-}" = only ] && exit 0
go_="SmallDotNative SmallDotHand G2CentroidNative G2Centroid G3SumF64Native G3SumF64 G3WordTallyNative G4WordCountNativeInc G4WordCountIncr G4WordCountNative G4WordCountReadWrite
G5NativeReport G5NativeReportHand StencilFreshNative StencilFreshRef StencilIntoNative StencilIntoRef SearchNative SearchRef SearchNativeLate SearchRefLate TokGen TokHandBytes
TreeGen TreeFlat TreeFlatClamped TreeRec"
for r in 1 2 3 4 5; do for b in $go_; do
  (cd $W/gauntlet/go && $O/go.test.exe -test.run '^$' -test.bench "^Benchmark$b\$" -test.benchtime=1s 2>&1) | awk -v r=$r -v b=$b '/^Benchmark/ { print r "," b "," $3 }'
done; done > $O/go.csv
win="g1-dot1024-hand g1-dot1024-gen g1-dot65536-hand g1-dot65536-gen g2-centroid-hand g2-centroid-gen g3-sum-hand g3-sum-gen g3-tally-hand g3-tally-gen g4-wc-hand g4-wc-gen
g6-alloc-hand g6-alloc-gen g6-into-hand g6-into-restrict g6-into-gen s-early-hand s-early-gen s-late-hand s-late-gen g7-tok-hand g7-tok-gen tree-stack-hand tree-calloc-hand tree-gen"
for r in 1 2 3 4 5; do for c in $win; do
  $O/bench.exe "$(cygpath -w $O)" $c | awk -v r=$r '/ns\/op/ { print r "," $1 "," $2 }'
done; done > $O/win.csv
while read -r p cs; do for r in 1 2 3; do for c in $cs; do
  echo "$r,${p%.mjs}:$c,$(cd $W/gauntlet/js && node $p $c 2>&1 | grep -oE '[0-9.]+ ns/op' | awk '{print $1}')"
done; done; done > $O/js.csv <<'C'
native.mjs g1-dot-hand g1-dot-native g2-centroid-hand g2-centroid-native g3-sum-hand g3-sum-native g4-map-hand g4-object-hand g4-tally-native g4-generic-native s-early-hand s-early-native s-late-hand s-late-native g7-alloc-hand g7-alloc-native g7-reuse-hand g7-reuse-noalias g7-reuse-native
jsontok.mjs u8 array native
jsontree.mjs rec flat native
C
while IFS='|' read -r prog name; do for r in 1 2 3; do
  ns=$(java -cp "$(cygpath -w $O/classes)" "$prog" "$name" </dev/null 2>&1 | grep -E ' ns' | sed -E 's/^.*[^ ] +([0-9.]+) ns.*/\1/' | head -1)
  echo "$r,$prog:$(echo $name | tr ',' ';'),$ns"
done; done > $O/java.csv <<'C'
NativeBench|dot  n=65536  hand-written
NativeBench|dot  n=65536  GENERATED
NativeBench|dot  n=1024   hand-written
NativeBench|dot  n=1024   GENERATED
NativeBench|centroid      hand-written
NativeBench|centroid      GENERATED
NativeBench|wordcount     hand, unfused
NativeBench|wordcount     GENERATED
NativeBench|search early  hand-written
NativeBench|search early  GENERATED
NativeBench|search late   hand-written
NativeBench|search late   GENERATED
NativeBench2|sum-of      hand-written
NativeBench2|sum-of      GENERATED
NativeBench2|alloc       hand-written
NativeBench2|alloc       GENERATED
NativeBench2|into (reuse) hand-written
NativeBench2|into (reuse) GENERATED
JsonTokBench|J  tokenize byte[]     hand
JsonTokBench|J  tokenize byte[]     GEN 
JsonTreeBench|T  tree flat int[]    hand
JsonTreeBench|T  tree flat          GEN 
C
