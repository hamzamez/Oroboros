import static java.lang.System.out;
public class H_forms {
    static long r(long lo, long hi) { switch (Gen.r.nextInt(6)) { case 0: return lo; case 1: return hi; default: return lo + Math.floorMod(Gen.r.nextLong(), hi - lo + 1); } }
    public static void main(String[] a) {
        String[] s = new String[5];
        for (int k = 0; k <= 4; k++) { s[k] = Main.formsSaid(k); out.print(s[k].length() + ":"); for (char c : s[k].toCharArray()) out.print(" " + (int) c); out.println(); out.println(Main.formsLiteral(k)); }
        for (String x : s) for (String y : s) out.println(Main.formsAlike(x, new String(y)));
        for (int k = 0; k <= 20; k++) out.println(Main.formsConstant(k));
        for (int n = 0; n <= 80; n++) out.println(Main.formsFib(n));
        for (int n = 0; n <= 200; n++) out.println(Main.formsNarrow(n));
        for (int n = 0; n <= 100; n++) out.println(java.util.Arrays.toString(Main.formsSquares(n)));
        for (int x = 0; x < 10; x++) for (int y = 0; y < 10; y++) { out.println(Main.formsTruth(x, y) + " " + Main.formsCounted(x, y)); for (int z = 0; z < 10; z++) out.println(Main.formsEither(x, y, z)); }
        for (int i = 0; i < 3000; i++) {
            out.println(Main.formsTurned((int) r(0, 1000), (int) r(0, 1000), (int) r(0, 1000), (int) r(0, 1000)));
            out.println(Main.formsGcd(r(0, 1L << 40), r(0, 1L << 40)));
            out.println(Main.formsWider((int) r(-1L << 31, (1L << 31) - 1), (int) r(-1L << 31, (1L << 31) - 1)));
            out.println(Main.formsBack(r(0, 1L << 40), (int) r(1, 1000)));
            out.println(Main.formsQuotient(r(0, 1L << 40), (int) r(1, 1 << 20)));
            out.println(Main.formsCrowd((int) r(0, 1000)));
            short[] p = new short[Gen.r.nextInt(20)]; for (int k = 0; k < p.length; k++) p[k] = (short) r(-32768, 32767);
            int[] q = new int[Gen.r.nextInt(20)]; for (int k = 0; k < q.length; k++) q[k] = (int) r(-1L << 31, (1L << 31) - 1);
            out.println(Main.formsGiven(p, q));
        }
    }
}
