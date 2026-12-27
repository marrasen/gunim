package gunim.android;

import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

// GunimWorkRun prints the job GunimWork builds for each spec, for the
// test in workcodec_test.go. Each argument is id:flags:delay:max:every:flex
// as Go sends them: it prints whether the spec is valid, the job, and
// whether it comes back the same once kept. Then it prints the IDs of
// those a restore schedules again, with the job of ID 2 pending and that
// of ID 3 running, and the entries it could not read, with a good one
// after them, and whether scheduling the first again is left out, y
// or n:
// kept the same and pending, kept the same and not pending, kept with
// another delay and pending, and kept as nothing and pending.
public final class GunimWorkRun {
	private static String yn(boolean b) {
		return b ? "y" : "n";
	}

	public static void main(String[] args) {
		List<String> kept = new ArrayList<>();
		for (String a : args) {
			String[] f = a.split(":", -1);
			GunimWorkSpec w = new GunimWorkSpec(Integer.parseInt(f[0]), Integer.parseInt(f[1]), Long.parseLong(f[2]),
				Long.parseLong(f[3]), Long.parseLong(f[4]), Long.parseLong(f[5]));
			if (!w.valid()) {
				System.out.println(a + ": invalid");
				continue;
			}
			GunimWorkSpec back = GunimWorkSpec.decode(w.encode());
			boolean same = back != null && back.encode().equals(w.encode()) && GunimWorkSpec.idOf(w.jobID()) == w.id;
			System.out.println(a + ": " + w.describe() + (same ? "" : " NOT KEPT"));
			kept.add(w.encode());
		}
		kept.add("1:2:1:0:0:0:0");
		kept.add("garbled");
		Set<Integer> pending = new HashSet<>(Arrays.asList(2));
		Set<Integer> running = new HashSet<>(Arrays.asList(3));
		StringBuilder b = new StringBuilder("restore");
		List<Integer> ids = new ArrayList<>();
		// The garbled entry is told, and those after it still restored.
		kept.add(new GunimWorkSpec(77, GunimWorkSpec.PHOTOS, 0, 0, 0, 0).encode());
		List<String> bad = new ArrayList<>();
		for (GunimWorkSpec w : GunimWorkSpec.toRestore(kept, pending, running, bad)) {
			ids.add(w.id);
		}
		ids.sort(null);
		for (int id : ids) {
			b.append(' ').append(id);
		}
		b.append(" bad ").append(bad);
		System.out.println(b);
		GunimWorkSpec first = GunimWorkSpec.decode(kept.get(0));
		GunimWorkSpec other = new GunimWorkSpec(first.id, first.flags, first.delay + 1, first.maxDelay + 1, first.every,
			first.flex);
		System.out.println("same " + yn(GunimWorkSpec.same(first.encode(), first, true))
			+ yn(GunimWorkSpec.same(first.encode(), first, false)) + yn(GunimWorkSpec.same(other.encode(), first, true))
			+ yn(GunimWorkSpec.same(null, first, true)));
		System.out.println("not gunim's " + GunimWorkSpec.idOf(7) + " " + GunimWorkSpec.idOf(GunimWorkSpec.BASE)
			+ " " + GunimWorkSpec.idOf(GunimWorkSpec.BASE + GunimWorkSpec.MAX_ID + 1));
		System.out.flush();
	}
}
