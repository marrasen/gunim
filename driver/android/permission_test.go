package android

import (
	"testing"

	"github.com/marrasen/gunim/driver"
)

// The permissions asked for together go to the Java half as the bits of their numbers, and those it doesn't know are
// left out, as GunimAccess numbers them.
func TestPermissionsGoToJavaAsBits(t *testing.T) {
	if m, ok := permissionMask([]driver.Permission{driver.PermissionPhotos, driver.PermissionMediaLocation}); !ok ||
		m != 1<<5|1<<6 {
		t.Fatalf("photos and their places went as %b, %v", m, ok)
	}
	if m, ok := permissionMask([]driver.Permission{0, 99, -1}); ok || m != 0 {
		t.Fatalf("permissions it doesn't know went as %b, %v", m, ok)
	}
	if m, ok := permissionMask([]driver.Permission{driver.PermissionVideos, 8}); !ok || m != 1<<7 {
		t.Fatalf("videos went as %b, %v", m, ok)
	}
	if driver.PermissionMusic != 1 || driver.PermissionCamera != 4 || driver.PermissionPhotos != 5 ||
		driver.PermissionMediaLocation != 6 || driver.PermissionVideos != 7 {
		t.Fatal("driver.Permission's numbers moved, and GunimAccess.java's no longer match them")
	}
}
