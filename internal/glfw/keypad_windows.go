// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The gunim Authors

// gunim change: this file is gunim's.

package glfw

import "unsafe"

var procGetCurrentInputMessageSource = user32.NewProc("GetCurrentInputMessageSource")

// _INPUT_MESSAGE_SOURCE is where an input message came from.
type _INPUT_MESSAGE_SOURCE struct {
	deviceType uint32
	originID   uint32
}

// _IMO_HARDWARE is the origin of input from a device.
const _IMO_HARDWARE = 0x1

// fromHardware reports whether the input message being handled came from a device, not from a program such as
// keybd_event.
func fromHardware() bool {
	if procGetCurrentInputMessageSource.Find() != nil {
		return false
	}
	var src _INPUT_MESSAGE_SOURCE
	r, _, _ := procGetCurrentInputMessageSource.Call(uintptr(unsafe.Pointer(&src)))
	return r != 0 && src.originID == _IMO_HARDWARE
}
