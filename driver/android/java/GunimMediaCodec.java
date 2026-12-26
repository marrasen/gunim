package gunim.android;

import java.io.ByteArrayOutputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.nio.charset.StandardCharsets;

// GunimMediaCodec writes what the media store answers for Go to read, in
// driver/android/mediacodec.go: a status byte, and then, for an answer
// that is not a failure, its fields, each number big-endian, each text a
// length in bytes and its UTF-8, -1 for none. It is plain Java, so that
// it runs on a JVM for the tests.
final class GunimMediaCodec {
	// The statuses, as mediacodec.go reads them.
	static final int OK = 0, PERMISSION = 1, GONE = 2, FAILED = 3;

	// MAX_CHARS is the most of a text that is written: another app wrote
	// it, and Go cuts it shorter still.
	static final int MAX_CHARS = 4096;

	private final ByteArrayOutputStream bytes = new ByteArrayOutputStream();
	private final DataOutputStream out = new DataOutputStream(bytes);

	GunimMediaCodec(int status) {
		i8(status);
	}

	// fail returns an answer of status, with message for FAILED.
	static byte[] fail(int status, String message) {
		GunimMediaCodec c = new GunimMediaCodec(status);
		c.str(message);
		return c.bytes();
	}

	GunimMediaCodec i8(int v) {
		try {
			out.writeByte(v);
		} catch (IOException e) {
			throw new IllegalStateException(e);
		}
		return this;
	}

	GunimMediaCodec i32(int v) {
		try {
			out.writeInt(v);
		} catch (IOException e) {
			throw new IllegalStateException(e);
		}
		return this;
	}

	GunimMediaCodec i64(long v) {
		try {
			out.writeLong(v);
		} catch (IOException e) {
			throw new IllegalStateException(e);
		}
		return this;
	}

	GunimMediaCodec str(String s) {
		if (s == null) {
			return i32(-1);
		}
		if (s.length() > MAX_CHARS) {
			int end = MAX_CHARS;
			if (Character.isHighSurrogate(s.charAt(end - 1))) {
				end--;
			}
			s = s.substring(0, end);
		}
		byte[] b = s.getBytes(StandardCharsets.UTF_8);
		i32(b.length);
		bytes.write(b, 0, b.length);
		return this;
	}

	// row writes a row of a page, after the 1 that says one follows, as
	// mediacodec.go's decodeRows reads it: taken in milliseconds, added and
	// modified in seconds, as the store holds them.
	GunimMediaCodec row(long id, int kind, String name, long size, String mime, long taken, long added, long modified,
			long bucket, String bucketName, String path, boolean pending, String owner, boolean trashed, long genAdded,
			long genModified) {
		return i8(1).i64(id).i8(kind).str(name).i64(size).str(mime).i64(taken).i64(added).i64(modified).i64(bucket)
			.str(bucketName).str(path).i8(pending ? 1 : 0).str(owner).i8(trashed ? 1 : 0).i64(genAdded).i64(genModified);
	}

	// end ends a page of rows, saying whether there are more.
	GunimMediaCodec end(boolean more) {
		return i8(0).i8(more ? 1 : 0);
	}

	// album writes an album, as decodeAlbums reads it, after their count.
	GunimMediaCodec album(long bucket, String name, long count, long cover, int coverKind) {
		return i64(bucket).str(name).i64(count).i64(cover).i8(coverKind);
	}

	byte[] bytes() {
		return bytes.toByteArray();
	}
}
