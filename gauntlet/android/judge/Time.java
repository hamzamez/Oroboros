import java.lang.management.*;
import java.lang.reflect.*;
/** One program, one class path: the thread's processor time for a batch, the least of many, after a warm run. */
public class Time {
    static Object sink;
    public static void main(String[] a) throws Exception {
        String want = a[0]; Method m = null;
        for (Method x : Main.class.getMethods()) if (x.getName().equals(want)) m = x;
        Object[] in = new Object[m.getParameterCount()]; Class<?>[] t = m.getParameterTypes();
        StringBuilder w = new StringBuilder(); for (int i = 0; i < 2000; i++) w.append("w").append(Gen.r.nextInt(200)).append(' ');
        StringBuilder d = new StringBuilder("["); for (int i = 0; i < 200; i++) d.append(i > 0 ? "," : "").append("{\"id\":").append(i).append(",\"name\":\"item ").append(i).append("\",\"ok\":true,\"v\":[1,2.5,-3e2]}"); d.append("]");
        for (int i = 0; i < in.length; i++) { if (t[i] == double[].class) { double[] x = new double[want.equals("natSmoothSmoothInto") && i == 0 ? 4094 : 4096]; for (int k = 0; k < x.length; k++) x[k] = k * 0.5; in[i] = x; } else if (t[i] == String.class) in[i] = w.toString(); else if (t[i] == byte[].class) in[i] = d.toString().getBytes("UTF-8"); else if (t[i] == double.class) in[i] = 1e9; else in[i] = 3; }
        MethodHandleCall c = new MethodHandleCall(m, in);
        ThreadMXBean b = ManagementFactory.getThreadMXBean();
        int n = 1; long one;
        for (;;) { long s = b.getCurrentThreadCpuTime(); for (int i = 0; i < n; i++) sink = c.go(); one = b.getCurrentThreadCpuTime() - s; if (one > 1_000_000_000) break; n *= 2; }
        long least = Long.MAX_VALUE;
        for (int r = 0; r < 6; r++) { long s = b.getCurrentThreadCpuTime(); for (int i = 0; i < n; i++) sink = c.go(); least = Math.min(least, b.getCurrentThreadCpuTime() - s); }
        System.out.printf("%.1f%n", (double) least / n);
    }
    static class MethodHandleCall { final Method m; final Object[] in; MethodHandleCall(Method m, Object[] in) { this.m = m; this.in = in; } Object go() throws Exception { return m.invoke(null, in); } }
}
