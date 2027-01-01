import java.util.Random;
public class Gen {
    static Random r = new Random(20270101);
    static double d() { switch (r.nextInt(8)) { case 0: return 0; case 1: return r.nextInt(100) - 50; case 2: return r.nextGaussian() * 1e-9; case 3: return r.nextGaussian() * 1e90; default: return r.nextGaussian(); } }
    static double[] ds(int n) { double[] a = new double[n]; for (int i = 0; i < n; i++) a[i] = d(); return a; }
    static void value(StringBuilder s, int depth) {
        int k = r.nextInt(depth > 6 ? 5 : 8);
        if (r.nextInt(3) == 0) s.append(" \t\n\r".charAt(r.nextInt(4)));
        switch (k) {
            case 0: s.append(r.nextInt(100000) - 50000); break;
            case 1: s.append(r.nextGaussian()); break;
            case 2: s.append("true"); break;
            case 3: s.append(r.nextBoolean() ? "null" : "false"); break;
            case 4: case 5: str(s); break;
            case 6: { s.append('['); int n = r.nextInt(6); for (int i = 0; i < n; i++) { if (i > 0) s.append(','); value(s, depth + 1); } s.append(']'); break; }
            default: { s.append('{'); int n = r.nextInt(6); for (int i = 0; i < n; i++) { if (i > 0) s.append(','); str(s); s.append(':'); value(s, depth + 1); } s.append('}'); }
        }
    }
    static void str(StringBuilder s) { s.append('"'); int n = r.nextInt(8); for (int i = 0; i < n; i++) { int c = r.nextInt(40); s.append(c == 0 ? "\\n" : c == 1 ? "\\\"" : c == 2 ? "\\u00e9" : c == 3 ? "\u00e9" : "" + (char) ('a' + c % 26)); } s.append('"'); }
    static byte[] doc(int i) {
        StringBuilder s = new StringBuilder(); value(s, 0);
        byte[] b = s.toString().getBytes(java.nio.charset.StandardCharsets.UTF_8);
        if (i % 2 == 1 && b.length > 0) for (int k = r.nextInt(3); k >= 0; k--) b[r.nextInt(b.length)] = (byte) ("{}[],:\"\\0-tfn x".charAt(r.nextInt(15)));
        if (i % 7 == 3) { b = new byte[r.nextInt(40)]; r.nextBytes(b); }
        if (i % 11 == 5) b = java.util.Arrays.copyOf(b, r.nextInt(b.length + 1));
        return b;
    }
    static String text() { StringBuilder s = new StringBuilder(); int n = r.nextInt(60); for (int i = 0; i < n; i++) s.append("the of a é  w".split(" ")[r.nextInt(5)]).append(r.nextInt(4)).append(' '); return s.toString(); }
}
