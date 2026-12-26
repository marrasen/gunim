// SPDX-License-Identifier: Apache-2.0

package glfw

import (
	"math"
	"slices"
	"unsafe"

	"golang.org/x/sys/windows"
)

// A Precision Touchpad's own reports, through raw input: where each
// finger is. They come to the window with the keyboard focus, beside the
// gestures Windows makes of them.

var (
	hid = windows.NewLazySystemDLL("hid.dll")

	procHidPGetCaps         = hid.NewProc("HidP_GetCaps")
	procHidPGetValueCaps    = hid.NewProc("HidP_GetValueCaps")
	procHidPGetUsageValue   = hid.NewProc("HidP_GetUsageValue")
	procHidPGetUsages       = hid.NewProc("HidP_GetUsages")
	procGetRawInputDevInfoW = user32.NewProc("GetRawInputDeviceInfoW")
)

const (
	hidPageGeneric   = 0x01
	hidPageDigitizer = 0x0d
	hidUsageX        = 0x30
	hidUsageY        = 0x31
	hidUsageTouchpad = 0x05
	hidUsageTip      = 0x42
	hidUsageContact  = 0x51
	hidUsageCount    = 0x54
	hidPInput        = 0
	hidPSuccess      = 0x00110000
	hidUnitCM        = 0x11
	hidUnitInch      = 0x13

	rimTypeHID        = 2
	ridHeader         = 0x10000005
	ridiPreparsedData = 0x20000005
)

// hidCaps is HIDP_CAPS.
type hidCaps struct {
	usage, usagePage            uint16
	inputLen, outputLen         uint16
	featureLen                  uint16
	_                           [17]uint16
	links                       uint16
	inputButtons, inputValues   uint16
	inputIndices                uint16
	outputButtons, outputValues uint16
	outputIndices               uint16
	featureButtons              uint16
	featureValues               uint16
	featureIndices              uint16
}

// hidValueCaps is HIDP_VALUE_CAPS, with its union as a range.
type hidValueCaps struct {
	usagePage                 uint16
	reportID                  uint8
	isAlias                   uint8
	bitField                  uint16
	link                      uint16
	linkUsage, linkUsagePage  uint16
	isRange, isStringRange    uint8
	isDesignatorRange         uint8
	isAbsolute                uint8
	hasNull                   uint8
	_                         uint8
	bitSize                   uint16
	reportCount               uint16
	_                         [5]uint16
	unitsExp, units           uint32
	logicalMin, logicalMax    int32
	physicalMin, physicalMax  int32
	usageMin, usageMax        uint16
	stringMin, stringMax      uint16
	designatorMin, designMax  uint16
	dataIndexMin, dataIndexMx uint16
}

// touchpadAxis maps a finger's reported position on one axis to
// millimetres.
type touchpadAxis struct {
	min, max int32
	mm       float32
}

func (a touchpadAxis) at(v uint32) float32 {
	if a.max <= a.min {
		return 0
	}
	return float32(int32(v)-a.min) / float32(a.max-a.min) * a.mm
}

// touchpadContact is where a report says one finger is: a collection
// of its own.
type touchpadContact struct {
	link uint16
	x, y touchpadAxis
}

// touchpad is a Precision Touchpad and the frame of fingers it is
// reporting.
type touchpad struct {
	pre      []byte
	contacts []touchpadContact
	// countLink is where a report says how many fingers its frame has.
	countLink uint16
	frames    touchpadFrames
}

// touchpadSlot is one finger's place in a report.
type touchpadSlot struct {
	f        finger
	touching bool
}

// touchpadFrames makes frames of fingers from a touchpad's reports. A
// report has a slot for each of a few fingers, of which the first hold
// fingers, as many as its count says; a touchpad with more fingers down
// than a report has slots goes on in reports with no count.
type touchpadFrames struct {
	pending []finger
	// left is how many slots of the frame are yet to come.
	left int
}

// report takes in a report of count fingers, or 0 for one that goes on
// with the frame before, and slots of them, which read gives, and returns
// a frame once it has all of one: the fingers touching, without those
// lifting.
func (m *touchpadFrames) report(count, slots int, read func(i int) (touchpadSlot, bool)) ([]finger, bool) {
	if count > 0 {
		m.pending, m.left = m.pending[:0], count
	}
	if m.left == 0 {
		return nil, false
	}
	n := min(m.left, slots)
	for i := range n {
		if s, ok := read(i); ok && s.touching {
			m.pending = append(m.pending, s.f)
		}
	}
	m.left -= n
	if m.left > 0 {
		return nil, false
	}
	return m.pending, true
}

// touchpads are the devices raw input has reported, nil for one that is
// no touchpad.
var touchpads = map[windows.Handle]*touchpad{}

// touchpadsRegistered says raw input reports touchpads to the process.
var touchpadsRegistered bool

// registerTouchpads asks raw input for touchpads' reports, to the window
// with the keyboard focus.
func registerTouchpads() {
	if touchpadsRegistered {
		return
	}
	rid := []_RAWINPUTDEVICE{{usUsagePage: hidPageDigitizer, usUsage: hidUsageTouchpad}}
	if err := _RegisterRawInputDevices(rid); err != nil {
		dmLog("touchpad reports: %v; a pinch can't pan", err)
		return
	}
	touchpadsRegistered = true
	dmLog("touchpad reports: registered")
}

// touchpadOf returns the touchpad device is, or nil.
func touchpadOf(device windows.Handle) *touchpad {
	if t, ok := touchpads[device]; ok {
		return t
	}
	t := openTouchpad(device)
	touchpads[device] = t
	return t
}

func openTouchpad(device windows.Handle) *touchpad {
	var size uint32
	procGetRawInputDevInfoW.Call(uintptr(device), ridiPreparsedData, 0, uintptr(unsafe.Pointer(&size)))
	if size == 0 {
		return nil
	}
	pre := make([]byte, size)
	if r, _, _ := procGetRawInputDevInfoW.Call(uintptr(device), ridiPreparsedData, uintptr(unsafe.Pointer(&pre[0])),
		uintptr(unsafe.Pointer(&size))); int32(r) <= 0 {
		return nil
	}
	var caps hidCaps
	if r, _, _ := procHidPGetCaps.Call(uintptr(unsafe.Pointer(&pre[0])), uintptr(unsafe.Pointer(&caps))); r != hidPSuccess ||
		caps.usagePage != hidPageDigitizer || caps.usage != hidUsageTouchpad || caps.inputValues == 0 {
		return nil
	}
	n := caps.inputValues
	values := make([]hidValueCaps, n)
	if r, _, _ := procHidPGetValueCaps.Call(hidPInput, uintptr(unsafe.Pointer(&values[0])), uintptr(unsafe.Pointer(&n)),
		uintptr(unsafe.Pointer(&pre[0]))); r != hidPSuccess {
		return nil
	}
	t := &touchpad{pre: pre}
	byLink := map[uint16]*touchpadContact{}
	for _, v := range values[:n] {
		switch {
		case v.usagePage == hidPageDigitizer && v.usageMin == hidUsageCount:
			t.countLink = v.link
		case v.usagePage == hidPageGeneric && (v.usageMin == hidUsageX || v.usageMin == hidUsageY):
			c := byLink[v.link]
			if c == nil {
				c = &touchpadContact{link: v.link}
				byLink[v.link] = c
			}
			a := touchpadAxis{min: v.logicalMin, max: v.logicalMax, mm: hidMM(v)}
			if v.usageMin == hidUsageX {
				c.x = a
			} else {
				c.y = a
			}
		}
	}
	for _, c := range byLink {
		if c.x.max > c.x.min && c.y.max > c.y.min {
			t.contacts = append(t.contacts, *c)
		}
	}
	// A report fills its slots in order.
	slices.SortFunc(t.contacts, func(a, b touchpadContact) int { return int(a.link) - int(b.link) })
	if len(t.contacts) < 2 {
		return nil
	}
	dmLog("touchpad %#x: %d fingers, %.0f by %.0f mm", device, len(t.contacts), t.contacts[0].x.mm, t.contacts[0].y.mm)
	return t
}

// hidMM is how long an axis is in millimetres, as its value caps say,
// or a touchpad's usual 100 mm where they don't.
func hidMM(v hidValueCaps) float32 {
	span := float64(v.physicalMax - v.physicalMin)
	exp := int(v.unitsExp & 0xf)
	if exp > 7 {
		exp -= 16
	}
	switch v.units {
	case hidUnitCM:
		return float32(span * math.Pow10(exp) * 10)
	case hidUnitInch:
		return float32(span * math.Pow10(exp) * 25.4)
	}
	return 100
}

// value reads one value from report, and reports whether it has it.
func (t *touchpad) value(report []byte, page, link, usage uint16) (uint32, bool) {
	var v uint32
	r, _, _ := procHidPGetUsageValue.Call(hidPInput, uintptr(page), uintptr(link), uintptr(usage),
		uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&t.pre[0])), uintptr(unsafe.Pointer(&report[0])),
		uintptr(len(report)))
	return v, r == hidPSuccess
}

// touching says report has the finger in link on the touchpad.
func (t *touchpad) touching(report []byte, link uint16) bool {
	var usages [4]uint16
	n := uint32(len(usages))
	r, _, _ := procHidPGetUsages.Call(hidPInput, hidPageDigitizer, uintptr(link), uintptr(unsafe.Pointer(&usages[0])),
		uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&t.pre[0])), uintptr(unsafe.Pointer(&report[0])),
		uintptr(len(report)))
	if r != hidPSuccess {
		return false
	}
	for _, u := range usages[:n] {
		if u == hidUsageTip {
			return true
		}
	}
	return false
}

// report takes in one report, and returns a frame of fingers once it has
// all of one.
func (t *touchpad) report(report []byte) ([]finger, bool) {
	if len(report) == 0 {
		return nil, false
	}
	count, _ := t.value(report, hidPageDigitizer, t.countLink, hidUsageCount)
	return t.frames.report(int(count), len(t.contacts), func(i int) (touchpadSlot, bool) {
		c := t.contacts[i]
		id, ok := t.value(report, hidPageDigitizer, c.link, hidUsageContact)
		x, okX := t.value(report, hidPageGeneric, c.link, hidUsageX)
		y, okY := t.value(report, hidPageGeneric, c.link, hidUsageY)
		if !ok || !okX || !okY {
			return touchpadSlot{}, false
		}
		return touchpadSlot{f: finger{id: id, x: c.x.at(x), y: c.y.at(y)}, touching: t.touching(report, c.link)}, true
	})
}

// padFingers hands the window a frame of the touchpad's fingers, where it
// takes them.
func (d *dmanip) padFingers(t *touchpad, on []finger) {
	if !d.window.takesPadFingers {
		return
	}
	d.pad = d.pad[:0]
	for _, f := range on {
		d.pad = append(d.pad, PadFinger{ID: int(f.id), X: f.x, Y: f.y})
	}
	c := t.contacts[0]
	d.window.inputPadFingers(d.pad, c.x.mm, c.y.mm)
}

// rawInput takes in a WM_INPUT: a touchpad's report goes to the gesture.
func (d *dmanip) rawInput(lParam _LPARAM) {
	ri := _HRAWINPUT(lParam)
	var head _RAWINPUTHEADER
	size := uint32(unsafe.Sizeof(head))
	if _, err := _GetRawInputData(ri, ridHeader, unsafe.Pointer(&head), &size); err != nil || head.dwType != rimTypeHID {
		return
	}
	t := touchpadOf(head.hDevice)
	if t == nil {
		return
	}
	size = 0
	if _, err := _GetRawInputData(ri, _RID_INPUT, nil, &size); err != nil || size == 0 {
		return
	}
	if size > uint32(len(_glfw.platformWindow.rawInput)) {
		_glfw.platformWindow.rawInput = make([]byte, size)
	}
	buf := _glfw.platformWindow.rawInput[:size]
	if _, err := _GetRawInputData(ri, _RID_INPUT, unsafe.Pointer(&buf[0]), &size); err != nil {
		return
	}
	// RAWHID follows the header: the size of a report, how many there
	// are, and the reports.
	at := unsafe.Sizeof(head)
	if uintptr(len(buf)) < at+8 {
		return
	}
	each := *(*uint32)(unsafe.Pointer(&buf[at]))
	count := *(*uint32)(unsafe.Pointer(&buf[at+4]))
	data := buf[at+8:]
	for i := uint32(0); i < count && uint64(i+1)*uint64(each) <= uint64(len(data)); i++ {
		if on, ok := t.report(data[i*each : (i+1)*each]); ok {
			d.fingersFrame(on)
			d.padFingers(t, on)
		}
	}
}
