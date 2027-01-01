public class H_stops {
    interface F { Object go(); }
    static void say(F f) { try { System.out.println(f.go()); } catch (RuntimeException e) { System.out.println(e); } }
    static long r() { return Gen.r.nextInt(3) == 0 ? Gen.r.nextLong() : Gen.r.nextInt(1000) - 500; }
    public static void main(String[] a) {
        for (int i = 0; i < 10; i++) { int k = i; say(() -> Main.stopsStops(k)); }
        for (int i = 0; i < 20000; i++) { long x = r(), y = r(); say(() -> Main.stopsGrow(x, y)); say(() -> Main.stopsLess(x, y)); }
    }
}
