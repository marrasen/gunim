package gunim.android;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

// GunimWorkBoot schedules again, as the phone starts, the work that
// JobScheduler let go of over the restart.
public final class GunimWorkBoot extends BroadcastReceiver {
	@Override
	public void onReceive(Context c, Intent i) {
		if (i != null && Intent.ACTION_BOOT_COMPLETED.equals(i.getAction())) {
			GunimWork.restore(c.getApplicationContext());
		}
	}
}
