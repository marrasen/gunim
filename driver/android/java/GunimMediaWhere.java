package gunim.android;

import java.util.ArrayList;
import java.util.List;

// GunimMediaWhere is the selection of a page of the media store's rows,
// as GunimMedia queries it: its text, with every album, ID and generation
// as an argument, never in the text, and its order. It is plain Java, so
// that it runs on a JVM for the tests.
final class GunimMediaWhere {
	// The store's media types.
	private static final int TYPE_IMAGE = 1, TYPE_VIDEO = 3;

	final String where;
	final String[] args;
	final String order;

	private GunimMediaWhere(String where, String[] args, String order) {
		this.where = where;
		this.args = args;
		this.order = order;
	}

	// of returns the selection of rows of albums, where it holds any; of
	// ids, where it holds any, as Go checks them, at most a page's worth;
	// of the kinds of flags' high bits (4 photos, 8 videos, both where
	// neither); changed after the generation after, or at it with an ID
	// above afterID where that is above 0, and every row where both are 0.
	// Before Android 11 there are no generations, and the rows come by ID.
	static GunimMediaWhere of(long[] albums, long[] ids, long after, long afterID, int flags, int sdk) {
		List<String> where = new ArrayList<>();
		List<String> args = new ArrayList<>();
		boolean photos = (flags & 4) != 0, videos = (flags & 8) != 0;
		if (photos == videos) {
			where.add("media_type IN (" + TYPE_IMAGE + "," + TYPE_VIDEO + ")");
		} else {
			where.add("media_type = " + (photos ? TYPE_IMAGE : TYPE_VIDEO));
		}
		in(where, args, "bucket_id", albums);
		in(where, args, "_id", ids);
		String order;
		if (sdk >= 30) {
			if (afterID > 0) {
				where.add("(generation_modified > ? OR (generation_modified = ? AND _id > ?))");
				args.add(Long.toString(after));
				args.add(Long.toString(after));
				args.add(Long.toString(afterID));
			} else if (after > 0) {
				where.add("generation_modified > ?");
				args.add(Long.toString(after));
			}
			// The first read takes every row, those of generation 0 too,
			// as a row from an older store may hold.
			order = "generation_modified ASC, _id ASC";
		} else {
			where.add("_id > ?");
			args.add(Long.toString(afterID));
			order = "_id ASC";
		}
		return new GunimMediaWhere(String.join(" AND ", where), args.toArray(new String[0]), order);
	}

	// in adds column IN the values, each an argument, where there are any.
	private static void in(List<String> where, List<String> args, String column, long[] values) {
		if (values == null || values.length == 0) {
			return;
		}
		StringBuilder b = new StringBuilder(column).append(" IN (");
		for (int i = 0; i < values.length; i++) {
			b.append(i == 0 ? "?" : ",?");
			args.add(Long.toString(values[i]));
		}
		where.add(b.append(')').toString());
	}
}
