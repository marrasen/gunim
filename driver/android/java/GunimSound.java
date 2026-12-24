package gunim.android;

/**
 * GunimSound decides what the media session does with Android's audio
 * focus and with the sound about to move to the speaker. GunimService
 * hands it what Go shows and what Android tells, and does what it asks
 * through Sys. It holds no Android type, so a test runs it on a plain JVM.
 *
 * A session whose sound plays on the phone holds the focus while it plays:
 * other players stop when it starts, and it pauses when another starts. A
 * call or another short sound lends the focus: the session pauses, and
 * plays again when the focus comes back, unless the loan lapses first. It
 * pauses when the sound would move to the speaker, as when headphones are
 * unplugged.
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
	}

	// The actions of Native.media.
	static final int PLAY = 1, PAUSE = 2;

	private final Sys sys;

	// playing is true while what Go shows plays on the phone. held is
	// true while the session holds the focus. lent is true while a call
	// or another short sound has it and the session paused for it, to
	// play again when it is given back. listening is true while the
	// session listens for the sound to go to the speaker.
	private boolean playing, held, lent, listening;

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
		if (this.playing != listening) {
			listening = this.playing;
			sys.listen(listening);
		}
	}

	/**
	 * lost is another player taking the focus for good: the session pauses.
	 * A session that holds no focus, as one whose sound plays elsewhere,
	 * goes on.
	 */
	void lost() {
		if (!held) {
			return;
		}
		sys.abandon();
		held = false;
		lent = false;
		sys.media(PAUSE);
	}

	/** lend is a call or another short sound taking the focus for a while. */
	void lend() {
		if (playing) {
			lent = true;
			sys.media(PAUSE);
		}
	}

	/**
	 * lending reports whether a call or another short sound has the
	 * focus, and the session paused for it, to play again when it comes
	 * back: GunimService stays in the foreground meanwhile, as Android
	 * lets no service go back to it from the background.
	 */
	boolean lending() {
		return lent;
	}

	/**
	 * lapse is a loan of the focus that lasted too long: the session gives
	 * the focus up, and plays no more when it comes back. It reports
	 * whether there was a loan to end.
	 */
	boolean lapse() {
		if (!lent) {
			return false;
		}
		sys.abandon();
		held = false;
		lent = false;
		return true;
	}

	/** back is the focus given back: a session that paused for it plays again. */
	void back() {
		if (lent) {
			lent = false;
			sys.media(PLAY);
		}
	}

	/** noisy is Android about to move the sound to the speaker. */
	void noisy() {
		if (listening) {
			sys.media(PAUSE);
		}
	}
}
