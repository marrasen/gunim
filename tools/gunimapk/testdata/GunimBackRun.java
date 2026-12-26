package gunim.android;

/**
 * GunimBackRun runs GunimBack through the steps its arguments name, and
 * prints each step with what GunimBack asked of Android and Go for it,
 * for gunimapk's tests. A step is "start:<progress>:<edge>",
 * "move:<progress>", "cancel", "invoke", or "keyboard", which has the
 * keyboard show for the next invoke.
 */
public final class GunimBackRun {
	public static void main(String[] args) {
		StringBuilder asked = new StringBuilder();
		boolean[] keyboard = {false};
		GunimBack b = new GunimBack(new GunimBack.Sys() {
			@Override
			public void progress(int phase, float progress, int edge) {
				String[] phases = {"started", "moved", "cancelled"};
				asked.append(' ').append(phases[phase]).append('=').append(progress).append('@').append(edge);
			}

			@Override
			public void back() {
				asked.append(" back");
			}

			@Override
			public boolean closeKeyboard() {
				boolean was = keyboard[0];
				keyboard[0] = false;
				if (was) {
					asked.append(" closed");
				}
				return was;
			}
		});
		for (String step : args) {
			asked.setLength(0);
			String[] p = step.split(":");
			switch (p[0]) {
			case "start":
				b.started(Float.parseFloat(p[1]), GunimBack.edgeOf(Integer.parseInt(p[2])));
				break;
			case "move":
				b.progressed(Float.parseFloat(p[1]), GunimBack.edgeOf(0));
				break;
			case "cancel":
				b.cancelled();
				break;
			case "invoke":
				b.invoked();
				break;
			case "keyboard":
				keyboard[0] = true;
				break;
			default:
				throw new IllegalArgumentException(step);
			}
			System.out.println(step + ":" + asked);
		}
	}
}
