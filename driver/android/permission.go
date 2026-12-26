package android

import "github.com/marrasen/gunim/driver"

// permissionMask returns ps as the bits of a mask, by their numbers, as the Java half takes them, and false where
// none of them is one it knows.
func permissionMask(ps []driver.Permission) (mask int32, ok bool) {
	for _, p := range ps {
		if p >= driver.PermissionMusic && p <= driver.PermissionMediaLocation {
			mask |= 1 << p
		}
	}
	return mask, mask != 0
}
