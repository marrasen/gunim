package gunim.android;

import android.content.ContentResolver;
import android.content.ContentUris;
import android.content.Context;
import android.database.Cursor;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.CancellationSignal;
import android.os.OperationCanceledException;
import android.os.ParcelFileDescriptor;
import android.provider.MediaStore;
import java.io.FileNotFoundException;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

// GunimMedia reads the media store for Go's driver.MediaReader, on the
// calling thread, a goroutine's. Each call answers with the bytes
// GunimMediaCodec writes; Go holds every field to bounds as it reads them.
final class GunimMedia {
	// What call does, as mediacodec.go numbers it.
	static final int VERSION = 1, ALBUMS = 2, ROWS = 3, OPEN = 4, STAMP = 5, CANCEL = 6;

	// The kinds, as driver.MediaKind numbers them, and the store's own.
	static final int PHOTO = 1, VIDEO = 2;
	private static final int TYPE_IMAGE = 1, TYPE_VIDEO = 3;

	// ROWS' flags.
	static final int PENDING = 1, TRASHED = 2;

	// signals holds the calls under way that Go may cancel, by its handle.
	private static final Map<Long, CancellationSignal> signals = new ConcurrentHashMap<>();

	private GunimMedia() {}

	// call does what for Go, with handle as its call's, and the rest of
	// its arguments as what it does takes them.
	static byte[] call(int what, long handle, long[] albums, long a, long b, long c, int flags, int limit) {
		if (what == CANCEL) {
			CancellationSignal s = signals.get(handle);
			if (s != null) {
				s.cancel();
			}
			return null;
		}
		Context cx = Native.app;
		if (cx == null) {
			return GunimMediaCodec.fail(GunimMediaCodec.FAILED, "no application");
		}
		if (Native.access(GunimAccess.PHOTOS) == GunimAccess.NONE) {
			return GunimMediaCodec.fail(GunimMediaCodec.PERMISSION, null);
		}
		CancellationSignal signal = new CancellationSignal();
		signals.put(handle, signal);
		try {
			switch (what) {
			case VERSION:
				return version(cx);
			case ALBUMS:
				return albums(cx.getContentResolver(), signal);
			case ROWS:
				return rows(cx.getContentResolver(), signal, albums, a, b, flags, limit);
			case OPEN:
				return open(cx, signal, (int) a, b);
			case STAMP:
				return stamp(cx.getContentResolver(), signal, (int) a, b);
			default:
				return GunimMediaCodec.fail(GunimMediaCodec.FAILED, "no such call");
			}
		} catch (SecurityException e) {
			return GunimMediaCodec.fail(GunimMediaCodec.PERMISSION, null);
		} catch (OperationCanceledException e) {
			return GunimMediaCodec.fail(GunimMediaCodec.FAILED, "cancelled");
		} catch (RuntimeException e) {
			return GunimMediaCodec.fail(GunimMediaCodec.FAILED, String.valueOf(e));
		} finally {
			signals.remove(handle);
		}
	}

	// external is the volume of every card and the phone's own storage.
	private static String external() {
		return Build.VERSION.SDK_INT >= 29 ? MediaStore.VOLUME_EXTERNAL : "external";
	}

	private static Uri files() {
		return MediaStore.Files.getContentUri(external());
	}

	// one is the place of the row of kind and id.
	private static Uri one(int kind, long id) {
		Uri all = kind == VIDEO
			? MediaStore.Video.Media.getContentUri(external())
			: MediaStore.Images.Media.getContentUri(external());
		return ContentUris.withAppendedId(all, id);
	}

	// version answers the store's version and newest generation. The
	// external volumes share one database, and so one generation.
	private static byte[] version(Context cx) {
		String v = "";
		long gen = 0;
		if (Build.VERSION.SDK_INT >= 30) {
			v = MediaStore.getVersion(cx, MediaStore.VOLUME_EXTERNAL_PRIMARY);
			gen = MediaStore.getGeneration(cx, MediaStore.VOLUME_EXTERNAL_PRIMARY);
		} else if (Build.VERSION.SDK_INT >= 29) {
			v = MediaStore.getVersion(cx);
		}
		return new GunimMediaCodec(GunimMediaCodec.OK).str(v).i64(gen).bytes();
	}

	// args returns a query's arguments.
	private static Bundle args(String where, String[] whereArgs, String order, int limit, int flags) {
		Bundle q = new Bundle();
		q.putString(ContentResolver.QUERY_ARG_SQL_SELECTION, where);
		q.putStringArray(ContentResolver.QUERY_ARG_SQL_SELECTION_ARGS, whereArgs);
		q.putString(ContentResolver.QUERY_ARG_SQL_SORT_ORDER, order);
		if (limit > 0) {
			q.putInt(ContentResolver.QUERY_ARG_LIMIT, limit);
		}
		if (Build.VERSION.SDK_INT >= 30) {
			if ((flags & PENDING) != 0) {
				q.putInt(MediaStore.QUERY_ARG_MATCH_PENDING, MediaStore.MATCH_INCLUDE);
			}
			if ((flags & TRASHED) != 0) {
				q.putInt(MediaStore.QUERY_ARG_MATCH_TRASHED, MediaStore.MATCH_INCLUDE);
			}
		}
		return q;
	}

	// albums answers every bucket that holds photos or videos, in one pass
	// over the store's rows, newest first: each with its count and its
	// newest row as cover. At most 1000.
	private static byte[] albums(ContentResolver r, CancellationSignal signal) {
		String[] cols = {"_id", "media_type", "bucket_id", "bucket_display_name"};
		Map<Long, long[]> counts = new LinkedHashMap<>();
		Map<Long, String> names = new LinkedHashMap<>();
		try (Cursor c = r.query(files(), cols, args("media_type IN (" + TYPE_IMAGE + "," + TYPE_VIDEO + ")", null,
				"date_added DESC, _id DESC", 0, 0), signal)) {
			if (c == null) {
				return GunimMediaCodec.fail(GunimMediaCodec.FAILED, "the media store answered nothing");
			}
			while (c.moveToNext()) {
				long bucket = c.getLong(2);
				long[] n = counts.get(bucket);
				if (n == null) {
					if (counts.size() >= 1000) {
						continue;
					}
					n = new long[] {0, c.getLong(0), c.getInt(1) == TYPE_VIDEO ? VIDEO : PHOTO};
					counts.put(bucket, n);
					names.put(bucket, c.getString(3));
				}
				n[0]++;
			}
		}
		GunimMediaCodec out = new GunimMediaCodec(GunimMediaCodec.OK).i32(counts.size());
		for (Map.Entry<Long, long[]> e : counts.entrySet()) {
			long[] n = e.getValue();
			out.album(e.getKey(), names.get(e.getKey()), n[0], n[1], (int) n[2]);
		}
		return out.bytes();
	}

	// rows answers a page of rows: of albums, where it holds any; of the
	// kinds of flags' high bits (4 photos, 8 videos, both where neither);
	// changed after the generation after, or at it with an ID above afterID
	// where that is above 0. Before Android 11 there are no generations,
	// and the rows come by ID.
	private static byte[] rows(ContentResolver r, CancellationSignal signal, long[] albums, long after, long afterID,
			int flags, int limit) {
		int sdk = Build.VERSION.SDK_INT;
		boolean gens = sdk >= 30;
		List<String> where = new ArrayList<>();
		List<String> whereArgs = new ArrayList<>();
		boolean photos = (flags & 4) != 0, videos = (flags & 8) != 0;
		if (photos == videos) {
			where.add("media_type IN (" + TYPE_IMAGE + "," + TYPE_VIDEO + ")");
		} else {
			where.add("media_type = " + (photos ? TYPE_IMAGE : TYPE_VIDEO));
		}
		if (albums != null && albums.length > 0) {
			StringBuilder in = new StringBuilder("bucket_id IN (");
			for (int i = 0; i < albums.length; i++) {
				in.append(i == 0 ? "?" : ",?");
				whereArgs.add(Long.toString(albums[i]));
			}
			where.add(in.append(')').toString());
		}
		String order;
		if (gens) {
			if (afterID > 0) {
				where.add("(generation_modified > ? OR (generation_modified = ? AND _id > ?))");
				whereArgs.add(Long.toString(after));
				whereArgs.add(Long.toString(after));
				whereArgs.add(Long.toString(afterID));
			} else if (after > 0) {
				where.add("generation_modified > ?");
				whereArgs.add(Long.toString(after));
			}
			// The first read takes every row, those of generation 0 too,
			// as a row from an older store may hold.
			order = "generation_modified ASC, _id ASC";
		} else {
			where.add("_id > ?");
			whereArgs.add(Long.toString(afterID));
			order = "_id ASC";
		}
		List<String> cols = new ArrayList<>(java.util.Arrays.asList("_id", "media_type", "_display_name", "_size",
			"mime_type", "datetaken", "date_added", "date_modified", "bucket_id", "bucket_display_name"));
		if (sdk >= 29) {
			cols.addAll(java.util.Arrays.asList("relative_path", "is_pending", "owner_package_name"));
		}
		if (gens) {
			cols.addAll(java.util.Arrays.asList("is_trashed", "generation_added", "generation_modified"));
		}
		// One more than a page says whether there are more.
		Bundle q = args(String.join(" AND ", where), whereArgs.toArray(new String[0]), order, limit + 1, flags);
		try (Cursor c = r.query(files(), cols.toArray(new String[0]), q, signal)) {
			if (c == null) {
				return GunimMediaCodec.fail(GunimMediaCodec.FAILED, "the media store answered nothing");
			}
			// Each row follows a 1, and the page ends in a 0 and whether there are more.
			GunimMediaCodec page = new GunimMediaCodec(GunimMediaCodec.OK);
			int n = 0;
			boolean more = false;
			while (c.moveToNext()) {
				if (n == limit) {
					more = true;
					break;
				}
				n++;
				boolean ten = sdk >= 29;
				page.row(c.getLong(0), c.getInt(1) == TYPE_VIDEO ? VIDEO : PHOTO, c.getString(2), c.getLong(3),
					c.getString(4), c.getLong(5), c.getLong(6), c.getLong(7), c.getLong(8), c.getString(9),
					ten ? c.getString(10) : null, ten && c.getInt(11) != 0, ten ? c.getString(12) : null,
					gens && c.getInt(13) != 0, gens ? c.getLong(14) : 0, gens ? c.getLong(15) : 0);
			}
			return page.end(more).bytes();
		}
	}

	// stamp answers what the row of kind and id is now: its generation, size
	// and time of change, or GONE.
	private static byte[] stamp(ContentResolver r, CancellationSignal signal, int kind, long id) {
		String[] cols = Build.VERSION.SDK_INT >= 30
			? new String[] {"generation_modified", "_size", "date_modified"}
			: new String[] {"_id", "_size", "date_modified"};
		try (Cursor c = r.query(one(kind, id), cols, args(null, null, null, 0, 0), signal)) {
			if (c == null || !c.moveToFirst()) {
				return GunimMediaCodec.fail(GunimMediaCodec.GONE, null);
			}
			long gen = Build.VERSION.SDK_INT >= 30 ? c.getLong(0) : 0;
			return new GunimMediaCodec(GunimMediaCodec.OK).i64(gen).i64(c.getLong(1)).i64(c.getLong(2)).bytes();
		}
	}

	// open answers a file descriptor of the bytes of the row of kind and id,
	// for Go to own, whether they are the file's own, their size, and the
	// row's stamp as it opened. They are the file's own where the
	// application may read where photos were taken, by setRequireOriginal,
	// and always before Android 10, which hid nothing.
	private static byte[] open(Context cx, CancellationSignal signal, int kind, long id) {
		ContentResolver r = cx.getContentResolver();
		byte[] before = stamp(r, signal, kind, id);
		if (before[0] != GunimMediaCodec.OK) {
			return before;
		}
		Uri u = one(kind, id);
		boolean original = Build.VERSION.SDK_INT < 29;
		ParcelFileDescriptor fd = null;
		try {
			if (!original && Native.access(GunimAccess.MEDIA_LOCATION) == GunimAccess.ALL) {
				try {
					fd = r.openFileDescriptor(MediaStore.setRequireOriginal(u), "r", signal);
					original = true;
				} catch (UnsupportedOperationException | SecurityException e) {
					fd = null;
				}
			}
			if (fd == null) {
				fd = r.openFileDescriptor(u, "r", signal);
			}
		} catch (FileNotFoundException e) {
			return GunimMediaCodec.fail(GunimMediaCodec.GONE, null);
		}
		if (fd == null) {
			return GunimMediaCodec.fail(GunimMediaCodec.GONE, null);
		}
		long size = fd.getStatSize();
		int raw = fd.detachFd();
		GunimMediaCodec out = new GunimMediaCodec(GunimMediaCodec.OK).i32(raw).i8(original ? 1 : 0).i64(size);
		// The stamp as it opened, without its status byte.
		byte[] head = out.bytes();
		byte[] all = new byte[head.length + before.length - 1];
		System.arraycopy(head, 0, all, 0, head.length);
		System.arraycopy(before, 1, all, head.length, before.length - 1);
		return all;
	}
}
