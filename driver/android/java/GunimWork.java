package gunim.android;

import android.app.job.JobInfo;
import android.app.job.JobParameters;
import android.app.job.JobScheduler;
import android.app.job.JobService;
import android.content.ComponentName;
import android.content.Context;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.net.Network;
import android.net.NetworkCapabilities;
import android.net.NetworkRequest;
import android.net.Uri;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.provider.MediaStore;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;

// GunimWork is the job service gunim's driver.Work runs in, which
// gunimapk declares for -permissions work. Android starts the program's
// process for a run where it is not running; the run goes to Go, which
// says when it is done. Work that waits for photos or videos to change
// waits for the next change as each run ends, as such a job runs once.
// It is persisted where Android allows it and the program may hear the
// phone start; where not, GunimWorkBoot schedules it again as the phone
// starts, for a program built with -permissions work and boot, and
// otherwise it waits again only once any of the program's work runs or
// the program starts. All work is kept, so that what a force stop took
// comes back as the program starts.
public final class GunimWork extends JobService {
	// What call does, as work.go numbers it, and what it answers, as
	// workcodec.go reads it.
	static final int SCHEDULE = 1, CANCEL = 2, FINISH = 3;
	static final int OK = 0, OLD = 1, REFUSED = 2, NO_BOOT = 3, FAILED = 4;

	private static final String KEPT = "gunim.work";
	private static final Handler ui = new Handler(Looper.getMainLooper());

	// runs holds the runs under way, by the work's ID, on the UI thread.
	private static final Map<Integer, Run> runs = new HashMap<>();

	private static final class Run {
		final GunimWork service;
		final JobParameters params;

		Run(GunimWork service, JobParameters params) {
			this.service = service;
			this.params = params;
		}
	}

	// call does what for Go, on Go's thread.
	static int call(int what, int id, int flags, long delay, long maxDelay, long every, long flex) {
		Context c = Native.app;
		if (c == null) {
			return FAILED;
		}
		if (Build.VERSION.SDK_INT < 34) {
			return OLD;
		}
		switch (what) {
		case SCHEDULE:
			return schedule(c, new GunimWorkSpec(id, flags, delay, maxDelay, every, flex));
		case CANCEL:
			kept(c).edit().remove(Integer.toString(id)).apply();
			c.getSystemService(JobScheduler.class).cancel(GunimWorkSpec.BASE + id);
			return OK;
		case FINISH:
			finish(id, flags != 0);
			return OK;
		default:
			return FAILED;
		}
	}

	private static SharedPreferences kept(Context c) {
		return c.getSharedPreferences(KEPT, Context.MODE_PRIVATE);
	}

	private static boolean mayBoot(Context c) {
		return c.checkSelfPermission("android.permission.RECEIVE_BOOT_COMPLETED") == PackageManager.PERMISSION_GRANTED;
	}

	// schedule schedules w, unless the same is scheduled already: a
	// program schedules its work as it starts, and JobScheduler would stop
	// the run it started the program for, and start a period anew.
	private static int schedule(Context c, GunimWorkSpec w) {
		if (!w.valid()) {
			return FAILED;
		}
		if (w.every > 0 && !mayBoot(c)) {
			return NO_BOOT;
		}
		String was = kept(c).getString(Integer.toString(w.id), null);
		if (GunimWorkSpec.same(was, w, pending(c).contains(w.id))) {
			return OK;
		}
		int r = submit(c, w);
		if (r == OK) {
			kept(c).edit().putString(Integer.toString(w.id), w.encode()).apply();
		}
		return r;
	}

	// pending returns the IDs of gunim's work JobScheduler holds, running
	// or waiting to run.
	private static Set<Integer> pending(Context c) {
		Set<Integer> ids = new HashSet<>();
		for (JobInfo j : c.getSystemService(JobScheduler.class).getAllPendingJobs()) {
			int id = GunimWorkSpec.idOf(j.getId());
			if (id != 0) {
				ids.add(id);
			}
		}
		return ids;
	}

	// submit hands JobScheduler the job of w, persisted where the program
	// may hear the phone start, which for work that waits for changes not
	// every Android allows.
	private static int submit(Context c, GunimWorkSpec w) {
		JobInfo job;
		try {
			job = build(c, w, mayBoot(c));
		} catch (IllegalArgumentException e) {
			if (!w.content()) {
				return REFUSED;
			}
			// This Android persists no job that waits for changes: it
			// waits again once the program runs after a restart.
			try {
				job = build(c, w, false);
			} catch (IllegalArgumentException e2) {
				return REFUSED;
			}
		}
		try {
			return c.getSystemService(JobScheduler.class).schedule(job) == JobScheduler.RESULT_SUCCESS ? OK : REFUSED;
		} catch (IllegalArgumentException | IllegalStateException | SecurityException e) {
			// As where the service is not declared, a network is asked for
			// without ACCESS_NETWORK_STATE, or the program holds too many jobs.
			return REFUSED;
		}
	}

	private static JobInfo build(Context c, GunimWorkSpec w, boolean persisted) {
		JobInfo.Builder b = new JobInfo.Builder(w.jobID(), new ComponentName(c, GunimWork.class));
		if (w.content()) {
			if (w.has(GunimWorkSpec.PHOTOS)) {
				b.addTriggerContentUri(new JobInfo.TriggerContentUri(MediaStore.Images.Media.EXTERNAL_CONTENT_URI,
					JobInfo.TriggerContentUri.FLAG_NOTIFY_FOR_DESCENDANTS));
			}
			if (w.has(GunimWorkSpec.VIDEOS)) {
				b.addTriggerContentUri(new JobInfo.TriggerContentUri(MediaStore.Video.Media.EXTERNAL_CONTENT_URI,
					JobInfo.TriggerContentUri.FLAG_NOTIFY_FOR_DESCENDANTS));
			}
			if (w.delay > 0) {
				b.setTriggerContentUpdateDelay(w.delay);
			}
			if (w.maxDelay > 0) {
				b.setTriggerContentMaxDelay(w.maxDelay);
			}
		} else {
			b.setPeriodic(w.every, w.flex > 0 ? w.flex : w.every);
		}
		b.setPersisted(persisted);
		String net = w.networkRequest();
		if (net.equals("type-any")) {
			b.setRequiredNetworkType(JobInfo.NETWORK_TYPE_ANY);
		} else if (net.equals("type-unmetered")) {
			b.setRequiredNetworkType(JobInfo.NETWORK_TYPE_UNMETERED);
		} else if (net.startsWith("request")) {
			// A network without the internet, through a VPN or not, as
			// the type does not ask.
			NetworkRequest.Builder r = new NetworkRequest.Builder();
			if (w.has(GunimWorkSpec.UNMETERED)) {
				r.addCapability(NetworkCapabilities.NET_CAPABILITY_NOT_METERED);
			}
			r.removeCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET);
			r.removeCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN);
			b.setRequiredNetwork(r.build());
		}
		b.setRequiresBatteryNotLow(w.has(GunimWorkSpec.BATTERY_NOT_LOW));
		b.setRequiresCharging(w.has(GunimWorkSpec.CHARGING));
		return b.build();
	}

	// restore schedules again, on the UI thread, the work kept that
	// JobScheduler has let go of, and logs what it cannot; see gunimapk.
	public static void restore(Context c) {
		if (Build.VERSION.SDK_INT < 34 || c == null) {
			return;
		}
		Map<String, ?> all = kept(c).getAll();
		if (all.isEmpty()) {
			return;
		}
		Set<Integer> pending = pending(c);
		Set<String> saved = new HashSet<>();
		for (Object v : all.values()) {
			if (v instanceof String) {
				saved.add((String) v);
			}
		}
		List<String> bad = new ArrayList<>();
		for (GunimWorkSpec w : GunimWorkSpec.toRestore(saved, pending, runs.keySet(), bad)) {
			int r = submit(c, w);
			if (r != OK) {
				android.util.Log.w("gunim", "work " + w.id + " could not be scheduled again: answer " + r);
			}
		}
		for (String s : bad) {
			android.util.Log.w("gunim", "work kept as " + s + " could not be read, and is not scheduled again");
		}
	}

	// finish tells JobScheduler a run is done. Work that waits for changes
	// waits for the next, scheduled before the run ends, as JobScheduler's
	// own example does.
	static void finish(int id, boolean again) {
		ui.post(() -> {
			Run r = runs.remove(id);
			if (r == null) {
				return;
			}
			if (!again) {
				GunimWorkSpec w = GunimWorkSpec.decode(kept(r.service).getString(Integer.toString(id), null));
				if (w != null && w.content()) {
					submit(r.service, w);
				}
			}
			r.service.jobFinished(r.params, again);
		});
	}

	@Override
	public boolean onStartJob(JobParameters p) {
		int id = GunimWorkSpec.idOf(p.getJobId());
		if (id == 0) {
			return false;
		}
		// Android may have started the process for this run alone.
		Native.boot(this);
		runs.put(id, new Run(this, p));
		restore(this);
		Uri[] changed = p.getTriggeredContentUris();
		Network n = p.getNetwork();
		Native.workStarted(id, n == null ? 0 : n.getNetworkHandle(), changed == null ? -1 : changed.length);
		return true;
	}

	@Override
	public boolean onStopJob(JobParameters p) {
		int id = GunimWorkSpec.idOf(p.getJobId());
		if (runs.remove(id) != null) {
			Native.workStopped(id);
		}
		// JobScheduler runs it again later, the changes it waits for too.
		return true;
	}
}
