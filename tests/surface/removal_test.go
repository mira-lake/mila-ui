package surface_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestRemovedTitleReturnsToExpand(t *testing.T) {
	title := ui.NewSignal("Release notes")
	h := testkit.New(t, func() {
		surface.PanelHeader(surface.PanelHeaderOptions{Title: title.Get, OnExpand: func() {}, OnClose: func() {}})
	}, testkit.WithSize(640, 640), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)

	h.MustFocus("Show full title: Release notes")
	title.Set("")
	h.SettleFrames(4)
	if !h.Focused("Expand panel") {
		t.Fatal("expected focus on Expand panel")
	}
}

func TestRemovedTitleDoesNotActivatePanelActions(t *testing.T) {
	for _, mode := range []string{"expand", "close only"} {
		t.Run(mode, func(t *testing.T) {
			title := ui.NewSignal("Build")
			clicks := 0
			action := func() { clicks++ }
			o := surface.PanelHeaderOptions{Title: title.Get, OnClose: action}
			if mode == "expand" {
				o.OnExpand = action
			}
			h := testkit.New(t, func() { surface.PanelHeader(o) })
			h.SetLocale("en")
			h.MustFocus("Show full title: Build")
			h.KeyPress(0, ui.KeySpace)
			title.Set("")
			h.SettleFrames(3)
			h.KeyRepeat(0, ui.KeySpace)
			h.KeyRelease(0, ui.KeySpace)
			if clicks != 0 || h.Focused("Close panel") {
				t.Fatal("title removal triggered a panel action or focused close")
			}
			if mode == "expand" {
				h.Key(0, ui.KeySpace)
				if clicks != 1 {
					t.Fatal("fresh Space did not activate expand")
				}
			}
		})
	}
}
