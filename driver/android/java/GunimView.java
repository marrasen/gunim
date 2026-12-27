package gunim.android;

import android.content.Context;
import android.os.Build;
import android.view.KeyEvent;
import android.view.MotionEvent;
import android.view.SurfaceHolder;
import android.view.SurfaceView;
import android.view.View;
import android.view.inputmethod.EditorInfo;
import android.view.inputmethod.InputConnection;
import android.view.inputmethod.InputMethodManager;

/**
 * GunimView is the surface gunim draws every window into. It hands Go
 * the surface, the first finger's touches, each finger of its own, the
 * keys, and through GunimInput the soft keyboard.
 */
final class GunimView extends SurfaceView implements SurfaceHolder.Callback {
	final GunimInput input;
	private final InputMethodManager imm;
	// caret is the text caret on the surface, in pixels, empty for none.
	private final android.graphics.Rect caret = new android.graphics.Rect();
	// pointer is the id of the finger that drives the pointer, or -1,
	// and second the finger pinching with it while pinching.
	private int pointer = -1;
	private int second = -1;
	private boolean pinching;
	// backDown says the Back key went down here, before Android 13.
	private boolean backDown;
	// own holds, a bit per id, the fingers sent to Go as fingers of
	// their own and not lifted yet, the first among them in a window
	// that takes fingers; each lifts as itself, whatever
	// Native.fingers says by then. ownX and ownY are where each was
	// sent last, so a finger that stays put sends no move.
	private int own;
	private final float[] ownX = new float[32];
	private final float[] ownY = new float[32];

	GunimView(Context c) {
		super(c);
		imm = (InputMethodManager) c.getSystemService(Context.INPUT_METHOD_SERVICE);
		input = new GunimInput(this, imm);
		getHolder().addCallback(this);
		setFocusable(true);
		// The system's highlight would lie over all that gunim draws.
		setDefaultFocusHighlightEnabled(false);
		setFocusableInTouchMode(true);
	}

	// onSurface runs once the surface that remake asked for is there.
	private Runnable onSurface;

	/**
	 * remake makes the surface again, secure or not, as it is one or the
	 * other from the start, and runs ready once it is there.
	 */
	void remake(boolean secure, Runnable ready) {
		boolean focused = hasFocus();
		setVisibility(INVISIBLE);
		setSecure(secure);
		post(() -> {
			onSurface = ready;
			setVisibility(VISIBLE);
			if (focused) {
				requestFocus();
			}
		});
	}

	/** settled runs what waits for a surface, as there is one, or none comes until the view shows again. */
	void settled() {
		Runnable r = onSurface;
		onSurface = null;
		if (r != null) {
			r.run();
		}
	}

	@Override
	public void surfaceCreated(SurfaceHolder h) {}

	@Override
	public void surfaceChanged(SurfaceHolder h, int format, int width, int height) {
		float density = getResources().getDisplayMetrics().density;
		float rate = getDisplay() != null ? getDisplay().getRefreshRate() : 60;
		Native.metrics(density, rate);
		Native.surfaceChanged(h.getSurface(), width, height);
		settled();
	}

	@Override
	public void surfaceDestroyed(SurfaceHolder h) {
		// The surface goes by name: a new activity's may have come
		// already, as when Android replaces the activity at start.
		Native.surfaceDestroyed(h.getSurface());
	}

	// cut says that the touch has ended for Go, and goes on.
	private boolean cut;

	@Override
	public boolean onFilterTouchEventForSecurity(MotionEvent e) {
		boolean ok = super.onFilterTouchEventForSecurity(e);
		if (!ok && e.getActionMasked() != MotionEvent.ACTION_DOWN && !cut) {
			// A window has come over this one in the middle of a touch,
			// and the rest of it is not to be gone by.
			MotionEvent c = MotionEvent.obtain(e);
			c.setAction(MotionEvent.ACTION_CANCEL);
			onTouchEvent(c);
			c.recycle();
			cut = true;
		}
		return ok;
	}

	@Override
	public boolean onTouchEvent(MotionEvent e) {
		int action = e.getActionMasked();
		if (action == MotionEvent.ACTION_DOWN) {
			cut = false;
		} else if (cut) {
			return true;
		}
		switch (action) {
		case MotionEvent.ACTION_DOWN:
			pointer = e.getPointerId(0);
			second = -1;
			pinching = false;
			own = 0;
			requestFocus();
			// In a window that takes fingers the first finger is a
			// finger of its own too, which Go sends down with the press.
			if (Native.touch(0, pointer, e.getX(0), e.getY(0), age(e)) && pointer < 32) {
				own = 1 << pointer;
				ownX[pointer] = e.getX(0);
				ownY[pointer] = e.getY(0);
			}
			return true;
		case MotionEvent.ACTION_POINTER_DOWN: {
			int i = e.getActionIndex();
			int id = e.getPointerId(i);
			if (Native.fingers && !pinching && id >= 0 && id < 32) {
				// A finger of its own, while the first goes on as the
				// pointer.
				own |= 1 << id;
				ownX[id] = e.getX(i);
				ownY[id] = e.getY(i);
				Native.finger(0, id, ownX[id], ownY[id], age(e));
				return true;
			}
			if (pointer >= 0 && !pinching) {
				second = id;
				pinching = true;
				pinch(0, e);
			}
			return true;
		}
		case MotionEvent.ACTION_MOVE: {
			for (int k = 0; own != 0 && k < e.getPointerCount(); k++) {
				int id = e.getPointerId(k);
				if (!isOwn(id)) {
					continue;
				}
				// The samples before the newest go too, each at its time,
				// for a finger's speed as it lifts.
				for (int h = 0; h <= e.getHistorySize(); h++) {
					boolean now = h == e.getHistorySize();
					float x = now ? e.getX(k) : e.getHistoricalX(k, h);
					float y = now ? e.getY(k) : e.getHistoricalY(k, h);
					if (x != ownX[id] || y != ownY[id]) {
						ownX[id] = x;
						ownY[id] = y;
						Native.finger(1, id, x, y, now ? age(e) : age(e, h));
					}
				}
			}
			if (pinching) {
				pinch(1, e);
				return true;
			}
			int i = e.findPointerIndex(pointer);
			if (i >= 0) {
				// Android hands over a frame's moves together: the
				// samples before the newest go too, each at its time, for
				// the finger's speed as it lifts.
				for (int h = 0; h < e.getHistorySize(); h++) {
					Native.touch(1, pointer, e.getHistoricalX(i, h), e.getHistoricalY(i, h), age(e, h));
				}
				Native.touch(1, pointer, e.getX(i), e.getY(i), age(e));
			}
			return true;
		}
		case MotionEvent.ACTION_POINTER_UP: {
			int i = e.getActionIndex();
			int id = e.getPointerId(i);
			if (pinching && (id == pointer || id == second)) {
				pinch(2, e);
				pinching = false;
			} else if (!pinching && id == pointer) {
				Native.touch(2, id, e.getX(i), e.getY(i), age(e));
				pointer = -1;
			}
			// The pointer lets go before its finger lifts, so the node
			// holding the finger still holds it as the release passes.
			if (isOwn(id)) {
				own &= ~(1 << id);
				Native.finger(2, id, e.getX(i), e.getY(i), age(e));
			}
			return true;
		}
		case MotionEvent.ACTION_UP: {
			// The last finger lifts: the touch ends, whatever it became,
			// and then a finger of its own lifts as itself.
			int id = e.getPointerId(0);
			Native.touch(2, id, e.getX(0), e.getY(0), age(e));
			if (isOwn(id)) {
				Native.finger(2, id, e.getX(0), e.getY(0), age(e));
			}
			own = 0;
			pointer = -1;
			pinching = false;
			return true;
		}
		case MotionEvent.ACTION_CANCEL:
			Native.touch(3, -1, 0, 0, age(e));
			Native.finger(3, -1, 0, 0, age(e));
			own = 0;
			pointer = -1;
			pinching = false;
			return true;
		}
		return true;
	}

	/**
	 * age returns how long ago e happened, in nanoseconds: its time and
	 * System.nanoTime both count on the monotonic clock.
	 */
	private static long age(MotionEvent e) {
		long at = Build.VERSION.SDK_INT >= 34 ? e.getEventTimeNanos() : e.getEventTime() * 1000000L;
		return System.nanoTime() - at;
	}

	/** age returns how long ago the historical sample h of e was taken. */
	private static long age(MotionEvent e, int h) {
		long at = Build.VERSION.SDK_INT >= 34 ? e.getHistoricalEventTimeNanos(h) : e.getHistoricalEventTime(h) * 1000000L;
		return System.nanoTime() - at;
	}

	/** isOwn says the finger id was sent to Go as a finger of its own. */
	private boolean isOwn(int id) {
		return id >= 0 && id < 32 && (own & (1 << id)) != 0;
	}

	/** pinch hands Go the two pinching fingers. */
	private void pinch(int action, MotionEvent e) {
		int i0 = e.findPointerIndex(pointer);
		int i1 = e.findPointerIndex(second);
		if (i0 < 0 || i1 < 0) {
			return;
		}
		Native.pinch(action, e.getX(i0), e.getY(i0), e.getX(i1), e.getY(i1));
	}


	@Override
	public boolean onKeyDown(int code, KeyEvent e) {
		if (code == KeyEvent.KEYCODE_BACK) {
			// It goes back as it is let go.
			backDown = true;
			return true;
		}
		if (e.isSystem()) {
			return super.onKeyDown(code, e);
		}
		Native.key(true, code, e.getMetaState(), e.getUnicodeChar(), e.getRepeatCount());
		return true;
	}

	@Override
	public boolean onKeyUp(int code, KeyEvent e) {
		if (code == KeyEvent.KEYCODE_BACK) {
			boolean pressed = backDown && !e.isCanceled();
			backDown = false;
			if (pressed) {
				if (Native.backLeft) {
					Native.leaveApp();
				} else {
					Native.back();
				}
			}
			return true;
		}
		if (e.isSystem()) {
			return super.onKeyUp(code, e);
		}
		Native.key(false, code, e.getMetaState(), 0, 0);
		return true;
	}

	@Override
	public void onWindowFocusChanged(boolean focused) {
		super.onWindowFocusChanged(focused);
		// An old activity's view, losing the focus after its
		// replacement came, speaks no more for the program.
		if (Native.view == this) {
			Native.focus(focused);
		}
	}

	/**
	 * watchKeyboard tells Go how much of the view the soft keyboard
	 * covers, on each frame as it slides in and out, so the driver can
	 * slide the windows with it. The activity leaves the view its full
	 * size meanwhile.
	 *
	 * The window's decor view hears the insets, and passes nothing on,
	 * so the watch sits there and lets the decor go on as before. It
	 * tells of the system bars too, for watchInsets.
	 */
	@android.annotation.TargetApi(30)
	void watchKeyboard(View decor) {
		decor.setOnApplyWindowInsetsListener((v, insets) -> {
			reportKeyboard(insets);
			return v.onApplyWindowInsets(insets);
		});
		decor.setWindowInsetsAnimationCallback(new android.view.WindowInsetsAnimation.Callback(
			android.view.WindowInsetsAnimation.Callback.DISPATCH_MODE_CONTINUE_ON_SUBTREE) {
			@Override
			public android.view.WindowInsets onProgress(android.view.WindowInsets insets,
				java.util.List<android.view.WindowInsetsAnimation> running) {
				reportKeyboard(insets);
				return insets;
			}
		});
	}

	// covered is the keyboard's height over the view last reported.
	private int covered = -1;

	// safe is the system's bars' reach last reported, top, right,
	// bottom and left.
	private final int[] safe = {-1, -1, -1, -1};

	/**
	 * watchInsets tells Go how far in from each edge the system bars and
	 * the camera's cutout reach over the view, which lies under them.
	 * Before Android 11 it is the decor's own listener; from Android 11
	 * watchKeyboard's listener tells both.
	 */
	@SuppressWarnings("deprecation")
	void watchInsets(View decor) {
		if (android.os.Build.VERSION.SDK_INT >= 30) {
			return;
		}
		decor.setOnApplyWindowInsetsListener((v, insets) -> {
			reportSafe(insets.getSystemWindowInsetTop(), insets.getSystemWindowInsetRight(),
				insets.getSystemWindowInsetBottom(), insets.getSystemWindowInsetLeft());
			return v.onApplyWindowInsets(insets);
		});
		decor.requestApplyInsets();
	}

	private void reportSafe(int top, int right, int bottom, int left) {
		if (safe[0] == top && safe[1] == right && safe[2] == bottom && safe[3] == left) {
			return;
		}
		safe[0] = top;
		safe[1] = right;
		safe[2] = bottom;
		safe[3] = left;
		Native.insets(top, right, bottom, left);
	}

	@android.annotation.TargetApi(30)
	private void reportKeyboard(android.view.WindowInsets insets) {
		int ime = insets.getInsets(android.view.WindowInsets.Type.ime()).bottom;
		int nav = insets.getInsets(android.view.WindowInsets.Type.navigationBars()).bottom;
		android.graphics.Insets bars = insets.getInsets(
			android.view.WindowInsets.Type.systemBars() | android.view.WindowInsets.Type.displayCutout());
		reportSafe(bars.top, bars.right, bars.bottom, bars.left);
		// The view runs to the screen's bottom, under the navigation bar,
		// so the keyboard covers all of its own height.
		int px = Math.max(0, ime);
		GunimInput.debug("insets ime=" + ime + " nav=" + nav + " visible=" + insets.isVisible(android.view.WindowInsets.Type.ime()), false);
		if (px != covered) {
			covered = px;
			Native.keyboard(px);
		}
	}

	/**
	 * setCaret keeps where the text caret is. In the activity's pan mode,
	 * Android slides the window up, as the keyboard opens, far enough to
	 * show the focused view's focused rectangle above it; for a gunim
	 * window that is the caret, with a line's room below it.
	 */
	void setCaret(int x0, int y0, int x1, int y1) {
		caret.set(x0, y0, x1, y1 + (y1 - y0));
		invalidate();
	}

	@Override
	public void getFocusedRect(android.graphics.Rect r) {
		if (caret.isEmpty() || !input.hasState()) {
			super.getFocusedRect(r);
			return;
		}
		r.set(caret);
	}

	@Override
	public boolean onCheckIsTextEditor() {
		return input.hasState();
	}

	@Override
	public InputConnection onCreateInputConnection(EditorInfo out) {
		return input.connect(out);
	}

	/** closeKeyboard closes the soft keyboard, and reports whether it showed. */
	@android.annotation.TargetApi(30)
	boolean closeKeyboard() {
		android.view.WindowInsets in = getRootWindowInsets();
		return in != null && in.isVisible(android.view.WindowInsets.Type.ime())
			&& imm.hideSoftInputFromWindow(getWindowToken(), 0);
	}

	/**
	 * showKeyboard shows the soft keyboard, for a text field the user has
	 * tapped, and hides it. A node with no text of its own, which takes
	 * keys from a hardware keyboard, leaves it down.
	 */
	void showKeyboard(boolean show) {
		if (show && input.hasState()) {
			// The keyboard starts from the text as it is now, as it would
			// for a field it had not seen, so a word it put away while
			// hidden, or text the program set, reads right.
			requestFocus();
			imm.restartInput(this);
			imm.showSoftInput(this, 0);
		} else if (!show) {
			imm.hideSoftInputFromWindow(getWindowToken(), 0);
		}
	}
}
