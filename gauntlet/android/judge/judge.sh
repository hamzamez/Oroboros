#!/usr/bin/env bash
# judge.sh OUT [NAME]: each program from the Java printer and javac, and from toclass.oro, run by one harness class on one JDK with the same inputs; then d8 takes the class file, and depth.py finds each method's deepest stack
# again from what javap prints. From the repository's root. The first compile of the printer takes minutes, and it is kept.
#
#   ORO   the command, `go run ./cmd/oro` if not said     JDK   its bin folder     D8   d8.jar of the SDK's build-tools
set -u
OUT=$1; ONLY=${2:-}; HERE=gauntlet/android/judge
ORO=${ORO:-go run ./cmd/oro}
while read -r name file checked; do
    [ -n "$ONLY" ] && [ "$ONLY" != "$name" ] && continue
    mkdir -p "$OUT/$name/java" "$OUT/$name/android" "$OUT/$name/harness" "$OUT/$name/dex"
    $ORO gen $checked -root=. -target=java -name="$name" -o="$OUT/$name/java/Main.java" "$file" < /dev/null 2> "$OUT/$name/java.log" || { cat "$OUT/$name/java.log"; continue; }
    $ORO gen $checked -root=. -layers="gauntlet/android;targets" -target=android -name="$name" -o="$OUT/$name/android/Main.class" "$file" < /dev/null 2> "$OUT/$name/android.log" || { cat "$OUT/$name/android.log"; continue; }
    "$JDK/javac" -encoding UTF-8 -d "$OUT/$name/java" "$OUT/$name/java/Main.java"
    "$JDK/javac" -nowarn -encoding UTF-8 -cp "$OUT/$name/java" -d "$OUT/$name/harness" $HERE/Gen.java "$HERE/H_$name.java" 2> /dev/null
    for side in java android; do "$JDK/java" -cp "$OUT/$name/harness;$OUT/$name/$side" "H_$name" > "$OUT/$name/$side.txt" 2> "$OUT/$name/$side.err"; done
    if [ -s "$OUT/$name/java.err" ]; then echo "$name: the harness failed"; head -3 "$OUT/$name/java.err"
    elif cmp -s "$OUT/$name/java.txt" "$OUT/$name/android.txt" && [ ! -s "$OUT/$name/android.err" ]; then echo "$name: alike, $(wc -l < "$OUT/$name/java.txt") answers"
    else echo "$name: DIFFERS"; head -3 "$OUT/$name/android.err"; diff "$OUT/$name/java.txt" "$OUT/$name/android.txt" | head -5; fi
    python -I -X utf8 $HERE/depth.py "$JDK/javap" "$OUT/$name/android/Main.class"
    "$JDK/java" -cp "$D8" com.android.tools.r8.D8 --min-api 26 --output "$OUT/$name/dex" "$OUT/$name/android/Main.class" && echo "$name: d8 took it, $(wc -c < "$OUT/$name/android/Main.class") bytes, javac's $(wc -c < "$OUT/$name/java/Main.class")"
done <<'P'
constant     gauntlet/android/constant.oro
dot          examples/native/dot.oro
centroid     examples/native/centroid.oro
search       examples/native/search.oro
natSmooth    examples/native/smooth-java.oro
natGeneric   examples/native/generic-java.oro     -checked
natWordcount examples/native/wordcount-java.oro   -checked
natReport    examples/native/report-java.oro
tokenize     examples/json/tokenize.oro
tree         examples/json/tree.oro
forms        gauntlet/android/forms.oro
stops        gauntlet/android/stops.oro           -checked
P
