package gunim.android;

import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.ClipData;
import android.content.Context;
import android.content.Intent;
import android.net.Uri;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.os.ParcelFileDescriptor;
import android.provider.MediaStore;
import java.io.File;
import java.io.IOException;
import java.nio.file.Files;

/**
 * GunimPhoto has the phone's own camera app take a photo, with
 * MediaStore.ACTION_IMAGE_CAPTURE, and hands it to Go as a file descriptor.
 * The camera app writes it to a file of the program's own, through
 * GunimPhotoFile, which only it may write, while it shows. All of it runs on
 * the UI thread, and there is one at a time.
 *
 * Android often ends the program's process while the camera app shows. The
 * activity keeps the file's name in its saved state, and as Android brings it
 * back with the camera app's answer, the photo goes to Go as one of no run,
 * for OnPhotoTaken.
 */
final class GunimPhoto {
	// The answers, as Go has them.
	private static final int TAKEN = 0, CANCELLED = 1, NO_APP = 2, FAILED = 3, REFUSED = 4, EMPTY = 5;

	// CODE is the camera app's request code. Go's codes lie under it, and
	// GunimConfirm's are 0x40000000 | (run & 0xffff), all of them under it
	// too, whatever the run.
	static final int CODE = 0x40010000;

	private static final String SAVED = "gunim.photo";

	private static final Handler ui = new Handler(Looper.getMainLooper());

	// waiting is the photo that waits for the activity to be in front, and up
	// the one the camera app takes, or null.
	private static GunimPhoto waiting, up;

	// front is the activity in front, or null.
	private static GunimActivity front;

	// stray is the name of the file of a photo the camera app takes for a
	// process that ended, as the activity's saved state has it, or null.
	private static String stray;

	private final long run;
	private File file;
	private Uri uri;

	private GunimPhoto(long run) {
		this.run = run;
	}

	/** folder returns the folder of the photos' files, which no backup takes. */
	static File folder(Context c) {
		return new File(c.getNoBackupFilesDir(), "gunim.photos");
	}

	/** take opens the camera app for the photo of run, once the activity is in front. */
	static void take(long run) {
		ui.post(() -> {
			waiting = new GunimPhoto(run);
			show();
		});
	}

	/**
	 * cancel closes the camera app of run, and lets go of its file, also
	 * where there is no activity to close it from: a camera app that answers
	 * later finds no file, and its answer comes to nothing, in this process
	 * or the next.
	 */
	static void cancel(long run) {
		ui.post(() -> {
			if (waiting != null && waiting.run == run) {
				waiting = null;
			}
			GunimPhoto p = up;
			if (p == null || p.run != run) {
				return;
			}
			up = null;
			GunimActivity a = Native.activity;
			if (a != null) {
				a.finishActivity(CODE);
			}
			Context c = a != null ? a : Native.app;
			if (c != null) {
				p.forget(c);
			}
		});
	}

	/**
	 * resumed says that a is in front, and paused that it is no more. The
	 * camera app answers before the activity is in front, so a photo of a
	 * process before this one that has no answer by then has none coming,
	 * and its file goes.
	 */
	static void resumed(GunimActivity a) {
		front = a;
		String name = stray;
		stray = null;
		if (name != null && !new File(folder(a), name).delete()) {
			android.util.Log.w("gunim", "the file of a photo no answer came for could not be deleted");
		}
		show();
	}

	static void paused(GunimActivity a) {
		if (front == a) {
			front = null;
		}
	}

	private static void show() {
		GunimPhoto p = waiting;
		if (p == null || front == null) {
			return;
		}
		waiting = null;
		up = p;
		int failed;
		try {
			p.start(front);
			return;
		} catch (ActivityNotFoundException e) {
			failed = NO_APP;
		} catch (SecurityException e) {
			// The program declares the camera permission, and the user
			// has not granted it.
			failed = REFUSED;
		} catch (IOException | RuntimeException e) {
			android.util.Log.w("gunim", "the camera app could not be opened: " + e);
			failed = FAILED;
		}
		up = null;
		// The answer says why there is no photo; a file left goes as the
		// program next starts.
		p.forget(front);
		p.answer(failed);
	}

	private void start(GunimActivity a) throws IOException {
		File dir = folder(a);
		if (!dir.isDirectory() && !dir.mkdirs()) {
			throw new IOException("no folder for the photo");
		}
		file = File.createTempFile("photo-", ".jpg", dir);
		uri = GunimPhotoFile.uriOf(a, file.getName());
		Intent i = new Intent(MediaStore.ACTION_IMAGE_CAPTURE);
		i.putExtra(MediaStore.EXTRA_OUTPUT, uri);
		// The grant goes with the clip, which Android would copy the
		// address to all the same.
		i.setClipData(ClipData.newRawUri("", uri));
		i.addFlags(Intent.FLAG_GRANT_WRITE_URI_PERMISSION | Intent.FLAG_GRANT_READ_URI_PERMISSION);
		a.startActivityForResult(i, CODE);
	}

	/**
	 * forget takes the grant back and deletes the file, and reports whether
	 * the file is gone. One that stays is logged, and goes as the program
	 * next starts.
	 */
	private boolean forget(Context c) {
		if (uri != null) {
			c.revokeUriPermission(uri, Intent.FLAG_GRANT_WRITE_URI_PERMISSION | Intent.FLAG_GRANT_READ_URI_PERMISSION);
		}
		if (file == null || file.delete() || !file.exists()) {
			return true;
		}
		android.util.Log.w("gunim", "the file of a photo could not be deleted");
		return false;
	}

	private void answer(int a) {
		Native.photo(run, a, -1);
	}

	/**
	 * result takes the camera app's answer, and reports whether code is
	 * its. The answer to a process that ended goes as a photo of run 0, and
	 * any other end of it as none.
	 */
	static boolean result(GunimActivity a, int code, int result) {
		if (code != CODE) {
			return false;
		}
		GunimPhoto p = up;
		if (p != null) {
			up = null;
			p.ended(a, result);
			return true;
		}
		String name = stray;
		stray = null;
		if (name == null) {
			return true;
		}
		GunimPhoto s = new GunimPhoto(0);
		s.file = new File(folder(a), name);
		s.uri = GunimPhotoFile.uriOf(a, name);
		if (!s.file.exists()) {
			// It was cancelled, and its file went with it.
			s.forget(a);
		} else if (result == Activity.RESULT_CANCELED) {
			// The user went back: no one waits to hear it.
			s.forget(a);
		} else {
			s.ended(a, result);
		}
		return true;
	}

	/** ended takes the camera app's answer: the photo, or why there is none. */
	private void ended(Context c, int result) {
		int a;
		if (result == Activity.RESULT_OK) {
			try {
				if (Files.size(file.toPath()) > 0) {
					hand(c);
					return;
				}
				a = EMPTY;
			} catch (IOException e) {
				android.util.Log.w("gunim", "the photo's file could not be read: " + e);
				a = FAILED;
			}
		} else {
			a = result == Activity.RESULT_CANCELED ? CANCELLED : FAILED;
		}
		if (!forget(c)) {
			a = FAILED;
		}
		answer(a);
	}

	/**
	 * hand gives Go the photo's file to read, and takes it out of the
	 * folder: its bytes go as Go closes it.
	 */
	private void hand(Context c) {
		ParcelFileDescriptor fd;
		try {
			fd = ParcelFileDescriptor.open(file, ParcelFileDescriptor.MODE_READ_ONLY);
		} catch (IOException e) {
			android.util.Log.w("gunim", "the photo's file could not be opened: " + e);
			forget(c);
			answer(FAILED);
			return;
		}
		if (!forget(c)) {
			// The photo would stay in the folder after it was read.
			try {
				fd.close();
			} catch (IOException e) {
				// It is let go of all the same.
			}
			answer(FAILED);
			return;
		}
		Native.photo(run, TAKEN, fd.detachFd());
	}

	/** save keeps the name of the photo's file in the activity's state, for a process that comes after this one. */
	static void save(Bundle out) {
		GunimPhoto p = up;
		String name = p != null && p.file != null ? p.file.getName() : stray;
		if (name != null) {
			out.putString(SAVED, name);
		}
	}

	/**
	 * restore takes the name of the file of a photo a process before this
	 * one asked for, from the activity's saved state, and deletes the other
	 * files, which no answer is coming for: one that Go was handed has been
	 * taken out already, and a start with no saved state comes to none.
	 */
	static void restore(Context c, Bundle state) {
		String name = state != null ? state.getString(SAVED) : null;
		GunimPhoto p = up;
		String kept = p != null && p.file != null ? p.file.getName() : null;
		// One this process asked for answers to it as it is.
		stray = GunimPhotoFile.isName(name) && !name.equals(kept) && p == null ? name : null;
		File[] files = folder(c).listFiles();
		if (files == null) {
			return;
		}
		for (File f : files) {
			String n = f.getName();
			if (!n.equals(stray) && !n.equals(kept)) {
				f.delete();
			}
		}
	}
}
