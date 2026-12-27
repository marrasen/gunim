package gunim.android;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

// GunimWorkBoot hears the phone start, for a program gunimapk builds
// with -permissions work and boot, and schedules again the work kept
// that JobScheduler let go of over the restart, as work that waits for
// photos or videos to change where this Android persists none. Work
// JobScheduler kept over the restart is pending, and is left as it is,
// so none is submitted twice. It starts no Go: the work's runs do. A
// program with a receiver of its own for the phone's start calls
// GunimWork.restore from it instead, or as well, which does nothing to
// work already pending.
public final class GunimWorkBoot extends BroadcastReceiver {
	@Override
	public void onReceive(Context c, Intent i) {
		if (i != null && Intent.ACTION_BOOT_COMPLETED.equals(i.getAction())) {
			GunimWork.restore(c.getApplicationContext());
		}
	}
}
