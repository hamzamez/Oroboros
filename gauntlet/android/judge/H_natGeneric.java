public class H_natGeneric { 
 public static void main(String[] a) { for (int i = 0; i < 4000; i++) { System.out.println(Main.natGenericSumOf(Gen.ds(Gen.r.nextInt(40)))); System.out.println(new java.util.TreeMap<String,Long>(Main.natGenericWordTally(Gen.text()))); } } }
