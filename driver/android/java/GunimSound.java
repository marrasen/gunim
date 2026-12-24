package gunim.android;

/**
 * GunimSound decides what the media session does with Android's audio
 * focus and with the sound about to move to the speaker, and when
 * GunimService looks again at whether it stays in the foreground.
 * GunimService hands it what Go shows and what Android tells, and does
 * what it asks through Sys. It holds no Android type, so a test runs it
 * on a plain JVM.
 *
 * A session whose sound plays on the phone holds the focus while it plays:
 * other players stop when it starts, and it pauses when another starts. A
 * call or another short sound lends the focus: the session pauses, and
 * plays again when the focus comes back. It pauses when the sound would
 * move to the speaker, as when headphones are unplugged.
 *
 * Android 12 and later let no service go back to the foreground while the
 * program is in the background, so GunimService stays there through a
 * loan, while lending is true. A loan ends, and the session plays no more
 * when the focus comes back, where it lasts longer than LEND, where the
 * user pauses, where the sound would move to the speaker, where the user
 * swipes the task away, and where another player takes the focus for
 * good. Each time, and SETTLE after the focus comes back, as Go may not
 * play after all, the service is asked to apply what it shows again.
 *
 * A session whose sound plays elsewhere, on another device it controls,
 * leaves the phone's audio alone: it takes no focus, so other players go
 * on, and it pauses neither for them, nor for a call, nor at an unplug.
 */
final class GunimSound {
	/** Sys is what GunimSound asks of Android. */
	interface Sys {
		/** request asks for the audio focus, and reports whether it is granted. */
		boolean request();

		/** abandon gives the focus up. */
		void abandon();

		/** listen starts or stops listening for the sound to go to the speaker. */
		void listen(boolean on);

		/** media sends Go a media action, as Native.media. */
		void media(int action);

		/**
		 * apply has the service apply what it shows again: in the
		 * foreground while it plays, or while lending, and out of it
		 * otherwise.
		 */
		void apply();

		/** after has fire(timer) called ms milliseconds from now, in place of an earlier call it has yet to make. */
		void after(int timer, long ms);

		/** cancel takes back the call of fire(timer) that after asked for. */
		void cancel(int timer);
	}

	// The actions of Native.media.
	static final int PLAY = 1, PAUSE = 2;

	// The focus changes, as AudioManager numbers them.
	static final int GAIN = 1, LOSS = -1, LOSS_TRANSIENT = -2;

	// The timers: LAPSE ends a loan LEND after it began, and SETTLE has
	// the service apply again SETTLE_MS after the focus came back.
	static final int LAPSE = 1, SETTLE = 2;

	// LEND is how long a loan of the focus lasts at the most, in
	// milliseconds: 10 minutes, as Media3's MediaSessionService keeps a
	// paused player in the foreground. SETTLE_MS is how long Go has to
	// play again after the focus comes back.
	static final long LEND = 10L * 60 * 1000, SETTLE_MS = 10L * 1000;

	private final Sys sys;

	// playing is true while what Go shows plays on the phone. held is
	// true while the session holds the focus. lent is true while a call
	// or another short sound has it and the session paused for it, to
	// play again when it is given back. listening is true while the
	// session listens for the sound to go to the speaker: while it plays,
	// and while lent, so an unplug during a call ends the loan.
	// lapsing is true while the LAPSE timer runs.
	private boolean playing, held, lent, listening, lapsing;

	GunimSound(Sys sys) {
		this.sys = sys;
	}

	/**
	 * show takes what Go shows: on is false for nothing, playing is true
	 * while it plays, and elsewhere true while its sound plays on another
	 * device. It asks for the focus when the sound starts to play on the
	 * phone, and gives it up when it stops, when the user pauses it, or
	 * when the sound moves elsewhere. It keeps the focus through a pause
	 * it made for a call, to get it back when the call ends.
	 */
	void show(boolean on, boolean playing, boolean elsewhere) {
		boolean here = on && !elsewhere;
		this.playing = here && playing;
		if (this.playing) {
			if (!held || lent) {
				if (sys.request()) {
					held = true;
					lent = false;
				} else {
					// A call has the focus: the session stays
					// paused, and plays again when a lent focus
					// comes back.
					sys.media(PAUSE);
				}
			}
		} else if (held && (!lent || !here)) {
			sys.abandon();
			held = false;
			lent = false;
		}
		stopLapse();
		relisten();
	}

	/** focus takes a change of the focus, as AudioManager tells it. */
	void focus(int change) {
		switch (change) {
		case LOSS:
			// The session pauses, where it holds the focus; one that
			// paused for a call already hears no show, so the service
			// applies here.
			boolean was = lent;
			lost();
			stopLapse();
			if (was) {
				sys.apply();
			}
			break;
		case LOSS_TRANSIENT:
			lend();
			if (lent) {
				lapsing = true;
				sys.after(LAPSE, LEND);
			}
			break;
		case GAIN:
			if (lent) {
				back();
				// Go may not play after all, as one that can't:
				// the service looks again later, as Android would
				// refuse it the way back if it left now.
				sys.after(SETTLE, SETTLE_MS);
			}
			stopLapse();
			break;
		default:
			// Android lowers the volume itself for a sound that only
			// asks the session to duck.
		}
	}

	/** fire is the timer that after asked for. */
	void fire(int timer) {
		if (timer == LAPSE) {
			lapsing = false;
			if (lapse()) {
				sys.apply();
			}
		} else if (timer == SETTLE) {
			sys.apply();
		}
	}

	/**
	 * userPaused is the user pausing from the media controls, as from the
	 * lock screen or a headset's button: a loan ends, so the sound starts
	 * no more of itself when a call ends.
	 */
	void userPaused() {
		end();
	}

	/** taskRemoved is the user swiping the task away: a loan ends, where nothing plays. */
	void taskRemoved() {
		if (!playing) {
			end();
		}
	}

	/** lending reports whether a call or another short sound has the focus, and the session paused for it, to play again when it comes back. */
	boolean lending() {
		return lent;
	}

	/**
	 * lapse ends a loan of the focus: the session gives the focus up, and
	 * plays no more when it comes back. It reports whether there was a
	 * loan to end.
	 */
	boolean lapse() {
		if (!lent) {
			return false;
		}
		sys.abandon();
		held = false;
		lent = false;
		relisten();
		return true;
	}

	/** noisy is Android about to move the sound to the speaker: a session that plays pauses, and a loan ends. */
	void noisy() {
		if (!end() && listening) {
			sys.media(PAUSE);
		}
	}

	/** end ends a loan, and has the service apply again; it reports whether there was one. */
	private boolean end() {
		if (!lapse()) {
			return false;
		}
		stopLapse();
		sys.apply();
		return true;
	}

	/** stopLapse cancels the LAPSE timer, where it runs and no loan needs it. */
	private void stopLapse() {
		if (lapsing && !lent) {
			lapsing = false;
			sys.cancel(LAPSE);
		}
	}

	/** relisten listens for the sound to go to the speaker while it plays or is lent. */
	private void relisten() {
		boolean want = playing || lent;
		if (want != listening) {
			listening = want;
			sys.listen(want);
		}
	}

	/**
	 * lost is another player taking the focus for good: the session pauses.
	 * A session that holds no focus, as one whose sound plays elsewhere,
	 * goes on.
	 */
	private void lost() {
		if (!held) {
			return;
		}
		sys.abandon();
		held = false;
		lent = false;
		relisten();
		sys.media(PAUSE);
	}

	/** lend is a call or another short sound taking the focus for a while. */
	private void lend() {
		if (playing) {
			lent = true;
			sys.media(PAUSE);
		}
	}

	/** back is the focus given back: a session that paused for it plays again. */
	private void back() {
		lent = false;
		sys.media(PLAY);
	}
}
