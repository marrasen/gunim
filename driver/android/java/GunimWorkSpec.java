package gunim.android;

import java.util.ArrayList;
import java.util.Collection;
import java.util.List;
import java.util.Set;

// GunimWorkSpec is a driver.Work as GunimWork schedules it: its flags as
// workcodec.go sets them, and its times in milliseconds. It is plain
// Java, so that it runs on a JVM for the tests.
final class GunimWorkSpec {
	// The flags, as workcodec.go's workFlags sets them.
	static final int PHOTOS = 1, VIDEOS = 2, ANY = 4, UNMETERED = 8, LOCAL = 16, BATTERY_NOT_LOW = 32, CHARGING = 64;

	// BASE is where gunim's job IDs start, so that they are never those
	// of a program's own jobs, which share the app's IDs.
	static final int BASE = 0x47000000;
	static final int MAX_ID = 1 << 20;

	final int id, flags;
	final long delay, maxDelay, every, flex;

	GunimWorkSpec(int id, int flags, long delay, long maxDelay, long every, long flex) {
		this.id = id;
		this.flags = flags;
		this.delay = delay;
		this.maxDelay = maxDelay;
		this.every = every;
		this.flex = flex;
	}

	// jobID is the job's ID with JobScheduler, and idOf the work's of one,
	// or 0 for a job that is not gunim's.
	int jobID() {
		return BASE + id;
	}

	static int idOf(int jobID) {
		int id = jobID - BASE;
		return id >= 1 && id <= MAX_ID ? id : 0;
	}

	boolean content() {
		return (flags & (PHOTOS | VIDEOS)) != 0;
	}

	boolean has(int flag) {
		return (flags & flag) != 0;
	}

	// valid reports whether the spec is one Go's CheckWork let through.
	boolean valid() {
		boolean ok = id >= 1 && id <= MAX_ID && delay >= 0 && maxDelay >= 0 && every >= 0 && flex >= 0;
		return ok && content() != (every > 0);
	}

	// encode returns the spec as it is kept, and decode reads one back,
	// or null for one that is not.
	String encode() {
		return "1:" + id + ":" + flags + ":" + delay + ":" + maxDelay + ":" + every + ":" + flex;
	}

	static GunimWorkSpec decode(String s) {
		if (s == null) {
			return null;
		}
		String[] f = s.split(":", -1);
		if (f.length != 7 || !f[0].equals("1")) {
			return null;
		}
		try {
			GunimWorkSpec w = new GunimWorkSpec(Integer.parseInt(f[1]), Integer.parseInt(f[2]), Long.parseLong(f[3]),
				Long.parseLong(f[4]), Long.parseLong(f[5]), Long.parseLong(f[6]));
			return w.valid() ? w : null;
		} catch (NumberFormatException e) {
			return null;
		}
	}

	// same reports whether scheduling w may be left out: the same is kept
	// as was, and JobScheduler holds it, pending or running.
	static boolean same(String was, GunimWorkSpec w, boolean pending) {
		return pending && w.encode().equals(was);
	}

	// toRestore returns those of saved that are neither pending with
	// JobScheduler nor running, by their work's IDs: those a restart, a
	// force stop, or a run that ended without its next, let go of. It adds
	// those that do not decode to bad, and goes on past them.
	static List<GunimWorkSpec> toRestore(Collection<String> saved, Set<Integer> pending, Set<Integer> running,
		List<String> bad) {
		List<GunimWorkSpec> out = new ArrayList<>();
		for (String s : saved) {
			GunimWorkSpec w = decode(s);
			if (w == null) {
				bad.add(s);
			} else if (!pending.contains(w.id) && !running.contains(w.id)) {
				out.add(w);
			}
		}
		return out;
	}

	// networkRequest says how GunimWork asks for the network: "none";
	// "type-any" or "type-unmetered" for JobInfo's NETWORK_TYPE_ANY and
	// NETWORK_TYPE_UNMETERED, which take a VPN too; or "request" with the
	// capabilities it adds and takes away, for one that need not reach the
	// internet, through a VPN or not.
	String networkRequest() {
		if (!has(ANY) && !has(UNMETERED)) {
			return "none";
		}
		if (!has(LOCAL)) {
			return has(UNMETERED) ? "type-unmetered" : "type-any";
		}
		return has(UNMETERED) ? "request +not-metered -internet -not-vpn" : "request -internet -not-vpn";
	}

	// describe says what the job GunimWork builds holds, for the tests.
	String describe() {
		StringBuilder b = new StringBuilder("job ").append(jobID());
		if (content()) {
			b.append(" content");
			if (has(PHOTOS)) {
				b.append(" photos");
			}
			if (has(VIDEOS)) {
				b.append(" videos");
			}
			b.append(" delay=").append(delay).append(" max=").append(maxDelay).append(" persisted-where-allowed");
		} else {
			b.append(" every=").append(every).append(" flex=").append(flex > 0 ? flex : every).append(" persisted");
		}
		b.append(" network=").append(networkRequest());
		if (has(BATTERY_NOT_LOW)) {
			b.append(" battery-not-low");
		}
		if (has(CHARGING)) {
			b.append(" charging");
		}
		return b.toString();
	}
}
