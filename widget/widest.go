package widget

import (
	"sort"
	"sync"
	"unicode/utf8"

	"github.com/marrasen/gunim/text"
)

// widest returns the indices of up to n of count strings, at(i) for i from 0, that are widest in face, the widest
// first, so a long list is measured by shaping a few. It ranks them by the sum of their characters' advances, which
// differs from a shaped width only by kerning and joins, so the widest shaped is among the first few it returns. In a
// face whose figures differ in width, as Inter's do, "Item 1111" and "Item 8888" are as long but not as wide.
func widest(face *text.Face, count, n int, at func(int) string) []int {
	if count <= n {
		// Every string is shaped anyway.
		all := make([]int, count)
		for i := range all {
			all[i] = i
		}
		return all
	}
	adv := advancesIn(face)
	top, widths := make([]int, 0, n), make([]float32, 0, n)
	floor := float32(-1)
	for i := range count {
		w := adv.of(at(i))
		if w <= floor {
			continue
		}
		j := sort.Search(len(widths), func(j int) bool { return widths[j] < w })
		if len(top) < n {
			top, widths = append(top, 0), append(widths, 0)
		}
		copy(top[j+1:], top[j:])
		copy(widths[j+1:], widths[j:])
		top[j], widths[j] = i, w
		if len(top) == n {
			floor = widths[n-1]
		}
	}
	return top
}

// advances are a face's characters' advances at size 1: its ASCII ones, read once a face and shared, and others read
// once a call.
type advances struct {
	face  *text.Face
	ascii *[utf8.RuneSelf]float32
	other map[rune]float32
}

// asciiAdvances holds each face's ASCII advances. A face lives as long as the program, so they are kept as long.
var (
	asciiMu       sync.Mutex
	asciiAdvances = map[*text.Face]*[utf8.RuneSelf]float32{}
)

func advancesIn(face *text.Face) *advances {
	a := &advances{face: face}
	asciiMu.Lock()
	a.ascii = asciiAdvances[face]
	asciiMu.Unlock()
	if a.ascii != nil {
		return a
	}
	t := new([utf8.RuneSelf]float32)
	for r := range rune(utf8.RuneSelf) {
		t[r] = a.read(r)
	}
	asciiMu.Lock()
	if asciiAdvances[face] == nil {
		asciiAdvances[face] = t
	}
	a.ascii = asciiAdvances[face]
	asciiMu.Unlock()
	return a
}

// read is r's advance at size 1, or 1 where no font has r: what draws for it is about as wide as the size.
func (a *advances) read(r rune) float32 {
	if _, adv, ok := a.face.Glyph(r, 1); ok {
		return adv
	}
	return 1
}

// of is the sum of s's characters' advances at size 1.
func (a *advances) of(s string) float32 {
	w := float32(0)
	for i := 0; i < len(s); {
		if c := s[i]; c < utf8.RuneSelf {
			w += a.ascii[c]
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		adv, ok := a.other[r]
		if !ok {
			if a.other == nil {
				a.other = map[rune]float32{}
			}
			adv = a.read(r)
			a.other[r] = adv
		}
		w += adv
	}
	return w
}
