package gunim.android;

/**
 * GunimSoundRun runs GunimSound through the steps its arguments name,
 * and prints each step with what GunimSound asked of Android for it, for
 * gunimapk's tests.
 */
public final class GunimSoundRun {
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
				s.lost();
				break;
			case "lend":
				s.lend();
				break;
			case "back":
				s.back();
				break;
			case "noisy":
				s.noisy();
				break;
			case "lapse":
				asked.append(s.lapse() ? " lapsed" : "");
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
