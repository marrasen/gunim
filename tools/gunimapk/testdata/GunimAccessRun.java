package gunim.android;

import java.util.Arrays;
import java.util.HashSet;
import java.util.Set;

// GunimAccessRun prints what GunimAccess asks for and answers, for the
// test in access_test.go. Each argument is sdk:mask:granted, granted the
// short names of the permissions the system has granted, joined by +: it
// prints the names a prompt for mask asks for, and the access to each
// permission of mask.
public final class GunimAccessRun {
	public static void main(String[] args) {
		for (String a : args) {
			String[] f = a.split(":", -1);
			int sdk = Integer.parseInt(f[0]);
			int mask = Integer.parseInt(f[1]);
			Set<String> granted = new HashSet<>();
			for (String g : f[2].split("\\+")) {
				if (!g.isEmpty()) {
					granted.add("android.permission." + g);
				}
			}
			StringBuilder b = new StringBuilder(a + ":");
			for (String n : GunimAccess.namesOf(mask, sdk)) {
				b.append(' ').append(n.substring("android.permission.".length()));
			}
			b.append(" =");
			for (int p = 1; p < 31; p++) {
				if ((mask & (1 << p)) != 0) {
					b.append(' ').append(GunimAccess.access(p, sdk, granted::contains));
				}
			}
			System.out.println(b);
		}
		System.out.flush();
		if (Arrays.asList(args).isEmpty()) {
			System.exit(2);
		}
	}
}
