Noto Sans Symbols and Noto Sans Symbols 2, from Debian's fonts-noto-core,
under the SIL Open Font License 1.1 (https://openfontlicense.org). The
WebAssembly build embeds them for the symbols Inter lacks (▶ ◀ ⏪ ⏩ ⚙),
since a browser gives Go no system fonts to fall back on.

Inter 4.1, regular, semibold and their italics (Inter-Regular.ttf,
Inter-SemiBold.ttf, Inter-Italic.ttf and Inter-SemiBoldItalic.ttf, from
extras/ttf in the release's Inter-4.1.zip, unchanged), by The Inter Project
Authors, under the SIL Open Font License 1.1 in LICENSE-Inter.txt
(https://github.com/rsms/inter). text.Inter reads them, and text.Default
and widget.Font, BoldFont, ItalicFont and BoldItalicFont default to them.

DejaVu Sans Mono 2.37 (DejaVuSansMono.ttf, the regular style, unchanged),
from the DejaVu fonts (https://dejavu-fonts.github.io/), under the Bitstream
Vera licence with DejaVu's changes in the public domain, in
LICENSE-DejaVu.txt. text.DejaVuSansMono reads it, and widget.MonoFont
defaults to it.
