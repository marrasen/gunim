package gunim.android;

import android.content.ContentProvider;
import android.content.ContentValues;
import android.content.Context;
import android.database.Cursor;
import android.database.MatrixCursor;
import android.net.Uri;
import android.os.ParcelFileDescriptor;
import android.provider.OpenableColumns;
import java.io.File;
import java.io.FileNotFoundException;
import java.util.List;

/**
 * GunimPhotoFile hands the camera app the file a photo is to go to, as
 * content://org.gunim.phone.gunim.photo/photo-123.jpg. The provider is
 * private: only the camera app the program opens may write the file, and
 * only while it shows, by the grant of that one intent. It opens only the
 * files GunimPhoto made in its folder, and makes none.
 *
 * It runs in the process of GunimFiles, with no Go: Android often ends the
 * program's own process while the camera app shows.
 */
public final class GunimPhotoFile extends ContentProvider {
	/** authority returns the provider's authority, from the package's name. */
	static String authority(Context c) {
		return c.getPackageName() + ".gunim.photo";
	}

	/** uriOf returns the address of the file of that name in the folder. */
	static Uri uriOf(Context c, String name) {
		return new Uri.Builder().scheme("content").authority(authority(c)).appendPath(name).build();
	}

	/** isName reports whether name is one GunimPhoto gives its files. */
	static boolean isName(String name) {
		return name != null && name.matches("photo-[0-9]{1,40}\\.jpg");
	}

	private File fileOf(Uri uri) throws FileNotFoundException {
		List<String> path = uri.getPathSegments();
		String name = path.size() == 1 ? path.get(0) : null;
		if (!isName(name)) {
			throw new FileNotFoundException("no such photo");
		}
		File f = new File(GunimPhoto.folder(getContext()), name);
		if (!f.isFile()) {
			throw new FileNotFoundException("no such photo");
		}
		return f;
	}

	@Override
	public boolean onCreate() {
		return true;
	}

	@Override
	public String getType(Uri uri) {
		return "image/jpeg";
	}

	/** openFile opens the photo's file to write, or read, as the camera app asks, but makes none. */
	@Override
	public ParcelFileDescriptor openFile(Uri uri, String mode) throws FileNotFoundException {
		int m;
		try {
			m = ParcelFileDescriptor.parseMode(mode);
		} catch (IllegalArgumentException e) {
			throw new FileNotFoundException("no such mode: " + mode);
		}
		return ParcelFileDescriptor.open(fileOf(uri), m & ~ParcelFileDescriptor.MODE_CREATE);
	}

	/** query answers the name and size a camera app may ask about. */
	@Override
	public Cursor query(Uri uri, String[] projection, String selection, String[] args, String order) {
		File f;
		try {
			f = fileOf(uri);
		} catch (FileNotFoundException e) {
			return null;
		}
		if (projection == null) {
			projection = new String[] {OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE};
		}
		java.util.ArrayList<String> cols = new java.util.ArrayList<>();
		java.util.ArrayList<Object> row = new java.util.ArrayList<>();
		for (String col : projection) {
			if (OpenableColumns.DISPLAY_NAME.equals(col)) {
				cols.add(col);
				row.add(f.getName());
			} else if (OpenableColumns.SIZE.equals(col)) {
				cols.add(col);
				row.add(f.length());
			}
		}
		MatrixCursor c = new MatrixCursor(cols.toArray(new String[0]), 1);
		c.addRow(row.toArray());
		return c;
	}

	// The camera app writes the one file, and changes nothing else.

	@Override
	public Uri insert(Uri uri, ContentValues values) {
		throw new UnsupportedOperationException("gunim takes one photo to a file");
	}

	@Override
	public int delete(Uri uri, String selection, String[] args) {
		throw new UnsupportedOperationException("gunim takes one photo to a file");
	}

	@Override
	public int update(Uri uri, ContentValues values, String selection, String[] args) {
		throw new UnsupportedOperationException("gunim takes one photo to a file");
	}
}
