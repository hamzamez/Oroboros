# analyze.py DIR : each generated case over its hand-written, medians, the spread of each beside it, and each host's geometric mean (Fleming and Wallace 1986)
import csv, math, os, statistics as S, sys
PAIRS = {
 'go': 'SmallDotNative~SmallDotHand G2CentroidNative~G2Centroid G3SumF64Native~G3SumF64 G3WordTallyNative~G4WordCountIncr G4WordCountNativeInc~G4WordCountIncr G4WordCountNative~G4WordCountReadWrite G5NativeReport~G5NativeReportHand StencilFreshNative~StencilFreshRef StencilIntoNative~StencilIntoRef SearchNative~SearchRef SearchNativeLate~SearchRefLate TokGen~TokHandBytes TreeGen~TreeFlat',
 'win': 'g1-dot1024-gen~g1-dot1024-hand g1-dot65536-gen~g1-dot65536-hand g2-centroid-gen~g2-centroid-hand g3-sum-gen~g3-sum-hand g3-tally-gen~g3-tally-hand g4-wc-gen~g4-wc-hand g6-alloc-gen~g6-alloc-hand g6-into-gen~g6-into-hand s-early-gen~s-early-hand s-late-gen~s-late-hand g7-tok-gen~g7-tok-hand tree-gen~tree-stack-hand',
 'js': 'native:g1-dot-native~native:g1-dot-hand native:g2-centroid-native~native:g2-centroid-hand native:g3-sum-native~native:g3-sum-hand native:g4-generic-native~native:g4-object-hand native:g4-tally-native~native:g4-object-hand native:s-early-native~native:s-early-hand native:s-late-native~native:s-late-hand native:g7-alloc-native~native:g7-alloc-hand native:g7-reuse-native~native:g7-reuse-hand jsontok:native~jsontok:u8 jsontree:native~jsontree:flat',
}
JAVA = [('NativeBench:' + a + ' GENERATED', 'NativeBench:' + a + ' ' + b) for a, b in [('dot n=65536', 'hand-written'), ('dot n=1024', 'hand-written'), ('centroid', 'hand-written'), ('wordcount', 'hand; unfused'), ('search early', 'hand-written'), ('search late', 'hand-written')]] + \
 [('NativeBench2:' + a + ' GENERATED', 'NativeBench2:' + a + ' hand-written') for a in ('sum-of', 'alloc', 'into (reuse)')] + \
 [('JsonTokBench:J tokenize byte[] GEN', 'JsonTokBench:J tokenize byte[] hand'), ('JsonTreeBench:T tree flat GEN', 'JsonTreeBench:T tree flat int[] hand')]
for host in ('go', 'win', 'js', 'java'):
    v = {}
    for r in csv.reader(open(os.path.join(sys.argv[1], host + '.csv'), encoding='utf-8')):
        if len(r) == 3 and r[2]:
            v.setdefault(r[1], []).append(float(r[2]))
    pairs = JAVA if host == 'java' else [p.split('~') for p in PAIRS[host].split()]
    print(f'\n{host}\n\n| generated | ns | spread | hand-written | ns | spread | generated / hand |\n|---|---:|---:|---|---:|---:|---:|')
    ls = []
    for g, h in pairs:
        if g not in v or h not in v:
            print(f'| {g} | MISSING {g in v} {h in v} | {h} |')
            continue
        a, b = S.median(v[g]), S.median(v[h])
        ls.append(math.log(a / b))
        sp = lambda x: f'{100 * (max(v[x]) - min(v[x])) / S.median(v[x]):.0f}%'
        print(f'| {g} | {a:,.1f} | {sp(g)} | {h} | {b:,.1f} | {sp(h)} | **{a / b:.2f}** |')
    print(f'\ngeometric mean of {len(ls)}: {math.exp(sum(ls) / len(ls)):.3f}')
