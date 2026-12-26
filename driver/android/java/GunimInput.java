package gunim.android;

import android.os.Build;
import android.text.Editable;
import android.text.InputType;
import android.text.Selection;
import android.text.SpannableStringBuilder;
import android.util.Log;
import android.view.KeyEvent;
import android.view.View;
import android.view.inputmethod.BaseInputConnection;
import android.view.inputmethod.EditorInfo;
import android.view.inputmethod.InputConnection;
import android.view.inputmethod.InputMethodManager;

/**
 * GunimInput is the soft keyboard's side of gunim's text. It keeps a
 * copy of the focused node's text, which Android's BaseInputConnection
 * edits as the keyboard asks, so every question the keyboard asks is
 * answered at once, here on the UI thread.
 *
 * Each change to the copy goes to Go as one edit: the UTF-8 bytes it
 * replaces, what it puts there, and the selection and composition after
 * it, all in bytes into Go's whole text. Edits are numbered. Go sends
 * each new state of the node's text back with the number of the last
 * edit it holds. A state behind the edits sent is left alone, since
 * the edits after it are on their way. A state level with them that
 * differs from the copy is a change of Go's, such as text the program
 * set, and the keyboard starts over from it.
 *
 * A node with no text of its own to show, such as a terminal, has no
 * state. The keyboard then sends keys, which reach Go as key presses.
 */
final class GunimInput {
	private final View view;
	private final InputMethodManager imm;
	private final SpannableStringBuilder editable = new SpannableStringBuilder();

	// The copy as Go last heard of it: its text, where the text starts
	// in Go's whole text in bytes, and the selection and the
	// composition in it, in UTF-16 units, -1 for no composition.
	private String text = "";
	private int start;
	private int selA, selB;
	private int compA = -1, compB = -1;
	private boolean hasState, multiline, secret, raw, next, search;
	// seq numbers the edits sent; batch counts the keyboard's batch
	// edits open, whose changes go together as they close.
	private long seq;
	private int batch;
	// pending is a state from Go that came during a batch edit, waiting
	// for it to close.
	private Object[] pending;

	// debug logs the keyboard's calls and the edits sent, under the tag
	// gunimime: adb shell setprop log.tag.gunimime DEBUG turns it on.
	private static final String tag = "gunimime";

	private void debug(String msg) {
		debug(msg, secret);
	}

	// What is typed into a secret field goes into no log, nor what is typed
	// into a program built to keep quiet.
	static void debug(String msg, boolean secret) {
		if (Log.isLoggable(tag, Log.DEBUG) && !Native.keepsQuiet) {
			int word = msg.indexOf(' ');
			Log.d(tag, secret && word >= 0 ? msg.substring(0, word) : msg);
		}
	}

	GunimInput(View view, InputMethodManager imm) {
		this.view = view;
		this.imm = imm;
	}

	/** hasState reports whether a node with text of its own has focus. */
	boolean hasState() {
		return hasState;
	}

	/** connect describes the text to the keyboard and connects it. */
	InputConnection connect(EditorInfo out) {
		if (!hasState) {
			out.inputType = InputType.TYPE_NULL;
		} else {
			int t = InputType.TYPE_CLASS_TEXT;
			if (secret) {
				t |= InputType.TYPE_TEXT_VARIATION_PASSWORD | InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS;
			} else if (raw) {
				t |= InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS;
			} else {
				t |= InputType.TYPE_TEXT_FLAG_AUTO_CORRECT | InputType.TYPE_TEXT_FLAG_CAP_SENTENCES;
			}
			if (multiline) {
				t |= InputType.TYPE_TEXT_FLAG_MULTI_LINE;
			}
			out.inputType = t;
		}
		out.imeOptions = EditorInfo.IME_FLAG_NO_FULLSCREEN | EditorInfo.IME_FLAG_NO_EXTRACT_UI
			| (multiline ? EditorInfo.IME_FLAG_NO_ENTER_ACTION
				: search ? EditorInfo.IME_ACTION_SEARCH : next ? EditorInfo.IME_ACTION_NEXT : EditorInfo.IME_ACTION_DONE);
		if (hasState && secret) {
			// The keyboard learns nothing of it.
			out.imeOptions |= EditorInfo.IME_FLAG_NO_PERSONALIZED_LEARNING;
		}
		out.initialSelStart = Math.min(selA, selB);
		out.initialSelEnd = Math.max(selA, selB);
		if (hasState) {
			out.initialCapsMode = android.text.TextUtils.getCapsMode(editable, out.initialSelEnd, out.inputType);
		}
		if (Build.VERSION.SDK_INT >= 30) {
			out.setInitialSurroundingText(editable);
		}
		batch = 0;
		return new Connection();
	}

	/** setState takes a state of the node's text from Go. */
	void setState(String s, int start, int a, int b, int ca, int cb, boolean multiline, boolean secret, boolean raw,
		boolean next, boolean search, long seq) {
		debug("state seq=" + seq + " (sent " + this.seq + ", batch " + batch + ") text=\"" + s + "\" sel=" + a + "," + b
			+ " comp=" + ca + "," + cb, secret || this.secret);
		if (seq != this.seq) {
			return; // behind the edits sent: a later state follows them
		}
		if (batch > 0) {
			// The keyboard is mid-edit: the state waits for the batch to
			// close, and goes in then unless the batch made an edit.
			pending = new Object[] {s, start, a, b, ca, cb, multiline, secret, raw, next, search, seq};
			return;
		}
		pending = null;
		boolean kind = !hasState || multiline != this.multiline || secret != this.secret || raw != this.raw
			|| next != this.next || search != this.search;
		hasState = true;
		this.multiline = multiline;
		this.secret = secret;
		this.raw = raw;
		this.next = next;
		this.search = search;
		if (ca == cb) {
			ca = cb = -1;
		}
		if (kind) {
			// A field of another kind: the keyboard starts over, with the
			// layout and the suggestions the kind asks for.
			this.start = start;
			text = s;
			selA = a;
			selB = b;
			compA = compB = -1;
			editable.clearSpans();
			editable.replace(0, editable.length(), s);
			Selection.setSelection(editable, a, b);
			imm.restartInput(view);
			return;
		}
		boolean changed = false;
		if (start != this.start || !s.equals(text)) {
			// A change of Go's, as a key deleting or text the program set:
			// the copy takes it in place, as Android's own fields do, and
			// the keyboard carries on. Starting it over would end a held
			// backspace after its first character.
			int p = 0;
			int most = Math.min(text.length(), s.length());
			while (p < most && text.charAt(p) == s.charAt(p)) {
				p++;
			}
			int q = 0;
			while (q < text.length() - p && q < s.length() - p
				&& text.charAt(text.length() - 1 - q) == s.charAt(s.length() - 1 - q)) {
				q++;
			}
			editable.replace(p, text.length() - q, s, p, s.length() - q);
			this.start = start;
			text = s;
			changed = true;
		}
		if (ca < 0 && compA >= 0) {
			// Go ended the composition, as a key does.
			BaseInputConnection.removeComposingSpans(editable);
			compA = compB = -1;
			changed = true;
		}
		if (changed || a != selA || b != selB) {
			selA = a;
			selB = b;
			Selection.setSelection(editable, a, b);
			imm.updateSelection(view, Math.min(a, b), Math.max(a, b), compA, compB);
		}
	}

	/**
	 * applyPending takes a state that waited for a batch edit to close.
	 * An edit the batch made has moved seq on past it, and a newer state
	 * follows that edit.
	 */
	private void applyPending() {
		Object[] p = pending;
		pending = null;
		if (p == null) {
			return;
		}
		setState((String) p[0], (Integer) p[1], (Integer) p[2], (Integer) p[3], (Integer) p[4], (Integer) p[5],
			(Boolean) p[6], (Boolean) p[7], (Boolean) p[8], (Boolean) p[9], (Boolean) p[10], (Long) p[11]);
	}

	/** clearState leaves the keyboard with no text of Go's. */
	void clearState() {
		hasState = false;
		text = "";
		selA = selB = 0;
		compA = compB = -1;
		editable.clearSpans();
		editable.clear();
		imm.restartInput(view);
	}

	/** changed sends the copy's change, once no batch edit is open. */
	private void changed() {
		if (batch == 0) {
			sync();
		}
	}

	/** sync sends Go the change since the copy was last sent, if any. */
	private void sync() {
		String now = editable.toString();
		int ss = Selection.getSelectionStart(editable);
		int se = Selection.getSelectionEnd(editable);
		if (ss < 0 || se < 0) {
			ss = se = now.length();
		}
		int cs = BaseInputConnection.getComposingSpanStart(editable);
		int ce = BaseInputConnection.getComposingSpanEnd(editable);
		if (cs > ce) {
			int t = cs;
			cs = ce;
			ce = t;
		}
		if (cs < 0 || cs == ce) {
			cs = ce = -1;
		}
		if (!hasState) {
			typed(now, cs);
			return;
		}
		if (now.equals(text) && ss == selA && se == selB && cs == compA && ce == compB) {
			return;
		}
		// The text that differs, kept whole at a surrogate pair.
		int p = 0;
		int most = Math.min(text.length(), now.length());
		while (p < most && text.charAt(p) == now.charAt(p)) {
			p++;
		}
		if (p > 0 && Character.isHighSurrogate(text.charAt(p - 1))) {
			p--;
		}
		int q = 0;
		while (q < text.length() - p && q < now.length() - p
			&& text.charAt(text.length() - 1 - q) == now.charAt(now.length() - 1 - q)) {
			q++;
		}
		if (q > 0 && Character.isLowSurrogate(text.charAt(text.length() - q))) {
			q--;
		}
		String with = now.substring(p, now.length() - q);
		int r0 = start + utf8(text, 0, p);
		int r1 = start + utf8(text, 0, text.length() - q);
		int anchor = start + utf8(now, 0, ss);
		int caret = start + utf8(now, 0, se);
		int c0 = cs < 0 ? caret : start + utf8(now, 0, cs);
		int c1 = cs < 0 ? caret : start + utf8(now, 0, ce);
		seq++;
		debug("edit seq=" + seq + " replace=" + r0 + "," + r1 + " with=\"" + with + "\" sel=" + anchor + "," + caret
			+ " comp=" + c0 + "," + c1);
		Native.edit(with, r0, r1, anchor, caret, c0, c1, seq);
		text = now;
		selA = ss;
		selB = se;
		compA = cs;
		compB = ce;
		// The keyboard learns where its own edit left the selection from
		// this, as from any other change: Gboard waits for it before it
		// deletes again for a held backspace.
		imm.updateSelection(view, Math.min(ss, se), Math.max(ss, se), cs, ce);
	}

	/**
	 * typed sends text a keyboard commits with no state, which it seldom
	 * does with keys asked for, as typed text, and empties the copy.
	 */
	private void typed(String now, int cs) {
		if (cs >= 0 || now.isEmpty()) {
			return;
		}
		Native.text(now);
		editable.clearSpans();
		editable.clear();
		imm.updateSelection(view, 0, 0, -1, -1);
	}

	/** utf8 returns how many UTF-8 bytes s takes from from to to. */
	static int utf8(String s, int from, int to) {
		int n = 0;
		for (int i = from; i < to; i++) {
			char c = s.charAt(i);
			if (c < 0x80) {
				n += 1;
			} else if (c < 0x800) {
				n += 2;
			} else if (Character.isHighSurrogate(c) && i + 1 < to && Character.isLowSurrogate(s.charAt(i + 1))) {
				n += 4;
				i++;
			} else {
				n += 3;
			}
		}
		return n;
	}

	/** Connection edits the copy as the keyboard asks. */
	private final class Connection extends BaseInputConnection {
		Connection() {
			super(view, true);
		}

		@Override
		public Editable getEditable() {
			return editable;
		}

		@Override
		public boolean beginBatchEdit() {
			debug("beginBatchEdit");
			batch++;
			return true;
		}

		@Override
		public boolean endBatchEdit() {
			debug("endBatchEdit");
			if (batch > 0 && --batch == 0) {
				sync();
				applyPending();
			}
			return batch > 0;
		}

		@Override
		public boolean commitText(CharSequence s, int cursor) {
			debug("commitText" + " " + s + " " + cursor);
			boolean ok = super.commitText(s, cursor);
			changed();
			return ok;
		}

		@Override
		public boolean setComposingText(CharSequence s, int cursor) {
			debug("setComposingText" + " " + s + " " + cursor);
			boolean ok = super.setComposingText(s, cursor);
			changed();
			return ok;
		}

		@Override
		public boolean setComposingRegion(int a, int b) {
			debug("setComposingRegion" + " " + a + " " + b);
			boolean ok = super.setComposingRegion(a, b);
			changed();
			return ok;
		}

		@Override
		public boolean finishComposingText() {
			debug("finishComposingText");
			boolean ok = super.finishComposingText();
			changed();
			return ok;
		}

		@Override
		public boolean deleteSurroundingText(int before, int after) {
			debug("deleteSurroundingText" + " " + before + " " + after);
			boolean ok = super.deleteSurroundingText(before, after);
			changed();
			return ok;
		}

		@Override
		public boolean deleteSurroundingTextInCodePoints(int before, int after) {
			debug("deleteSurroundingTextInCodePoints" + " " + before + " " + after);
			boolean ok = super.deleteSurroundingTextInCodePoints(before, after);
			changed();
			return ok;
		}

		@Override
		public boolean setSelection(int a, int b) {
			debug("setSelection" + " " + a + " " + b);
			boolean ok = super.setSelection(a, b);
			changed();
			return ok;
		}

		@Override
		public CharSequence getTextBeforeCursor(int n, int flags) {
			CharSequence r = super.getTextBeforeCursor(n, flags);
			debug("getTextBeforeCursor " + n + " -> \"" + r + "\"");
			return r;
		}

		@Override
		public CharSequence getTextAfterCursor(int n, int flags) {
			CharSequence r = super.getTextAfterCursor(n, flags);
			debug("getTextAfterCursor " + n + " -> \"" + r + "\"");
			return r;
		}

		@Override
		public int getCursorCapsMode(int reqModes) {
			int r = super.getCursorCapsMode(reqModes);
			debug("getCursorCapsMode " + reqModes + " -> " + r);
			return r;
		}

		@Override
		public android.view.inputmethod.ExtractedText getExtractedText(
			android.view.inputmethod.ExtractedTextRequest req, int flags) {
			android.view.inputmethod.ExtractedText r = super.getExtractedText(req, flags);
			debug("getExtractedText -> " + (r == null ? "null" : "\"" + r.text + "\""));
			return r;
		}

		@Override
		public boolean sendKeyEvent(KeyEvent e) {
			debug("sendKeyEvent " + e);
			return super.sendKeyEvent(e);
		}

		@Override
		public boolean performEditorAction(int action) {
			debug("performEditorAction" + " " + action);
			Native.key(true, KeyEvent.KEYCODE_ENTER, 0, 0, 0);
			Native.key(false, KeyEvent.KEYCODE_ENTER, 0, 0, 0);
			return true;
		}
	}
}
