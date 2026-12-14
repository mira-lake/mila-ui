package quotapool_test

import (
	"math"
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/quotapool"
)

func TestRailHorizontalScrollAndAnchor(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run("rtl="+strconv.FormatBool(rtl), func(t *testing.T) {
			var state quotapool.RailState
			horizontal := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Pose(s.Transform{X: 3, Y: 6})).Children(func() {
					ui.DynamicOn(horizontal.Get, func(horiz bool) {
						quotapool.Rail(&state, makeTwelvePools(), quotapool.RailOptions{Horizontal: horiz})
					})
				})
			}, testkit.WithSize(380, 410), testkit.WithReduceMotion(true))
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SettleFrames(3)
			a := tt.MustAccessByRole(ui.RoleButton, "Aurora")
			b := tt.MustAccessByRole(ui.RoleButton, "Beacon")
			viewport := state.Scroll()
			if a.Offscreen || b.Offscreen || (a.Bounds.X > b.Bounds.X) != rtl || a.Bounds.Y != b.Bounds.Y || viewport.MaxX() <= 0 || viewport.MaxY() != 0 {
				t.Fatalf("horizontal layout: first=%+v second=%+v overflow=(%v,%v)", a.Bounds, b.Bounds, viewport.MaxX(), viewport.MaxY())
			}
			tt.ClickAt(b.Bounds.Center())
			panel := tt.MustAccessByRole(ui.RoleDialog, "Beacon").Bounds
			if panel.Y < b.Bounds.Y+b.Bounds.H || panel.X < 11.5 || panel.X+panel.W > 368.5 {
				t.Fatalf("horizontal dialog is not anchored within window: panel=%v trigger=%v", panel, b.Bounds)
			}
			viewport.ScrollTo(viewport.MaxX(), 0)
			tt.SettleFrames(2)
			if viewport.X() <= 0 || state.OpenID() != "" || tt.MustAccessByRole(ui.RoleButton, "Summit").Offscreen {
				t.Fatal("horizontal scroll failed to reveal the end and retire the old anchor")
			}
			horizontal.Set(false)
			tt.SettleFrames(3)
			if viewport.MaxX() != 0 || viewport.MaxY() <= 0 {
				t.Fatalf("axis change left stale scroll bounds %v,%v", viewport.MaxX(), viewport.MaxY())
			}
			clickPool(t, tt, "Beacon")
			trigger := tt.MustAccessByRole(ui.RoleButton, "Beacon").Bounds
			panel = tt.MustAccessByRole(ui.RoleDialog, "Beacon").Bounds
			if rtl && panel.X+panel.W > trigger.X || !rtl && panel.X < trigger.X+trigger.W {
				t.Fatalf("wrong side of vertical anchor: panel=%v trigger=%v", panel, trigger)
			}
		})
	}
}

func TestRailCaptureAndCardActions(t *testing.T) {
	for _, button := range []int{1, 2} {
		t.Run(strconv.Itoa(button), func(t *testing.T) {
			var st quotapool.RailState
			refresh, changes := 0, 0
			tt := testkit.New(t, func() {
				quotapool.Rail(&st, samplePools(), quotapool.RailOptions{
					OpenOnHover:         true,
					OnRefresh:           func(quotapool.Pool) { refresh++ },
					OnDisplayModeChange: func(quotapool.DisplayMode) { changes++ },
				})
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			steal := func(a, b ui.Point) {
				tt.PressButton(a, 0, 1)
				tt.PressButton(b, button, 1)
				tt.ReleaseButton(b, 0)
				tt.ReleaseButton(b, button)
				tt.Advance(300 * time.Millisecond)
			}
			a := tt.MustAccessByRole(ui.RoleButton, "Aurora").Bounds.Center()
			b := tt.MustAccessByRole(ui.RoleButton, "Beacon").Bounds.Center()
			steal(a, b)
			if st.OpenID() != "" || refresh != 0 {
				t.Fatalf("capture steal opened %q with %d refreshes", st.OpenID(), refresh)
			}
			tt.MoveTo(a)
			tt.Advance(250 * time.Millisecond)
			if st.OpenID() != "aurora" || st.Pinned() || refresh != 1 {
				t.Fatal("original trigger stayed pressed after losing capture")
			}
			tt.ClickAt(b)
			if st.OpenID() != "beacon" || refresh != 2 {
				t.Fatal("subsequent primary click failed")
			}
			refreshPt := tt.MustAccessByRole(ui.RoleButton, "Refresh quota").Bounds.Center()
			closePt := tt.MustAccessByRole(ui.RoleButton, "Close quota details").Bounds.Center()
			steal(refreshPt, closePt)
			steal(closePt, refreshPt)
			if st.OpenID() != "beacon" || refresh != 2 || changes != 0 {
				t.Fatal("capture steal dispatched a card action")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Key(0, ui.KeySpace)
			if !st.Pinned() || st.OpenID() != "beacon" || refresh != 3 {
				t.Fatal("keyboard activation did not recover")
			}
		})
	}
}

func TestRailHostCloseAndWindows(t *testing.T) {
	first, second := newRailFixture(t, samplePools()...), newRailFixture(t, samplePools()...)
	first.click(t, "Aurora")
	second.click(t, "Beacon")
	first.checkRefreshes(t, first.pools[0])
	second.checkRefreshes(t, second.pools[1])
	hoverButton(t, first.tt, "Canyon")
	if first.tt.Timers() == 0 {
		t.Fatal("missing deferred refresh")
	}
	first.state.Close()
	if first.tt.Timers() != 0 {
		t.Fatalf("Close retained %d timers", first.tt.Timers())
	}
	first.tt.Advance(time.Second)
	first.checkRefreshes(t)
	if first.state.OpenID() != "" || second.state.OpenID() != "beacon" {
		t.Fatal("windows shared selection")
	}
	second.tt.MustAccessByRole(ui.RoleDialog, "Beacon")
	second.tt.Key(0, ui.KeyEscape)
	if !second.tt.Focused("Beacon") || first.tt.Focused("Beacon") {
		t.Fatal("windows shared focus")
	}
}

func TestCardRefreshPaintAndStop(t *testing.T) {
	p := quotapool.Pool{ID: "active", Label: "Active", Primary: 50, Refreshing: true}
	data := ui.NewSignalFunc(p, nil)
	tt := testkit.New(t, func() { quotapool.DetailCard(data.Get, quotapool.DetailCardOptions{OnRefresh: func() {}}) }, testkit.WithSize(380, 300))
	tt.SettleFrames(5)
	zero := 0
	delta := tt.AssertBudget("refresh", testkit.Budget{Made: &zero, Measured: &zero, Arranged: &zero}, func() { tt.Advance(300 * time.Millisecond) })
	if delta.Painted == 0 || !pending(tt) {
		t.Fatal("refresh did not repaint")
	}
	p.Refreshing = false
	data.Set(p)
	if tt.Timers() != 0 {
		t.Fatalf("refresh stop retained %d timers", tt.Timers())
	}
	tt.SettleFrames(2)
	if pending(tt) {
		t.Fatal("idle card kept requesting frames")
	}
}

func TestRailFooterCompositionAndEscape(t *testing.T) {
	var st quotapool.RailState
	draft := ui.NewSignal("")
	tt := testkit.New(t, func() {
		quotapool.Rail(&st, samplePools(), quotapool.RailOptions{RenderCardFooter: func(ui.Reader[quotapool.Pool]) {
			ui.TextInput(draft).Label("Note").Style(s.Width(s.Fill))
		}})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	clickPool(t, tt, "Aurora")
	tt.MustClick("Note")
	tt.Compose("ni", 2)
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Note") || st.OpenID() != "aurora" {
		t.Fatal("dialog intercepted a composition key")
	}
	tt.Compose("", 0)
	tt.Key(0, ui.KeyEscape)
	if st.OpenID() != "" || !tt.Focused("Aurora") {
		t.Fatal("escape after composition did not dismiss")
	}
}

func TestRailDeliveryOwnerAndDisable(t *testing.T) {
	for _, mode := range []string{"ancestor", "chained", "pool", "stable"} {
		t.Run(mode, func(t *testing.T) {
			var a quotapool.RailState
			parent, chain, poolDis := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
			calls := 0
			armed := true
			base := samplePools()
			tt := testkit.New(t, func() {
				pools := func() []quotapool.Pool {
					out := make([]quotapool.Pool, len(base))
					copy(out, base)
					out[0].Disabled = poolDis.Get()
					return out
				}
				ui.Row().Style(s.Size(s.Fill)).Disabled(parent).ObserveInput(func(ev ui.InputEvent) {
					if armed && ev.Kind == ui.InputPointerUp {
						armed = false
						switch mode {
						case "ancestor":
							parent.Set(true)
						case "chained":
							chain.Set(true)
						case "pool":
							poolDis.Set(true)
						}
					}
				}).Children(func() {
					quotapool.Rail(&a, pools, quotapool.RailOptions{OnRefresh: func(quotapool.Pool) { calls++ }}).Disabled(chain)
				})
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			clickPool(t, tt, "Aurora")
			if mode == "stable" {
				if calls != 1 || a.OpenID() != "aurora" {
					t.Fatal("stable release was rejected")
				}
				return
			}
			if calls != 0 || a.OpenID() != "" {
				t.Fatalf("stale release dispatched to %q, calls=%d", a.OpenID(), calls)
			}
			if mode == "chained" || mode == "ancestor" {
				poolDis.Set(true)
				poolDis.Set(false)
				tt.SettleFrames(2)
				clickPool(t, tt, "Aurora")
				if calls != 0 {
					t.Fatal("per-pool toggle defeated host disable")
				}
			}
			parent.Set(false)
			chain.Set(false)
			poolDis.Set(false)
			tt.SettleFrames(2)
			clickPool(t, tt, "Aurora")
			if calls != 1 || a.OpenID() != "aurora" {
				t.Fatal("new release did not recover")
			}
		})
	}
}

func TestRailReentrantSelectionAndRefresh(t *testing.T) {
	var st quotapool.RailState
	var refreshes []string
	tt := testkit.New(t, func() {
		quotapool.Rail(&st, samplePools(), quotapool.RailOptions{
			OnOpenChange: func(id string, _ bool) {
				if id == "aurora" {
					st.Open("beacon")
				}
			},
			OnRefresh: func(p quotapool.Pool) { refreshes = append(refreshes, p.ID); st.Dismiss() },
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	clickPool(t, tt, "Aurora")
	if st.OpenID() != "beacon" || len(refreshes) != 0 {
		t.Fatalf("stale refresh after redirect: %q %v", st.OpenID(), refreshes)
	}
	tt.MustClick("Refresh quota")
	tt.Advance(time.Second)
	if st.OpenID() != "" || len(refreshes) != 1 || refreshes[0] != "beacon" || pending(tt) {
		t.Fatalf("reentrant dismissal left work: %q %v", st.OpenID(), refreshes)
	}
}

func TestEquivalentUnknownReadingsRetainFocusedFooter(t *testing.T) {
	reading := func() quotapool.Pool {
		elapsed := math.NaN()
		return quotapool.Pool{ID: "pool", Primary: math.NaN(), Groups: []quotapool.Group{{Windows: []quotapool.Window{
			{ID: "cycle", Label: "First", Remaining: math.NaN(), Elapsed: &elapsed},
			{ID: "cycle", Label: "Second", Remaining: 75},
		}}}}
	}
	draft := ui.NewSignal("")
	data := ui.NewSignalFunc(reading(), nil)
	tt := testkit.New(t, func() {
		quotapool.DetailCard(data.Get, quotapool.DetailCardOptions{RenderFooter: func(ui.Reader[quotapool.Pool]) {
			ui.TextInput(draft).Label("Comment").Style(s.Width(s.Fill))
		}})
	}, testkit.WithSize(380, 340), testkit.WithReduceMotion(true))
	tt.MustFocus("Comment")
	tt.SettleFrames(2)
	zero := 0
	tt.AssertBudget("equivalent unknown readings", testkit.Budget{Made: &zero, Measured: &zero, Arranged: &zero}, func() {
		data.Set(reading())
		tt.Frame()
	})
	if !tt.Focused("Comment") {
		t.Fatal("equivalent update displaced footer focus")
	}
}
