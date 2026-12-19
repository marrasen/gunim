package gunim_test

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/widget"
)

// mapping is a view that says which room an intent from within it is about, and keeps one to itself.
type mapping struct {
	*widget.Box
	inner *widget.Label
}

type inRoom struct {
	Room string
	What string
}

func (m *mapping) MapIntent(v gunim.Intent, _ *gunim.UI) gunim.Intent {
	if v == "quiet" {
		return nil
	}
	if s, ok := v.(string); ok {
		return inRoom{"kitchen", s}
	}
	return v
}

// around embeds a view made elsewhere, whose own intents pass it too.
type around struct{ *widget.Box }

func (a *around) MapIntent(v gunim.Intent, _ *gunim.UI) gunim.Intent {
	if s, ok := v.(string); ok {
		return inRoom{"hall", s}
	}
	return v
}

// TestAnIntentMapperChangesWhatTheNodesInItSend: what its own nodes send passes it, and what it sends itself does not.
func TestAnIntentMapperChangesWhatTheNodesInItSend(t *testing.T) {
	inner := widget.NewLabel("x")
	m := &mapping{widget.NewBox(inner), inner}
	hall := &around{widget.NewBox(m)}
	w := gunimtest.New(t, geom.Sz(100, 100), nil)
	gunim.RegisterView(w, "v", func(int) *widget.Box { return widget.NewBox(hall) }, func(*widget.Box, int, *gunim.UI) {})
	gunim.RegisterPatch(w, "v", func(_ *widget.Box, _ string, u *gunim.UI) {
		u.Send(inner, "quiet")
		u.Send(inner, "lit")
		u.Send(m, "bare")
		u.Send(hall.Box, "own")
	})
	if err := w.Client().Mount(gunim.Root, "v", "v", 0); err != nil {
		t.Fatal(err)
	}
	w.Frame(time.Second / 60)
	_ = w.Client().Patch("v", "")
	w.Frame(time.Second / 60)
	for _, want := range []gunim.Intent{inRoom{"kitchen", "lit"}, inRoom{"hall", "bare"}, inRoom{"hall", "own"}} {
		if e := <-w.Client().Intents(); e.Intent != want || e.From != "v" {
			t.Fatalf("got %v from %q, want %v", e.Intent, e.From, want)
		}
	}
}
