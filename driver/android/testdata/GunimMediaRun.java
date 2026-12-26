package gunim.android;

// GunimMediaRun prints, as hex, one line for each answer of the media
// store's that mediacodec_test.go reads, as GunimMediaCodec writes them:
// a page of rows, among them those another app wrote badly; albums; the
// store's version; a file opened; a failure; and a page too long.
public final class GunimMediaRun {
	public static void main(String[] args) {
		StringBuilder huge = new StringBuilder();
		for (int i = 0; i < 5000; i++) {
			huge.append('\u00e5');
		}
		// A page: a photo as the camera writes one, a video another app
		// wrote badly, and a row with no ID; more follow.
		GunimMediaCodec page = new GunimMediaCodec(GunimMediaCodec.OK)
			.row(42, 1, "IMG_0042.JPG", 4_000_000, "image/jpeg", 1_700_000_000_123L, 1_700_000_001, 1_700_000_002, -77,
				"Camera", "DCIM/Camera/", false, "com.example.camera", false, 10, 11)
			.row(43, 2, huge.toString(), -9, "Not a type", -5, 99_999_999_999L, 0, 5, "Clips\u0000\n", null, true,
				"no such package!", true, -3, 12)
			.row(0, 1, "no id", 1, "image/png", 0, 0, 0, 0, null, null, false, null, false, 0, 13)
			.end(true);
		print(page.bytes());
		GunimMediaCodec albums = new GunimMediaCodec(GunimMediaCodec.OK).i32(3)
			.album(5, "Screenshots", 3, 9, 1)
			.album(-77, "Camera", 900, 42, 2)
			.album(8, "Empty", 0, 0, 0);
		print(albums.bytes());
		print(new GunimMediaCodec(GunimMediaCodec.OK).str("1a2b").i64(1234).bytes());
		print(new GunimMediaCodec(GunimMediaCodec.OK).i32(17).i8(1).i64(4_000_000).i64(11).i64(4_000_000).i64(1_700_000_002)
			.bytes());
		print(GunimMediaCodec.fail(GunimMediaCodec.FAILED, "java.lang.IllegalStateException: no"));
		print(GunimMediaCodec.fail(GunimMediaCodec.PERMISSION, null));
		print(GunimMediaCodec.fail(GunimMediaCodec.GONE, null));
		GunimMediaCodec tooLong = new GunimMediaCodec(GunimMediaCodec.OK);
		for (int i = 0; i < 3; i++) {
			tooLong.row(i + 1, 1, "x", 1, "image/png", 0, 0, 0, 0, null, null, false, null, false, 0, i + 1);
		}
		print(tooLong.end(false).bytes());
		System.out.flush();
	}

	private static void print(byte[] b) {
		StringBuilder s = new StringBuilder();
		for (byte x : b) {
			s.append(String.format("%02x", x & 0xff));
		}
		System.out.println(s);
	}
}
