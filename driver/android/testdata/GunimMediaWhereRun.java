package gunim.android;

// GunimMediaWhereRun prints the selection GunimMediaWhere makes for each
// query, for the test in mediacodec_test.go: its text, its arguments
// joined by commas, and its order, a line each, a query after another.
public final class GunimMediaWhereRun {
	private static void print(GunimMediaWhere w) {
		System.out.println(w.where);
		System.out.println(String.join(",", w.args));
		System.out.println(w.order);
	}

	public static void main(String[] args) {
		// The rows of three IDs, photos alone, the first read.
		print(GunimMediaWhere.of(null, new long[] {7, 9_000_000_000L, 3}, 0, 0, 4, 34));
		// The page after, from generation 12 and ID 9.
		print(GunimMediaWhere.of(null, new long[] {7, 3}, 12, 9, 0, 34));
		// Albums and no IDs, after generation 5.
		print(GunimMediaWhere.of(new long[] {-77, 5}, new long[0], 5, 0, 8, 34));
		// IDs before Android 11, by ID.
		print(GunimMediaWhere.of(null, new long[] {4}, 0, 2, 0, 29));
		System.out.flush();
	}
}
