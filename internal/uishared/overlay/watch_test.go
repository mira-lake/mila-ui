package overlay

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

func TestWatchAnchorRetiresWhenUnavailable(t *testing.T) {
	for _, cause := range []string{"direct", "ancestor", "late-ancestor", "late-action", "hidden", "initially-hidden", "window"} {
		t.Run(cause, func(t *testing.T) {
			open, unavailable := true, cause == "initially-hidden"
			builds, discards, denied := 0, 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				route := ui.Column(c).
					Hidden(unavailable && (cause == "hidden" || cause == "initially-hidden")).
					Disabled(unavailable && cause == "ancestor")
				var guard func() bool
				route.Children(func() {
					anchor := ui.Box(c).Size(40, 20).Disabled(unavailable && cause == "direct")
					guard = WatchAnchor(c, anchor, &open, func() {
						discards++
						if open {
							t.Error("discard callback saw an open overlay")
						}
					})
				})
				if cause == "late-ancestor" || cause == "late-action" {
					route.Disabled(unavailable)
				}
				if cause == "late-action" && unavailable && guard != nil {
					if guard() || guard() {
						t.Error("action guard admitted an action after a late disable")
					}
					denied++
				}
			}, 160, 100)
			if cause != "initially-hidden" && (!open || discards != 0) {
				t.Fatalf("visible anchor retired during mount: open=%t, discards=%d", open, discards)
			}
			unavailable = true
			switch cause {
			case "window":
				tt.SetWindowHidden(true)
				tt.Frame()
			case "initially-hidden":
				// NewTester settles the paint probe's follow-up build.
			default:
				tt.Frame()
			}
			if open || discards != 1 {
				t.Fatalf("unavailable anchor: open=%t, discards=%d, want false and one discard", open, discards)
			}
			if cause == "late-action" && denied != 1 {
				t.Fatalf("deferred action guard checks = %d, want 1", denied)
			}
			idle := builds
			if tt.FramePending() {
				t.Fatal("anchor retirement left a frame pending")
			}
			tt.Advance(time.Second)
			if builds != idle {
				t.Fatalf("anchor retirement caused %d idle builds", builds-idle)
			}

			open, unavailable = true, false
			if cause == "window" {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			if !open || discards != 1 {
				t.Fatalf("reopened anchor: open=%t, discards=%d", open, discards)
			}
		})
	}
}

func TestWatchAnchorOptionalArguments(t *testing.T) {
	for _, name := range []string{"caller manages open", "local open flag"} {
		t.Run(name, func(t *testing.T) {
			open, hidden := true, false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Hidden(hidden).Children(func() {
					anchor := ui.Box(c).Size(40, 20)
					if open {
						var flag *bool
						if name == "local open flag" {
							local := open
							flag = &local
						}
						WatchAnchor(c, anchor, flag, func() { open = false })
					}
				})
			}, 160, 100)
			if !open {
				t.Fatal("initial visible anchor retired")
			}
			hidden = true
			tt.Frame()
			if open || tt.FramePending() {
				t.Fatalf("hidden anchor: open=%t, redraw pending=%t", open, tt.FramePending())
			}
		})
	}

	t.Run("no discard callback", func(t *testing.T) {
		open := true
		ui.NewTester(func(c *ui.Context) {
			WatchAnchor(c, ui.Box(c).Disabled(true), &open, nil)
		}, 160, 100)
		if open {
			t.Fatal("disabled anchor left the overlay open")
		}
	})
}

func TestWatchAnchorOwnerReplacement(t *testing.T) {
	type owner struct {
		open     bool
		discards int
	}
	for _, visibility := range []string{"visible", "hidden"} {
		t.Run(visibility, func(t *testing.T) {
			old, next := &owner{open: true}, &owner{open: true}
			current := old
			replace := false
			installed := false
			tt := ui.NewTester(func(c *ui.Context) {
				o := current
				hidden := replace || (o == next && visibility == "hidden")
				ui.Column(c).Hidden(hidden).Children(func() {
					anchor := ui.Box(c).Size(40, 20)
					mount.Bind(c, anchor, "owner", o, func(previous *owner) { previous.open = false })
					guard := WatchAnchor(c, anchor, &o.open, func() { o.discards++ })
					if o == next && guard != nil {
						installed = true
					}
				})
				if replace {
					// Paint still observes the old owner. The next build rebinds the anchor.
					current, replace = next, false
				}
			}, 160, 100)
			replace = true
			tt.Frame()
			wantDiscards := 0
			if visibility == "hidden" {
				wantDiscards = 1
			}
			if old.open || old.discards != 0 || !installed || next.open != (visibility == "visible") ||
				next.discards != wantDiscards || tt.FramePending() {
				t.Fatalf("old=%+v, next=%+v, installed=%t, frame pending=%t", old, next, installed, tt.FramePending())
			}
		})
	}
}

func TestWatchAnchorLayoutSnapshotsBoundsByValue(t *testing.T) {
	var lastBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		anchor := ui.Box(c).Size(60, 24)
		lastBounds = anchor.Bounds()
		WatchAnchorLayout(c, anchor, anchor, &lastBounds)
		// Mutate caller's variable later in the same build; DrawOver must compare
		// against the snapshotted rect rather than looping on the mutated pointer.
		lastBounds = ui.Rect{}
	}, 200, 100)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("WatchAnchorLayout kept invalidating after caller mutated bounds pointer")
	}
}

func TestWatchAnchorLayoutRecoversAfterSourceDisappears(t *testing.T) {
	mounted, ready := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		owner := ui.Box(c).Key("owner")
		var source ui.Element
		if mounted {
			source = ui.Box(c).Key("source").Size(40, 20)
		}
		ready = WatchAnchorLayout(c, owner, source, nil)
	}, 160, 100)
	if !ready {
		t.Fatal("initial source was unavailable")
	}
	mounted = false
	tt.Frame()
	if ready {
		t.Fatal("watch stayed ready after its source disappeared")
	}
	mounted = true
	tt.Frame()
	if !ready || tt.FramePending() {
		t.Fatalf("restored source: ready=%t, redraw pending=%t", ready, tt.FramePending())
	}
}
