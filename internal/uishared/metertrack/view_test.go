package metertrack

import (
	"bytes"
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInspectionViewLifetime(t *testing.T) {
	for _, focus := range []bool{true, false} {
		t.Run(fmt.Sprintf("focus=%t", focus), func(t *testing.T) {
			ui.TakeTurn(t)
			key := metercore.ItemKey{ID: "a"}
			items := []metercore.TrackItem{{Key: key, Label: "Track", AmountLabel: "10", Value: 10}}
			track, legend := ui.NewSignal(true), ui.NewSignal(true)
			ic := NewInspectionController()
			alive := true
			tt := ui.NewTester(func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
				root := ui.Column().Style(s.Width(300))
				avail := ObserveAvailability(root)
				tokens := ui.NewSignal(theme.Resolve(theme.AppearanceLight, false))
				active := ic.Follow(&alive, func() []metercore.TrackItem { return items }, avail.Disabled)
				root.Children(func() {
					ui.Show(track.Get, func() {
						Mount(ui.Current(), &alive, ui.NewSignal(&Data{Items: items, Keyboard: true, Denominator: 10}), ic, active, tokens, avail, Config{Height: 20})
					})
					ui.Show(legend.Get, func() {
						rows := NewLegendRows(1)
						rows.Add(LegendEntry{Key: key, Label: "Legend"}, nil, 0)
						LegendView{Inspection: ic, Active: active, Tokens: tokens, Availability: avail}.Mount(PanelLegend, func() LegendRows { return rows })
					})
				})
			}, 320, 120)
			defer tt.Close()
			tt.Frame()
			if focus {
				tt.MoveTo(ui.Point{X: 310, Y: 100})
				if err := tt.Focus("Track, 10"); err != nil {
					t.Fatal(err)
				}
			} else {
				tt.MoveTo(ui.Point{X: 50, Y: 10})
			}
			tt.Frame()
			if ic.ActiveIndex(items, false) != 0 {
				t.Fatal("track did not receive inspection")
			}
			legend.Set(false)
			tt.Frame()
			tt.Frame()
			if ic.ActiveIndex(items, false) != 0 {
				t.Error("legend cleanup cleared track inspection")
			}
			track.Set(false)
			tt.Frame()
			tt.Frame()
			if ic.ActiveIndex(items, false) != -1 || ic.hovered.key.ID != "" || ic.focused.key.ID != "" {
				t.Error("owner cleanup retained inspection")
			}
		})
	}
}

func TestInspectionReleasesKeys(t *testing.T) {
	ui.TakeTurn(t)
	ic := NewInspectionController()
	key := metercore.ItemKey{ID: "item"}
	ic.SetHovered(key, true)
	ic.SetFocused(key, true)
	ic.Escape(readers.False)(ui.KeyEvent{Key: ui.KeyEscape})
	if ic.focused.key.ID != "" || ic.hovered.key != key {
		t.Error("Escape should release only focus")
	}
	ic.SetHovered(key, false)
	if ic.hovered.key.ID != "" {
		t.Error("hover exit retained key")
	}
	ic.SetHovered(key, true)
	ic.SetFocused(key, true)
	ic.Reset()
	if ic.hovered.key.ID != "" || ic.focused.key.ID != "" {
		t.Error("reset retained keys")
	}
}

type trackProbe struct {
	width         *ui.Signal[float32]
	reads, checks int
}

func (p *trackProbe) mount(n int) *ui.Tester {
	p.width = ui.NewSignal(float32(300))
	d := &Data{Denominator: float64(n), Keyboard: true}
	for i := range n {
		d.Items = append(d.Items, metercore.TrackItem{Key: metercore.ItemKey{ID: fmt.Sprint(i)}, Label: "Track", Value: 1})
	}
	data := ui.NewSignal(d)
	alive := true
	return ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		root := ui.Column().Style(s.Width(p.width))
		avail := ObserveAvailability(root)
		avail.DisabledNow = func() bool { p.checks++; return false }
		root.Children(func() {
			Mount(ui.Current(), &alive, readers.Pair[*Data]{Read: func() *Data { p.reads++; return data.Get() }, Sample: data.Peek}, NewInspectionController(), ui.NewSignal(-1), ui.NewSignal(theme.Resolve(theme.AppearanceLight, false)), avail, Config{Height: 20, WatchWidth: true})
		})
	}, 400, 80)
}

func TestTrackResize(t *testing.T) {
	ui.TakeTurn(t)
	var p trackProbe
	tt := p.mount(1)
	defer tt.Close()
	tt.MoveTo(ui.Point{X: 390, Y: 60})
	tt.Frame()
	tt.Frame()
	for _, w := range []float32{301, 302, 0, 300} {
		p.reads, p.checks = 0, 0
		p.width.Set(w)
		tt.Frame()
		tt.Frame()
		if (p.reads > 0) != (w == 0 || w == 300) {
			t.Errorf("width %v triggered %d data reads", w, p.reads)
		}
		if p.checks != 0 {
			t.Errorf("plain track performed %d decoration checks", p.checks)
		}
	}
}

func BenchmarkTrackResize(b *testing.B) {
	ui.TakeTurn(b)
	var p trackProbe
	tt := p.mount(100)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	b.ReportAllocs()
	p.reads, p.checks = 0, 0
	for b.Loop() {
		p.width.Set(601 - p.width.Peek())
		tt.Frame()
	}
	b.ReportMetric(float64(p.reads)/float64(b.N), "reads/op")
	b.ReportMetric(float64(p.checks)/float64(b.N), "checks/op")
}

func TestInspectionTransfersBetweenViews(t *testing.T) {
	ui.TakeTurn(t)
	ic := NewInspectionController()
	key := metercore.ItemKey{ID: "shared"}
	a, b := true, true
	for _, src := range []*inspectionSource{&ic.hovered, &ic.focused} {
		ic.inspect(src, &a, key, true)
		gen := ic.hoverFocusGen.Peek()
		ic.inspect(src, &b, key, true)
		ic.inspect(src, &a, key, false)
		ic.inspect(src, nil, key, false)
		if src.owner != &b || ic.hoverFocusGen.Peek() != gen {
			t.Error("stale exit changed transferred inspection")
		}
		ic.inspect(src, &b, key, false)
		if *src != (inspectionSource{}) {
			t.Error("owner exit did not release inspection")
		}
	}
}

func TestAvailabilitySettlesWhenDisabled(t *testing.T) {
	ui.TakeTurn(t)
	disabled := ui.NewSignal(false)
	var instant bool
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		host := ui.Box().Style(s.Size(48)).Disabled(disabled)
		avail := ObserveAvailability(host)
		ui.Watch(avail.Instant.Get, func(v, _ bool) { instant = v })
	}, 100, 100)
	defer tt.Close()
	for _, d := range []bool{false, true, false} {
		disabled.Set(d)
		tt.Frame()
		tt.Frame()
		if instant != d || tt.FrameRequested() {
			t.Errorf("disabled=%t instant=%t requested=%t", d, instant, tt.FrameRequested())
		}
	}
}

func TestAsyncUsageMark(t *testing.T) {
	ui.TakeTurn(t)
	var src *ui.AsyncSource[UsageInk]
	tt := ui.NewTester(func() {
		ink, supply := ui.NewAsyncSource[UsageInk]()
		src = supply
		UsageMark(theme.TokensOf(), 12, 12, ink.Get)
	}, 80, 80)
	defer tt.Close()
	tt.Frame()
	before := bytes.Clone(tt.Image().Pix)
	src.Resolve(UsageInk{Raw: s.RGB(200, 20, 30)})
	tt.Frame()
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("first ink did not repaint")
	}
}

func TestAsyncTrackDecoration(t *testing.T) {
	ui.TakeTurn(t)
	var src *ui.AsyncSource[bool]
	var decorated bool
	alive := true
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		input, supply := ui.NewAsyncSource[bool]()
		src = supply
		root := ui.Column().Style(s.Width(300))
		avail := ObserveAvailability(root)
		items := []metercore.TrackItem{{Key: metercore.ItemKey{ID: "a"}, Label: "Track", Value: 10}}
		root.Children(func() {
			Mount(ui.Current(), &alive, ui.NewSignal(&Data{Items: items, Denominator: 10}), NewInspectionController(), ui.NewSignal(-1), theme.TokensOf(), avail, Config{
				Height: 20, DecorateActive: input,
				Decorate: func(*ui.Painter, *mount.FramePacer, ui.Rect, metercore.TrackItem, s.Color, bool) {
					decorated = input.Peek()
				},
			})
		})
	}, 320, 120)
	defer tt.Close()
	tt.Frame()
	src.Resolve(true)
	tt.Frame()
	if !decorated {
		t.Fatal("decoration did not repaint on first activation")
	}
}

func TestMountNonFiniteDimFade(t *testing.T) {
	for _, badFade := range []float32{
		float32(math.NaN()),
		float32(math.Inf(1)),
		float32(math.Inf(-1)),
		1.5,
	} {
		ui.TakeTurn(t)
		keyA := metercore.ItemKey{ID: "a"}
		keyB := metercore.ItemKey{ID: "b"}
		items := []metercore.TrackItem{
			{Key: keyA, Label: "A", Value: 40},
			{Key: keyB, Label: "B", Value: 40},
		}
		ic := NewInspectionController()
		alive := true
		tt := ui.NewTester(func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			root := ui.Column().Style(s.Width(300))
			avail := ObserveAvailability(root)
			tokens := theme.TokensOf()
			active := ic.Follow(&alive, func() []metercore.TrackItem { return items }, avail.Disabled)
			root.Children(func() {
				Mount(ui.Current(), &alive, ui.NewSignal(&Data{
					Items:       items,
					Colors:      []s.Color{s.RGB(40, 120, 220), s.RGB(60, 180, 110)},
					Denominator: 100,
					Used:        80,
					Limit:       100,
					Label:       "Usage",
				}), ic, active, tokens, avail, Config{Height: 16, DimFade: badFade})
			})
		}, 320, 60)
		tt.Frame()
		ic.SetHovered(keyA, true)
		tt.Frame()
		tt.Advance(50 * 1e6)
		tt.Frame()
		tt.Close()
	}
}

func TestMountNonFiniteOverageData(t *testing.T) {
	ui.TakeTurn(t)
	renderTrack := func(d *Data) ([]byte, []ui.AccessInfo) {
		alive := true
		ic := NewInspectionController()
		tt := ui.NewTester(func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			root := ui.Column().Style(s.Width(300))
			avail := ObserveAvailability(root)
			tokens := theme.TokensOf()
			active := ui.NewSignal(-1)
			root.Children(func() {
				Mount(ui.Current(), &alive, ui.NewSignal(d), ic, active, tokens, avail, Config{Height: 16})
			})
		}, 300, 32)
		defer tt.Close()
		tt.Frame()
		return bytes.Clone(tt.Image().Pix), tt.AccessAll()
	}
	items := []metercore.TrackItem{{Key: metercore.ItemKey{ID: "a"}, Label: "A", Value: 90}}
	colors := []s.Color{s.RGB(40, 120, 220)}

	noMarkPix, _ := renderTrack(&Data{
		Items: items, Colors: colors, Denominator: 100, Used: 90, Limit: 80, Label: "Context", Saturate: true,
	})
	validOverPix, _ := renderTrack(&Data{
		Items: items, Colors: colors, Denominator: 100, Used: 90, Limit: 80, Label: "Context", Saturate: false,
	})
	if bytes.Equal(noMarkPix, validOverPix) {
		t.Fatal("fixture failed to distinguish visible overage mark from saturated track")
	}

	for _, tc := range []struct {
		name        string
		used, limit float64
		denom       float64
		wantMeter   bool
	}{
		{"nan used", math.NaN(), 80, 100, false},
		{"inf used", math.Inf(1), 80, 100, false},
		{"nan limit", 90, math.NaN(), 100, true},
		{"inf denom", 90, 80, math.Inf(1), false},
		{"zero limit", 10, 0, 100, true},
		{"negative limit zero used", 0, -1, 100, true},
		{"negative limit negative used", -2, -3, 100, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := &Data{
				Items: items, Colors: colors, Denominator: tc.denom, Used: tc.used, Limit: tc.limit, Label: "Context",
			}
			gotPix, acc := renderTrack(d)
			meterCount := 0
			for _, a := range acc {
				if a.Role == ui.RoleMeter {
					meterCount++
					if !tc.wantMeter {
						t.Fatalf("non-finite data published RoleMeter: %+v", a)
					}
				}
				if math.IsNaN(a.Min) || math.IsNaN(a.Max) || math.IsNaN(a.Now) ||
					math.IsInf(a.Min, 0) || math.IsInf(a.Max, 0) || math.IsInf(a.Now, 0) {
					t.Fatalf("non-finite accessibility range published: %+v", a)
				}
			}
			if tc.wantMeter && meterCount != 1 {
				t.Fatalf("expected 1 valid RoleMeter, got %d", meterCount)
			}
			if tc.denom == 100 && !bytes.Equal(gotPix, noMarkPix) {
				t.Fatalf("non-finite Used/Limit painted spurious overage mark")
			}
		})
	}
}
