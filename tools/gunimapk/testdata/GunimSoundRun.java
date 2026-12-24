package gunim.android;

/**
 * GunimSoundRun runs GunimSound through the steps its arguments name,
 * and prints each step with what GunimSound asked of Android for it, for
 * gunimapk's tests.
 */
public final class GunimSoundRun {
	private static String name(int timer) {
		return timer == GunimSound.LAPSE ? "lapse" : timer == GunimSound.SETTLE ? "settle" : "timer" + timer;
	}

	public static void main(String[] args) {
		boolean[] grant = {true};
		StringBuilder asked = new StringBuilder();
		GunimSound s = new GunimSound(new GunimSound.Sys() {
			@Override
			public boolean request() {
				asked.append(" request");
				return grant[0];
			}

			@Override
			public void abandon() {
				asked.append(" abandon");
			}

			@Override
			public void listen(boolean on) {
				asked.append(on ? " listen" : " unlisten");
			}

			@Override
			public void media(int action) {
				asked.append(action == GunimSound.PLAY ? " play" : action == GunimSound.PAUSE ? " pause" : " media" + action);
			}

			@Override
			public void apply() {
				asked.append(" apply");
			}

			@Override
			public void after(int timer, long ms) {
				asked.append(" after:" + name(timer) + "=" + ms / 1000 + "s");
			}

			@Override
			public void cancel(int timer) {
				asked.append(" cancel:" + name(timer));
			}
		});
		for (String step : args) {
			asked.setLength(0);
			switch (step) {
			case "gone":
				s.show(false, false, false);
				break;
			case "playing":
				s.show(true, true, false);
				break;
			case "paused":
				s.show(true, false, false);
				break;
			case "playing elsewhere":
				s.show(true, true, true);
				break;
			case "paused elsewhere":
				s.show(true, false, true);
				break;
			case "lost":
				s.focus(GunimSound.LOSS);
				break;
			case "lend":
				s.focus(GunimSound.LOSS_TRANSIENT);
				break;
			case "back":
				s.focus(GunimSound.GAIN);
				break;
			case "settle":
				s.fire(GunimSound.SETTLE);
				break;
			case "pause":
				s.userPaused();
				break;
			case "swipe":
				s.taskRemoved();
				break;
			case "noisy":
				s.noisy();
				break;
			case "lapse":
				s.fire(GunimSound.LAPSE);
				break;
			case "lending":
				asked.append(s.lending() ? " yes" : " no");
				break;
			case "refuse":
				grant[0] = false;
				break;
			default:
				throw new IllegalArgumentException("no step " + step);
			}
			System.out.println(step + ":" + asked);
		}
	}
}
