package status_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStatusRevealSkipsMotionWhenWindowHiddenInactiveOrOffscreen(t *testing.T) {
	for _, kind := range []string{"indicator", "symbol", "taskmarker"} {
		for _, mode := range []string{"hidden", "inactive", "offscreen"} {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				stateSig := ui.NewSignal(status.StatusPending)
				scroll := ui.NewScrollState()
				tt := testkit.New(t, func() {
					tokens := theme.TokensOf()
					render := func() {
						switch kind {
						case "indicator":
							status.StatusIndicator(status.StatusIndicatorOptions{StateFunc: stateSig.Get, Label: "Job"}).Key("target")
						case "symbol":
							marker := ui.Box().Key("target").Style(
								s.Width(status.IndicatorSize),
								s.Height(status.IndicatorSize),
								s.Align(s.Center),
								s.Justify(s.Center),
							)
							status.SymbolWith(marker, status.SymbolOptions{
								StateFunc: stateSig.Get,
								GlyphFunc: func() *ui.SVG { return stateSig.Get().Glyph() },
								ColorFunc: func() s.Color { return stateSig.Get().ColorForTokens(*tokens.Get()) },
								Size:      16,
							})
						case "taskmarker":
							status.TaskMarker(status.TaskMarkerOptions{StateFunc: stateSig.Get}).Key("target")
						}
					}
					if mode == "offscreen" {
						ui.ScrollView().Style(s.Size(240, 80)).TrackScroll(scroll).Children(func() {
							ui.Box().Style(s.Height(320), s.NoShrink(true))
							render()
						})
					} else {
						ui.Column().Style(s.Padding(12)).Children(render)
					}
				}, testkit.WithSize(260, 100))
				tt.Frame()

				switch mode {
				case "hidden":
					tt.SetWindowHidden(true)
				case "inactive":
					tt.SetWindowActive(false)
				}
				tt.Frame()

				stateSig.Set(status.StatusDone)
				tt.Frame()
				if tt.FrameRequested() || tt.Animating() {
					t.Fatalf("%s (%s) scheduled reveal frames on completion", kind, mode)
				}

				if mode == "hidden" {
					tt.SetWindowHidden(false)
					tt.Frame()
					if tt.FrameRequested() || tt.Animating() {
						t.Fatalf("%s replayed completion reveal after window became visible", kind)
					}
				}
				if mode == "inactive" || mode == "hidden" {
					settled := bytes.Clone(tt.Image().Pix)
					tt.Advance(250 * time.Millisecond)
					if tt.FrameRequested() || tt.Animating() || !bytes.Equal(settled, tt.Image().Pix) {
						t.Fatalf("%s (%s) did not land on its final settled Done frame", kind, mode)
					}
				}
			})
		}
	}
}
