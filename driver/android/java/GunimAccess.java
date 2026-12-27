package gunim.android;

import java.util.LinkedHashSet;
import java.util.Set;

// GunimAccess names the Android permissions behind each of
// driver.Permission's, by its number, and works out how much of one is
// granted. It is plain Java, with the system's answers handed in, so that
// it runs on a JVM for the tests.
final class GunimAccess {
	// What is granted of a permission, as driver.Access numbers it.
	static final int NONE = 0, LIMITED = 1, ALL = 2;

	// driver.Permission's numbers.
	static final int MUSIC = 1, MICROPHONE = 2, NOTIFICATIONS = 3, CAMERA = 4, PHOTOS = 5, MEDIA_LOCATION = 6,
		VIDEOS = 7;

	static final String STORAGE = "android.permission.READ_EXTERNAL_STORAGE";
	static final String AUDIO = "android.permission.READ_MEDIA_AUDIO";
	static final String IMAGES = "android.permission.READ_MEDIA_IMAGES";
	static final String VIDEO = "android.permission.READ_MEDIA_VIDEO";
	static final String SELECTED = "android.permission.READ_MEDIA_VISUAL_USER_SELECTED";
	static final String LOCATION = "android.permission.ACCESS_MEDIA_LOCATION";

	// Granted says whether the system has granted the permission of a name.
	interface Granted {
		boolean has(String name);
	}

	private GunimAccess() {}

	// names returns the permissions to ask for p on Android sdk, or null
	// where there is none to ask for. Reading music is its own permission
	// since Android 13, and part of reading storage before; so are photos
	// and videos, which Android 14 and later grant in part where the
	// permission for the photos picked is asked for too. Videos alone ask
	// for videos alone, and for those picked, which cover both kinds. Messages need
	// asking for since Android 13 alone, and a photo's place since Android
	// 10, before which nothing hid it.
	static String[] names(int p, int sdk) {
		switch (p) {
		case MUSIC:
			return sdk >= 33 ? new String[] {AUDIO} : new String[] {STORAGE};
		case MICROPHONE:
			return new String[] {"android.permission.RECORD_AUDIO"};
		case NOTIFICATIONS:
			return sdk >= 33 ? new String[] {"android.permission.POST_NOTIFICATIONS"} : null;
		case CAMERA:
			return new String[] {"android.permission.CAMERA"};
		case PHOTOS:
			if (sdk >= 34) {
				return new String[] {IMAGES, VIDEO, SELECTED};
			}
			return sdk >= 33 ? new String[] {IMAGES, VIDEO} : new String[] {STORAGE};
		case MEDIA_LOCATION:
			return sdk >= 29 ? new String[] {LOCATION} : null;
		case VIDEOS:
			if (sdk >= 34) {
				return new String[] {VIDEO, SELECTED};
			}
			return sdk >= 33 ? new String[] {VIDEO} : new String[] {STORAGE};
		default:
			return null;
		}
	}

	// namesOf returns the permissions to ask for all of ps, the
	// driver.Permission numbers as bits of a mask, in one prompt, each once.
	static String[] namesOf(int mask, int sdk) {
		Set<String> all = new LinkedHashSet<>();
		for (int p = 1; p < 31; p++) {
			if ((mask & (1 << p)) == 0) {
				continue;
			}
			String[] n = names(p, sdk);
			if (n != null) {
				for (String s : n) {
					all.add(s);
				}
			}
		}
		return all.toArray(new String[0]);
	}

	// access returns how much of p is granted on Android sdk. Photos are
	// all where either reading images or videos is granted, videos where
	// reading videos is, and either is limited where only those the user
	// picked are, on Android 14 and later; a photo's place is granted where
	// nothing hides it. Messages are left to the caller, as the user may
	// turn them off apart from the permission.
	static int access(int p, int sdk, Granted g) {
		if ((p == PHOTOS || p == VIDEOS) && sdk >= 33) {
			if (g.has(VIDEO) || (p == PHOTOS && g.has(IMAGES))) {
				return ALL;
			}
			return sdk >= 34 && g.has(SELECTED) ? LIMITED : NONE;
		}
		if (p == MEDIA_LOCATION && sdk < 29) {
			return ALL;
		}
		String[] n = names(p, sdk);
		if (n == null) {
			return NONE;
		}
		for (String s : n) {
			if (!g.has(s)) {
				return NONE;
			}
		}
		return ALL;
	}
}
