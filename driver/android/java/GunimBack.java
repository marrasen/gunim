package gunim.android;

/**
 * GunimBack hands the back gesture to Go while the program takes Back. On
 * Android 14 and later the system tells of the gesture as the finger
 * moves, and GunimBack passes its progress on, so a page can follow it,
 * then the Back as the finger lets go, or the gesture called off. Before
 * Android 14, and for the system's button, only the Back comes. It holds
 * no Android type, so a test runs it on a plain JVM; GunimActivity hands
 * it what the system tells and does what it asks through Sys.
 *
 * The soft keyboard takes a Back first, while it shows: a gesture that
 * ends in closing it is called off for Go, as Go has followed it.
 */
final class GunimBack {
	/** The phases sent with progress, as Go's input.BackPhase. */
	static final int STARTED = 0, MOVED = 1, CANCELLED = 2;

	/** The edges a gesture comes from, as Go's input.BackEdge. */
	static final int EDGE_NONE = 0, EDGE_LEFT = 1, EDGE_RIGHT = 2;

	/** Sys is what GunimBack asks of Android and of Go. */
	interface Sys {
		/** progress tells Go of the gesture under way. */
		void progress(int phase, float progress, int edge);

		/** back tells Go of the Back. */
		void back();

		/** closeKeyboard closes the soft keyboard, and reports whether it showed. */
		boolean closeKeyboard();
	}

	private final Sys sys;
	// following says Go has heard the start of a gesture, and not yet its end.
	private boolean following;
	private int edge = EDGE_NONE;

	GunimBack(Sys sys) {
		this.sys = sys;
	}

	/** started is the system's onBackStarted. */
	void started(float progress, int edge) {
		if (following) {
			// The end of the one before never came.
			sys.progress(CANCELLED, 0, this.edge);
		}
		following = true;
		this.edge = edge;
		sys.progress(STARTED, clamp(progress), edge);
	}

	/** progressed is the system's onBackProgressed. */
	void progressed(float progress, int edge) {
		if (following) {
			sys.progress(MOVED, clamp(progress), this.edge);
		}
	}

	/** cancelled is the system's onBackCancelled. */
	void cancelled() {
		if (following) {
			following = false;
			sys.progress(CANCELLED, 0, edge);
		}
	}

	/** invoked is the system's onBackInvoked: the gesture let go, or the button pressed. */
	void invoked() {
		boolean was = following;
		following = false;
		if (sys.closeKeyboard()) {
			if (was) {
				sys.progress(CANCELLED, 0, edge);
			}
			return;
		}
		sys.back();
	}

	/** edgeOf turns the system's BackEvent swipe edge into Go's. */
	static int edgeOf(int swipeEdge) {
		switch (swipeEdge) {
		case 0: // BackEvent.EDGE_LEFT
			return EDGE_LEFT;
		case 1: // BackEvent.EDGE_RIGHT
			return EDGE_RIGHT;
		default: // BackEvent.EDGE_NONE, from Android 15
			return EDGE_NONE;
		}
	}

	private static float clamp(float p) {
		return Math.max(0, Math.min(1, p));
	}
}
