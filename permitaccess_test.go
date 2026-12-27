package gunim

import (
	"context"
	"slices"
	"testing"

	"github.com/marrasen/gunim/driver"
)

// photoDriver is a phone's driver whose user grants photos in part, as an application's test builds one.
type photoDriver struct {
	pumpDriver
	driver.OffscreenPermitter
}

// Photos granted for those the user picked are limited, not permitted; asking for them again asks, for photos and
// their places in one prompt, and the answer reads at any time after without asking.
func TestPhotosGrantedInPartAreAskedForAgain(t *testing.T) {
	d := &photoDriver{}
	err := MainWith(context.Background(), d, func(a *App) error {
		ps := []driver.Permission{driver.PermissionPhotos, driver.PermissionMediaLocation}
		if got := a.Access(driver.PermissionPhotos); got != AccessNone {
			t.Errorf("before asking, photos are %v", got)
		}
		d.SetAnswer(driver.PermissionPhotos, AccessLimited)
		d.SetAnswer(driver.PermissionMediaLocation, AccessAll)
		if got := a.AskAccess(ps...); !slices.Equal(got, []Access{AccessLimited, AccessAll}) {
			t.Errorf("the first prompt granted %v", got)
		}
		if a.Permitted(driver.PermissionPhotos) || a.Access(driver.PermissionPhotos) != AccessLimited ||
			!a.Permitted(driver.PermissionMediaLocation) {
			t.Errorf("after the prompt, photos are permitted %v, with %v, and their places %v",
				a.Permitted(driver.PermissionPhotos), a.Access(driver.PermissionPhotos), a.Permitted(driver.PermissionMediaLocation))
		}
		// Limited, they are asked for again, so the user may pick others, or let all be seen.
		d.SetAnswer(driver.PermissionPhotos, AccessAll)
		if got := a.AskAccess(ps...); !slices.Equal(got, []Access{AccessAll, AccessAll}) {
			t.Errorf("the second prompt granted %v", got)
		}
		// All granted, nothing is asked.
		a.AskAccess(ps...)
		if !a.Ask(driver.PermissionPhotos) {
			t.Error("Ask for photos all granted returned false")
		}
		// The user takes it back in the settings: read without asking.
		d.SetAccess(driver.PermissionPhotos, AccessNone)
		if a.Access(driver.PermissionPhotos) != AccessNone {
			t.Error("photos taken back still read as granted")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := d.Asked(); len(got) != 2 || !slices.Equal(got[0], []driver.Permission{driver.PermissionPhotos,
		driver.PermissionMediaLocation}) {
		t.Fatalf("the prompts asked for %v, want photos and their places twice", got)
	}
}

// Only photos and videos may be granted in part: another permission a prompt grants is granted whole. A driver with
// no partial grants answers all or none, and one with no permissions at all, as a desktop's, all.
func TestAccessWithoutPartialGrants(t *testing.T) {
	var o driver.OffscreenPermitter
	o.SetAnswer(driver.PermissionCamera, AccessLimited)
	o.SetAnswer(driver.PermissionVideos, AccessLimited)
	if got := o.AskAccess(driver.PermissionCamera, driver.PermissionVideos); got[0] != AccessAll || got[1] != AccessLimited {
		t.Errorf("the camera granted in part is %v, and videos %v", got[0], got[1])
	}
	d := &permitOnly{granted: map[driver.Permission]bool{driver.PermissionMusic: true}}
	err := MainWith(context.Background(), d, func(a *App) error {
		if a.Access(driver.PermissionMusic) != AccessAll || a.Access(driver.PermissionPhotos) != AccessNone {
			t.Errorf("a Permitter answers %v and %v", a.Access(driver.PermissionMusic), a.Access(driver.PermissionPhotos))
		}
		if got := a.AskAccess(driver.PermissionPhotos, driver.PermissionMusic); !slices.Equal(got, []Access{AccessAll, AccessAll}) ||
			!slices.Equal(d.asked, []driver.Permission{driver.PermissionPhotos}) {
			t.Errorf("a Permitter's prompts granted %v, asking for %v", got, d.asked)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	err = MainWith(context.Background(), &pumpDriver{}, func(a *App) error {
		if a.Access(driver.PermissionPhotos) != AccessAll || a.AskAccess(driver.PermissionPhotos)[0] != AccessAll {
			t.Error("a desktop doesn't grant photos")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if AccessLimited.String() != "limited" || Access(9).String() != "access(9)" {
		t.Errorf("the answers are named %q and %q", AccessLimited, Access(9))
	}
}

// permitOnly is a driver with permissions granted whole, and a prompt that grants each.
type permitOnly struct {
	pumpDriver
	granted map[driver.Permission]bool
	asked   []driver.Permission
}

func (p *permitOnly) Permitted(q driver.Permission) bool { return p.granted[q] }

func (p *permitOnly) Ask(q driver.Permission) bool {
	p.asked = append(p.asked, q)
	p.granted[q] = true
	return true
}
