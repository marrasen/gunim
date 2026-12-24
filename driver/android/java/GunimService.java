package gunim.android;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.media.AudioAttributes;
import android.media.AudioFocusRequest;
import android.media.AudioManager;
import android.media.MediaMetadata;
import android.media.session.MediaSession;
import android.media.session.PlaybackState;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;

/**
 * GunimService shows what a gunim program plays in Android's media
 * controls, through a media session, on the lock screen, in quick
 * settings and in a media notification, and keeps the program running
 * while it plays in the background, as a foreground service. A media
 * notification needs no leave to notify. The controls' buttons go to Go
 * as Native.media; Go hands it what plays through Native.nowPlaying.
 *
 * GunimSound decides what the session does with the audio focus and
 * with the sound about to move to the speaker: it holds the focus while
 * the sound plays on the phone, and leaves the phone's audio alone while
 * it plays elsewhere.
 *
 * Android 12 and later let no service go back to the foreground while the
 * program is in the background. So the service stays there while a call
 * or another short sound has the focus and the session paused for it, to
 * play on when it comes back, for LEND at the most. Where Android refuses
 * the foreground all the same, Go hears it through Native.kept.
 */
public class GunimService extends Service {
	private static final String CHANNEL = "gunim.playing";
	private static final int ID = 1;
	// LONG is the timeout of a posted notification that should stay, 30
	// days in milliseconds. Not Long.MAX_VALUE: Android adds it to the
	// time since boot, and the sum would overflow into the past.
	private static final long LONG = 30L * 24 * 60 * 60 * 1000;
	// LEND is how long the service stays in the foreground, paused, while
	// a call or another short sound has the focus, in milliseconds: 10
	// minutes, as Media3's MediaSessionService keeps a paused player
	// there. A loan that lasts longer lapses: the service leaves the
	// foreground, and the session plays no more when the focus comes back.
	private static final long LEND = 10L * 60 * 1000;

	// The notification's buttons, as the actions of the intents they
	// send the service.
	private static final String PLAY = "gunim.play", PAUSE = "gunim.pause",
		NEXT = "gunim.next", PREVIOUS = "gunim.previous";

	/** State is what plays, as Go last told. */
	static final class State {
		final boolean playing, elsewhere;
		final String title, artist, album;
		// linger is how long a paused notification stays, in
		// milliseconds, or 0 for as long as Go leaves it.
		final long length, position, linger;
		final Bitmap art;

		State(boolean playing, boolean elsewhere, String title, String artist, String album, long length, long position,
			long linger, byte[] art) {
			this.playing = playing;
			this.elsewhere = elsewhere;
			this.title = title;
			this.artist = artist;
			this.album = album;
			this.length = length;
			this.position = position;
			this.linger = linger;
			this.art = art != null ? BitmapFactory.decodeByteArray(art, 0, art.length) : null;
		}
	}

	// state is what plays; running is the service while it runs.
	// starting is true from a start of the service for the foreground
	// until its onStartCommand has put it there.
	private static State state;
	private static GunimService running;
	private static boolean starting;

	// session is the media session, made the first time something shows
	// and released as nothing does. It belongs to the process, not to the
	// service: Android stops a service out of the foreground after a while
	// in the background, while a paused player's notification stays, and
	// the controls in it and on the lock screen go on reaching the session.
	private static MediaSession session;

	// sound decides what to do with the audio focus, and focus is the
	// request it asks for; both are made the first time something shows.
	private static GunimSound sound;
	private static AudioFocusRequest focus;

	// handler runs lapse on the UI thread, LEND after the focus is lent.
	private static final Handler handler = new Handler(Looper.getMainLooper());
	private static final Runnable lapse = () -> {
		if (sound != null && sound.lapse() && running != null) {
			running.apply();
		}
	};

	// told is what Go last heard through Native.kept: null while Android
	// keeps the program running as it plays, or nothing needs it to, and
	// why it refused otherwise.
	private static String told;
	private static boolean toldOnce;

	// noisy tells sound when Android is about to move its sound to the
	// speaker; it listens while sound asks.
	private static final BroadcastReceiver noisy = new BroadcastReceiver() {
		@Override
		public void onReceive(Context c, Intent i) {
			if (AudioManager.ACTION_AUDIO_BECOMING_NOISY.equals(i.getAction())) {
				sound.noisy();
			}
		}
	};

	/**
	 * show shows st in the media controls, starting the service the
	 * first time the program shows something, playing or paused, or takes
	 * the controls away for null. It runs on the UI thread.
	 */
	static void show(Context app, State st) {
		state = st;
		if (app == null || !declared(app)) {
			return;
		}
		sound(app).show(st != null, st != null && st.playing, st != null && st.elsewhere);
		if (!sound.lending()) {
			handler.removeCallbacks(lapse);
		}
		if (st == null) {
			kept(null);
			if (!starting) {
				// The next show starts a new service, and does not
				// hand its state to this one while it stops.
				running = null;
				app.stopService(new Intent(app, GunimService.class));
			}
			// else a service started for the foreground must take it
			// before it stops, or Android ends the program:
			// onStartCommand takes it, and apply stops the service, as
			// nothing shows.
			//
			// A paused session's notification is detached from the
			// service, and outlives it, and the process too: one an
			// earlier process left goes as well.
			app.getSystemService(NotificationManager.class).cancel(ID);
			if (session != null) {
				session.setActive(false);
				session.release();
				session = null;
			}
			return;
		}
		present(session(app), st);
		if (running != null) {
			running.apply();
			return;
		}
		// A paused player shows too, as one that plays elsewhere does
		// when the program starts: the service starts in the
		// foreground, as a start must, and apply takes it out again.
		try {
			app.startForegroundService(new Intent(app, GunimService.class));
			starting = true;
		} catch (IllegalStateException e) {
			// Android 12 and later start no foreground service for a
			// program in the background, as when the sound starts to
			// play on another device: the controls show as a
			// notification alone, and the next show tries again.
			app.getSystemService(NotificationManager.class).notify(ID, notification(app, session, true));
			kept(st.playing ? Native.said(e) : null);
		}
	}

	/**
	 * kept tells Go whether Android keeps the program running as it plays:
	 * refused is null where it does, or where nothing plays, and says why
	 * it refused otherwise. Go hears each change.
	 */
	private static void kept(String refused) {
		if (toldOnce && java.util.Objects.equals(told, refused)) {
			return;
		}
		toldOnce = true;
		told = refused;
		Native.kept(refused);
	}

	/**
	 * session returns the media session, made through app the first time,
	 * active, with its buttons going to Go.
	 */
	private static MediaSession session(Context app) {
		if (session != null) {
			return session;
		}
		session = new MediaSession(app, "gunim");
		session.setCallback(new MediaSession.Callback() {
			@Override
			public void onPlay() {
				Native.media(1, 0);
			}

			@Override
			public void onPause() {
				Native.media(2, 0);
			}

			@Override
			public void onSkipToNext() {
				Native.media(4, 0);
			}

			@Override
			public void onSkipToPrevious() {
				Native.media(5, 0);
			}

			@Override
			public void onStop() {
				Native.media(6, 0);
			}

			@Override
			public void onSeekTo(long ms) {
				Native.media(7, ms);
			}
		});
		session.setActive(true);
		return session;
	}

	/** present shows st in session s: what plays, how far, and what the controls may do. */
	private static void present(MediaSession s, State st) {
		MediaMetadata.Builder m = new MediaMetadata.Builder()
			.putString(MediaMetadata.METADATA_KEY_TITLE, st.title)
			.putString(MediaMetadata.METADATA_KEY_ARTIST, st.artist)
			.putString(MediaMetadata.METADATA_KEY_ALBUM, st.album);
		if (st.length > 0) {
			m.putLong(MediaMetadata.METADATA_KEY_DURATION, st.length);
		}
		if (st.art != null) {
			m.putBitmap(MediaMetadata.METADATA_KEY_ALBUM_ART, st.art);
		}
		s.setMetadata(m.build());
		long actions = PlaybackState.ACTION_PLAY | PlaybackState.ACTION_PAUSE | PlaybackState.ACTION_PLAY_PAUSE
			| PlaybackState.ACTION_SKIP_TO_NEXT | PlaybackState.ACTION_SKIP_TO_PREVIOUS | PlaybackState.ACTION_STOP;
		if (st.length > 0) {
			// The controls' bar seeks only what has a length.
			actions |= PlaybackState.ACTION_SEEK_TO;
		}
		s.setPlaybackState(new PlaybackState.Builder()
			.setActions(actions)
			.setState(st.playing ? PlaybackState.STATE_PLAYING : PlaybackState.STATE_PAUSED, st.position,
				st.playing ? 1f : 0f)
			.build());
	}

	/**
	 * sound returns the session's GunimSound, made the first time, which
	 * asks Android for the focus and listens for the speaker through app.
	 * It and the focus's changes run on the UI thread.
	 */
	private static GunimSound sound(Context app) {
		if (sound != null) {
			return sound;
		}
		AudioManager am = app.getSystemService(AudioManager.class);
		focus = new AudioFocusRequest.Builder(AudioManager.AUDIOFOCUS_GAIN)
			.setAudioAttributes(new AudioAttributes.Builder()
				.setUsage(AudioAttributes.USAGE_MEDIA)
				.setContentType(AudioAttributes.CONTENT_TYPE_MUSIC)
				.build())
			.setOnAudioFocusChangeListener(new Focus(app.getPackageName()))
			.build();
		sound = new GunimSound(new GunimSound.Sys() {
			@Override
			public boolean request() {
				return am.requestAudioFocus(focus) == AudioManager.AUDIOFOCUS_REQUEST_GRANTED;
			}

			@Override
			public void abandon() {
				am.abandonAudioFocusRequest(focus);
			}

			@Override
			public void listen(boolean on) {
				if (on) {
					app.registerReceiver(noisy, new IntentFilter(AudioManager.ACTION_AUDIO_BECOMING_NOISY));
				} else {
					app.unregisterReceiver(noisy);
				}
			}

			@Override
			public void media(int action) {
				Native.media(action, 0);
			}
		});
		return sound;
	}

	// known is true once declared has looked, and has its answer.
	private static boolean known, has;

	/**
	 * declared reports whether the program's manifest holds the service:
	 * gunimapk puts it there for -permissions playback alone. A program
	 * without it plays while it is in front, with no media controls.
	 */
	private static boolean declared(Context app) {
		if (!known) {
			known = true;
			try {
				app.getPackageManager().getServiceInfo(new android.content.ComponentName(app, GunimService.class), 0);
				has = true;
			} catch (android.content.pm.PackageManager.NameNotFoundException e) {
				has = false;
			}
		}
		return has;
	}

	/**
	 * Focus hands the focus's changes to sound. Android tells
	 * requests apart by their listener's toString, which for a lambda
	 * is the same in every gunim program, so it names the package.
	 */
	private static final class Focus implements AudioManager.OnAudioFocusChangeListener {
		private final String pkg;

		Focus(String pkg) {
			this.pkg = pkg;
		}

		@Override
		public void onAudioFocusChange(int change) {
			switch (change) {
			case AudioManager.AUDIOFOCUS_LOSS:
				handler.removeCallbacks(lapse);
				sound.lost();
				break;
			case AudioManager.AUDIOFOCUS_LOSS_TRANSIENT:
				sound.lend();
				if (sound.lending()) {
					handler.removeCallbacks(lapse);
					handler.postDelayed(lapse, LEND);
				}
				break;
			case AudioManager.AUDIOFOCUS_GAIN:
				handler.removeCallbacks(lapse);
				sound.back();
				break;
			default:
				// Android lowers the volume itself for a sound
				// that only asks the session to duck.
			}
		}

		@Override
		public String toString() {
			return "gunim.focus:" + pkg;
		}
	}

	@Override
	public void onCreate() {
		super.onCreate();
		running = this;
	}

	@Override
	public IBinder onBind(Intent i) {
		return null;
	}

	@Override
	public int onStartCommand(Intent i, int flags, int startId) {
		// A start must put the service in the foreground, a button's
		// included; apply takes it out again while paused, or stops the
		// service where nothing shows.
		starting = false;
		foreground();
		String a = i != null ? i.getAction() : null;
		if (PLAY.equals(a)) {
			Native.media(1, 0);
		} else if (PAUSE.equals(a)) {
			Native.media(2, 0);
		} else if (NEXT.equals(a)) {
			Native.media(4, 0);
		} else if (PREVIOUS.equals(a)) {
			Native.media(5, 0);
		}
		apply();
		return START_NOT_STICKY;
	}

	@Override
	public void onDestroy() {
		if (running == this) {
			running = null;
		}
		// The session stays while its notification does: show(null)
		// releases it.
		super.onDestroy();
	}

	/**
	 * apply shows the state in the notification, which show has shown in
	 * the session: in the foreground while it plays, and while it is paused
	 * for a call, to play on after it; and only shown while it is paused
	 * otherwise, so Android may let the program go.
	 */
	private void apply() {
		State st = state;
		if (st == null) {
			// The next show starts a new service, and does not hand its
			// state to this one while it stops.
			if (running == this) {
				running = null;
			}
			stopSelf();
			return;
		}
		if (st.playing || sound != null && sound.lending()) {
			foreground();
		} else {
			stopForeground(STOP_FOREGROUND_DETACH);
			getSystemService(NotificationManager.class).notify(ID, notification(this, session, true));
			kept(null);
		}
	}

	/**
	 * foreground puts the service in the foreground with the notification.
	 * Android 12 and later may refuse while the program is in the
	 * background: the notification then shows alone, Go hears why where it
	 * plays, and the next apply tries again.
	 */
	private void foreground() {
		State st = state;
		try {
			Notification n = notification(this, session, false);
			if (android.os.Build.VERSION.SDK_INT >= 29) {
				startForeground(ID, n, android.content.pm.ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK);
			} else {
				startForeground(ID, n);
			}
			kept(null);
		} catch (IllegalStateException | SecurityException e) {
			// ForegroundServiceStartNotAllowedException is an
			// IllegalStateException; Android 14 throws a
			// SecurityException where the manifest lacks the type's
			// permission.
			getSystemService(NotificationManager.class).notify(ID, notification(this, session, true));
			kept(st != null && st.playing ? Native.said(e) : null);
		}
	}

	/**
	 * notification is the media notification of what plays, made through
	 * c, for session s, or for no session while the service is not running.
	 * A posted one, which goes to NotificationManager.notify and not to
	 * startForeground, always has a timeout: the state's linger while
	 * paused, so that Android takes it away also from a program it has
	 * frozen, and LONG otherwise. Android 13 and older keep the alarm of an
	 * earlier timeout when the notification is posted again without one,
	 * and that alarm would take away the later notification, a playing one
	 * too; a new timeout replaces it. One in the foreground has none, as
	 * the alarm leaves a foreground notification alone.
	 */
	private static Notification notification(Context c, MediaSession s, boolean posted) {
		NotificationManager nm = c.getSystemService(NotificationManager.class);
		if (nm.getNotificationChannel(CHANNEL) == null) {
			CharSequence name = c.getApplicationInfo().loadLabel(c.getPackageManager());
			NotificationChannel ch = new NotificationChannel(CHANNEL, name, NotificationManager.IMPORTANCE_LOW);
			ch.setShowBadge(false);
			nm.createNotificationChannel(ch);
		}
		State st = state;
		boolean playing = st != null && st.playing;
		Intent open = c.getPackageManager().getLaunchIntentForPackage(c.getPackageName());
		Notification.MediaStyle style = new Notification.MediaStyle().setShowActionsInCompactView(0, 1, 2);
		if (s != null) {
			style.setMediaSession(s.getSessionToken());
		}
		Notification.Builder b = new Notification.Builder(c, CHANNEL)
			.setSmallIcon(android.R.drawable.ic_media_play)
			.setContentTitle(st != null ? st.title : "")
			.setContentText(st != null ? st.artist : "")
			.setContentIntent(PendingIntent.getActivity(c, 0, open,
				PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT))
			.setOngoing(playing)
			.setVisibility(Notification.VISIBILITY_PUBLIC)
			.setCategory(Notification.CATEGORY_TRANSPORT)
			.addAction(action(c, android.R.drawable.ic_media_previous, "Previous", PREVIOUS))
			.addAction(playing ? action(c, android.R.drawable.ic_media_pause, "Pause", PAUSE)
				: action(c, android.R.drawable.ic_media_play, "Play", PLAY))
			.addAction(action(c, android.R.drawable.ic_media_next, "Next", NEXT))
			.setStyle(style);
		if (st != null && st.art != null) {
			b.setLargeIcon(st.art);
		}
		if (posted) {
			b.setTimeoutAfter(!playing && st != null && st.linger > 0 ? st.linger : LONG);
		}
		return b.build();
	}

	private static Notification.Action action(Context c, int icon, String title, String what) {
		Intent i = new Intent(c, GunimService.class).setAction(what);
		PendingIntent p = PendingIntent.getForegroundService(c, what.hashCode(), i, PendingIntent.FLAG_IMMUTABLE);
		return new Notification.Action.Builder(android.graphics.drawable.Icon.createWithResource(c, icon), title, p).build();
	}
}
