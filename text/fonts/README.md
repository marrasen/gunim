Noto Sans Symbols and Noto Sans Symbols 2, from Debian's fonts-noto-core,
under the SIL Open Font License 1.1 (https://openfontlicense.org). The
WebAssembly build embeds them for the symbols Inter lacks (▶ ◀ ⏪ ⏩ ⚙),
since a browser gives Go no system fonts to fall back on.

Inter 4.1, regular, medium, semibold and their italics (Inter-Regular.ttf,
Inter-Medium.ttf, Inter-SemiBold.ttf, Inter-Italic.ttf,
Inter-MediumItalic.ttf and Inter-SemiBoldItalic.ttf, from extras/ttf in the
release's Inter-4.1.zip, unchanged), by The Inter Project Authors, under the
SIL Open Font License 1.1 in LICENSE-Inter.txt
(https://github.com/rsms/inter). text.Inter reads them, at text.Regular,
text.Medium or text.SemiBold, and text.InterRegular, InterItalic,
InterMedium, InterMediumItalic, InterSemiBold and InterSemiBoldItalic read
one each. text.Default and widget.Font, MediumFont, BoldFont, ItalicFont and
BoldItalicFont default to them. A program carries the files of the faces it
names.

DejaVu Sans Mono 2.37, in four styles, unchanged: DejaVuSansMono.ttf
(regular, "Book"), DejaVuSansMono-Bold.ttf, DejaVuSansMono-Oblique.ttf and
DejaVuSansMono-BoldOblique.ttf. They are from the DejaVu fonts
(https://dejavu-fonts.github.io/), under the Bitstream Vera licence with
DejaVu's changes in the public domain, in LICENSE-DejaVu.txt. Each file's
name table reads family "DejaVu Sans Mono" and "Version 2.37".

All four come from one build: Ubuntu 24.04's fonts-dejavu-mono 2.37-8,
built from the upstream 2.37 source, at
http://archive.ubuntu.com/ubuntu/pool/main/f/fonts-dejavu/fonts-dejavu-mono_2.37-8_all.deb
(SHA-256 8a599d6553307db7ecb795d2f0e5a301e03234afc75c7358b0ba43466454c89a),
in usr/share/fonts/truetype/dejavu/. The regular face came first, from that
build. The files in the GitHub release
(https://github.com/dejavu-fonts/dejavu-fonts/releases/tag/version_2_37,
dejavu-fonts-ttf-2.37.tar.bz2) hold the same glyphs, advances and line
metrics, but differ byte for byte, as fontforge built them in 2016, so the
other three styles are from Ubuntu's build too.

    c805f9436dbc268644c1d9584f01a601a653e028e08fd74b9b949f6cf8304d88  DejaVuSansMono.ttf
    3a3c502eeff669a231549e80df9f7c49de109bafe303170409e905d0b31a38fe  DejaVuSansMono-Bold.ttf
    3d7955616e69721f7edb8e1b7a580f8fbd7d737111c6b54266ddc1d9ef13202f  DejaVuSansMono-Oblique.ttf
    a5251173370e30760e6919711dcd33e149d216ca4814eb74332bda03fcc7e834  DejaVuSansMono-BoldOblique.ttf

text.DejaVuSansMono reads the regular face, and only it; widget.MonoFont
defaults to it. text.DejaVuMono reads all four, by bold and italic, and
widget.CellGrid defaults to them.
