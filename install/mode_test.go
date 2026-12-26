package install

import "testing"

// A mode the manifest holds but can't be read asks first, whatever the offer's tick said.
func TestAModeItCantReadAsksFirst(t *testing.T) {
	asks := &App{Name: "studio", Available: func(Release) {}}
	for _, c := range []struct {
		name string
		m    manifest
		a    *App
		want UpdateMode
	}{
		{"unknown, ticked", manifest{Updates: "sometimes", Picks: map[string]bool{PickUpdates: true}}, asks, UpdatesNotify},
		{"unknown, no tick", manifest{Updates: "sometimes"}, asks, UpdatesNotify},
		{"unknown, a program that can't ask", manifest{Updates: "sometimes", Picks: map[string]bool{PickUpdates: true}},
			&App{Name: "studio"}, UpdatesOff},
		{"from before the choice, ticked", manifest{Picks: map[string]bool{PickUpdates: true}}, asks, UpdatesInstall},
		{"kept", manifest{Updates: UpdatesInstall}, asks, UpdatesInstall},
	} {
		if got := c.m.mode(c.a); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// The offer to keep the program up to date takes the program's words when it gives them.
func TestTheUpdatesOfferTakesTheProgramsWords(t *testing.T) {
	offer := func(a App) Offer {
		t.Helper()
		for _, o := range a.offers(nil) {
			if o.Key == PickUpdates {
				return o
			}
		}
		t.Fatal("no offer of updates")
		return Offer{}
	}
	a := App{Name: "studio", Updates: GitHub{Repo: "marrasen/studio"}}
	if o := offer(a); o.Label != "Keep studio up to date" || o.Detail == "" {
		t.Errorf("the usual offer: %+v", o)
	}
	a.UpdatesOffer, a.UpdatesDetail = "New versions install by themselves", "Unticked, it asks first."
	if o := offer(a); o.Label != a.UpdatesOffer || o.Detail != a.UpdatesDetail {
		t.Errorf("the program's words: %+v", o)
	}
}
