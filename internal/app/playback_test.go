package app

import (
	"testing"
	"time"
)

func TestMobileStatus(t *testing.T) {
	t0 := time.Unix(1000, 0)

	t.Run("error wins over playing", func(t *testing.T) {
		vs, _, _ := mobileStatus(mobileState{
			Ready: true, Playing: true, Position: time.Second, Error: "MediaPlayer error 1/-1004",
		}, true, 0, t0, t0.Add(10*time.Second))
		if vs.Err == "" || vs.Playing || vs.Buffering {
			t.Fatalf("got %+v, want error only", vs)
		}
	})

	t.Run("ready and playing", func(t *testing.T) {
		vs, pos, moved := mobileStatus(mobileState{
			Ready: true, Playing: true, Position: 5 * time.Second,
		}, true, 0, t0, t0.Add(time.Second))
		if vs.Err != "" || !vs.Ready || !vs.Playing || vs.Buffering {
			t.Fatalf("got %+v", vs)
		}
		if pos != 5*time.Second || !moved.Equal(t0.Add(time.Second)) {
			t.Fatalf("tracker = (%v, %v)", pos, moved)
		}
	})

	t.Run("position stall counts as buffering", func(t *testing.T) {
		vs, _, moved := mobileStatus(mobileState{
			Ready: true, Playing: true, Position: 5 * time.Second,
		}, true, 5*time.Second, t0, t0.Add(mobileStallGrace))
		if !vs.Buffering || !vs.Playing {
			t.Fatalf("got %+v, want buffering while playing", vs)
		}
		if !moved.Equal(t0) {
			t.Fatalf("stall must not advance lastMove, got %v", moved)
		}
	})

	t.Run("position advance clears buffering", func(t *testing.T) {
		vs, pos, moved := mobileStatus(mobileState{
			Ready: true, Playing: true, Position: 6 * time.Second,
		}, true, 5*time.Second, t0, t0.Add(10*time.Second))
		if vs.Buffering {
			t.Fatalf("got %+v, want no buffering", vs)
		}
		if pos != 6*time.Second || !moved.Equal(t0.Add(10*time.Second)) {
			t.Fatalf("tracker = (%v, %v)", pos, moved)
		}
	})

	t.Run("paused user is not buffering", func(t *testing.T) {
		vs, _, _ := mobileStatus(mobileState{
			Ready: true, Playing: false, Position: 5 * time.Second,
		}, false, 5*time.Second, t0, t0.Add(30*time.Second))
		if vs.Buffering || vs.Playing {
			t.Fatalf("got %+v, want paused not buffering", vs)
		}
	})

	t.Run("ended stream is not playing nor buffering", func(t *testing.T) {
		vs, _, _ := mobileStatus(mobileState{
			Ready: true, Playing: true, Ended: true, Position: 5 * time.Second,
		}, true, 5*time.Second, t0, t0.Add(30*time.Second))
		if vs.Playing || vs.Buffering {
			t.Fatalf("got %+v, want ended", vs)
		}
	})

	t.Run("not ready yet", func(t *testing.T) {
		vs, _, _ := mobileStatus(mobileState{}, true, 0, t0, t0.Add(30*time.Second))
		if vs.Ready || vs.Playing || vs.Buffering || vs.Err != "" {
			t.Fatalf("got %+v, want preparing", vs)
		}
	})
}
