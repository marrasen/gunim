package desk

import (
	"context"
	"image"
	"image/color"
	"testing"
	"time"
)

// frames is a window whose frame changes on each shot until moving shots have passed, as a popup opening does.
func frames(moving int) (shoot Shooter, shots *int) {
	n := 0
	return func(context.Context) (*image.RGBA, error) {
		n++
		img := image.NewRGBA(image.Rect(0, 0, 4, 4))
		img.Set(1, 1, color.RGBA{R: uint8(min(n, moving)), A: 0xff})
		return img, nil
	}, &n
}

func TestStillWaitsForTheFramesToStop(t *testing.T) {
	shoot, n := frames(6)
	img, err := Still(context.Background(), shoot, 0, 40*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(1, 1).R; got != 6 {
		t.Errorf("shot the frame after %d changes, want the settled one after 6", got)
	}
	if *n < 7 {
		t.Errorf("took %d frames, want the 6 that moved and at least one the same", *n)
	}
}

func TestStillZeroQuietTakesOneFrame(t *testing.T) {
	shoot, n := frames(6)
	start := time.Now()
	if _, err := Still(context.Background(), shoot, 30*time.Millisecond, 0); err != nil {
		t.Fatal(err)
	}
	if *n != 1 {
		t.Errorf("took %d frames, want 1", *n)
	}
	if time.Since(start) < 30*time.Millisecond {
		t.Errorf("shot after %v, want after the 30ms least wait", time.Since(start))
	}
}

func TestStillEndsWithItsContext(t *testing.T) {
	shoot, _ := frames(1 << 30)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := Still(ctx, shoot, 0, time.Second); err == nil {
		t.Error("returned no error once its context ended")
	}
}
