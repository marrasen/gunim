package markdown

import (
	"strings"
	"sync"

	"github.com/marrasen/gunim/emoji"
)

// shortNames are the names GitHub gives common emoji where they differ from Unicode's own.
var shortNames = map[string]string{
	"+1": "👍", "thumbsup": "👍", "-1": "👎", "thumbsdown": "👎", "ok_hand": "👌", "wave": "👋", "clap": "👏",
	"pray": "🙏", "muscle": "💪", "raised_hands": "🙌", "point_right": "👉", "point_left": "👈", "point_up": "☝️",
	"point_down": "👇", "v": "✌️", "crossed_fingers": "🤞", "handshake": "🤝", "fist": "✊", "punch": "👊",
	"hand": "✋", "writing_hand": "✍️", "eyes": "👀", "brain": "🧠",
	"smile": "😄", "smiley": "😃", "grinning": "😀", "grin": "😁", "laughing": "😆", "satisfied": "😆", "joy": "😂",
	"rofl": "🤣", "slightly_smiling_face": "🙂", "wink": "😉", "blush": "😊", "innocent": "😇", "heart_eyes": "😍",
	"star_struck": "🤩", "kissing_heart": "😘", "yum": "😋", "stuck_out_tongue": "😛", "stuck_out_tongue_winking_eye": "😜",
	"hugs": "🤗", "thinking": "🤔", "neutral_face": "😐", "expressionless": "😑", "no_mouth": "😶", "smirk": "😏",
	"unamused": "😒", "roll_eyes": "🙄", "grimacing": "😬", "relieved": "😌", "pensive": "😔", "sleeping": "😴",
	"mask": "😷", "dizzy_face": "😵", "exploding_head": "🤯", "cowboy_hat_face": "🤠", "partying_face": "🥳",
	"sunglasses": "😎", "nerd_face": "🤓", "confused": "😕", "worried": "😟", "open_mouth": "😮", "hushed": "😯",
	"astonished": "😲", "flushed": "😳", "pleading_face": "🥺", "fearful": "😨", "cold_sweat": "😰", "cry": "😢",
	"sob": "😭", "scream": "😱", "disappointed": "😞", "sweat": "😓", "sweat_smile": "😅", "weary": "😩", "tired_face": "😫",
	"yawning_face": "🥱", "triumph": "😤", "rage": "😡", "angry": "😠", "shrug": "🤷", "facepalm": "🤦",
	"heart": "❤️", "broken_heart": "💔", "sparkling_heart": "💖", "poop": "💩", "hankey": "💩", "ghost": "👻", "skull": "💀",
	"robot": "🤖", "100": "💯", "boom": "💥", "collision": "💥", "dizzy": "💫", "sweat_drops": "💦", "dash": "💨",
	"zzz": "💤", "speech_balloon": "💬", "thought_balloon": "💭", "tada": "🎉", "gift": "🎁", "trophy": "🏆",
	"art": "🎨", "star": "⭐", "star2": "🌟", "zap": "⚡", "sunny": "☀️", "cloud": "☁️", "snowflake": "❄️",
	"rainbow": "🌈", "ocean": "🌊", "earth_africa": "🌍", "earth_americas": "🌎", "earth_asia": "🌏", "moon": "🌔",
	"dog": "🐶", "cat": "🐱", "beetle": "🪲", "penguin": "🐧", "whale": "🐳", "turtle": "🐢", "bee": "🐝",
	"coffee": "☕", "beer": "🍺", "beers": "🍻", "pizza": "🍕", "cake": "🍰", "birthday": "🎂", "apple": "🍎",
	"car": "🚗", "ship": "🚢", "boat": "⛵", "sailboat": "⛵", "anchor": "⚓", "airplane": "✈️", "house": "🏠",
	"computer": "💻", "iphone": "📱", "keyboard": "⌨️", "floppy_disk": "💾", "cd": "💿", "camera": "📷", "bulb": "💡",
	"flashlight": "🔦", "book": "📖", "books": "📚", "memo": "📝", "pencil": "📝", "pencil2": "✏️", "email": "📧",
	"envelope": "✉️", "package": "📦", "mailbox": "📫", "calendar": "📆", "date": "📅", "clipboard": "📋", "pushpin": "📌",
	"round_pushpin": "📍", "paperclip": "📎", "scissors": "✂️", "chart_with_upwards_trend": "📈",
	"chart_with_downwards_trend": "📉", "bar_chart": "📊", "mag": "🔍", "mag_right": "🔎", "lock": "🔒", "unlock": "🔓",
	"key": "🔑", "wrench": "🔧", "hammer": "🔨", "gear": "⚙️", "link": "🔗", "bell": "🔔", "no_bell": "🔕",
	"loudspeaker": "📢", "mega": "📣", "hourglass": "⌛", "hourglass_flowing_sand": "⏳", "watch": "⌚", "alarm_clock": "⏰",
	"stopwatch": "⏱️", "construction": "🚧", "rotating_light": "🚨", "traffic_light": "🚥", "checkered_flag": "🏁",
	"triangular_flag_on_post": "🚩", "white_check_mark": "✅", "heavy_check_mark": "✔️", "ballot_box_with_check": "☑️",
	"x": "❌", "negative_squared_cross_mark": "❎", "heavy_plus_sign": "➕", "heavy_minus_sign": "➖", "question": "❓",
	"exclamation": "❗", "heavy_exclamation_mark": "❗", "bangbang": "‼️", "no_entry_sign": "🚫", "stop_sign": "🛑",
	"o": "⭕", "red_circle": "🔴", "large_blue_circle": "🔵", "white_circle": "⚪", "black_circle": "⚫",
	"arrow_right": "➡️", "arrow_left": "⬅️", "arrow_up": "⬆️", "arrow_down": "⬇️", "arrows_counterclockwise": "🔄",
	"leftwards_arrow_with_hook": "↩️", "information_source": "ℹ️", "copyright": "©️", "registered": "®️", "tm": "™️",
	"new": "🆕", "free": "🆓", "up": "🆙", "cool": "🆒", "ok": "🆗", "sos": "🆘",
}

// emojiNames maps Unicode's names, as rocket and test_tube, to their emoji.
var emojiNames = sync.OnceValue(func() map[string]string {
	m := map[string]string{}
	under := strings.NewReplacer(" ", "_", "-", "_", "’", "", "'", "", ":", "", ",", "", ".", "")
	for _, g := range emoji.Groups() {
		for _, e := range g.Emoji {
			m[under.Replace(strings.ToLower(e.Name))] = e.Text
		}
	}
	return m
})

// shortcodes puts emoji in the place of their names between colons, as :rocket:, outside code and addresses. A name
// nobody knows stays as it is.
func shortcodes(spans []span) []span {
	for i := range spans {
		s := &spans[i]
		if s.style&mono == 0 && s.pic == nil && strings.Count(s.text, ":") > 1 && !strings.Contains(s.text, "://") {
			s.text = withEmoji(s.text)
		}
	}
	return spans
}

func withEmoji(s string) string {
	var b strings.Builder
	for {
		i := strings.IndexByte(s, ':')
		if i < 0 {
			break
		}
		n := strings.IndexFunc(s[i+1:], func(r rune) bool {
			return (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '_' && r != '+' && r != '-'
		})
		b.WriteString(s[:i])
		s = s[i:]
		if n > 0 && s[n+1] == ':' {
			name := s[1 : n+1]
			e, ok := shortNames[name]
			if !ok {
				e, ok = emojiNames()[name]
			}
			if ok {
				b.WriteString(e)
				s = s[n+2:]
				continue
			}
		}
		b.WriteByte(':')
		s = s[1:]
	}
	b.WriteString(s)
	return b.String()
}
