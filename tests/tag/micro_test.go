package tag_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTagMicroDensityAndMonospace(t *testing.T) {
	checkedMed := ui.NewSignal(true)
	checkedMicro := ui.NewSignal(true)
	var mEl, sEl, cmEl, csEl ui.Element

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(8), s.Align(s.Center)).Children(func() {
			mEl = tag.Tag("node-west", tag.Options{Tone: tagTone(tag.TagNeutral), Variant: tag.Subtle})
			sEl = tag.Tag("node-west", tag.Options{
				Tone:       tagTone(tag.TagNeutral),
				Variant:    tag.Subtle,
				Size:       tag.TagMicro,
				Monospace:  true,
				Borderless: true,
			})
			cmEl = tag.CheckableTag(checkedMed, "node-west", tag.Options{Tone: tagTone(tag.TagNeutral), Variant: tag.Subtle})
			csEl = tag.CheckableTag(checkedMicro, "node-west", tag.Options{
				Tone:       tagTone(tag.TagNeutral),
				Variant:    tag.Subtle,
				Size:       tag.TagMicro,
				Monospace:  true,
				Borderless: true,
			})
		})
	}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceDark))

	tt.Frame()
	mediumH, microH := mEl.LayoutBounds().H, sEl.LayoutBounds().H
	checkMedH, checkMicroH := cmEl.LayoutBounds().H, csEl.LayoutBounds().H
	if mediumH < 23 || microH <= 0 || microH >= mediumH {
		t.Fatalf("expected TagMicro shorter than TagMedium: micro=%.1f medium=%.1f", microH, mediumH)
	}
	if checkMedH < 23 || checkMicroH <= 0 || checkMicroH >= checkMedH {
		t.Fatalf("expected CheckableTag TagMicro shorter than TagMedium: micro=%.1f medium=%.1f", checkMicroH, checkMedH)
	}
}
