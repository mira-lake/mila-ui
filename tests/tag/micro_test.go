package tag_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTagMicroDensityAndMonospace(t *testing.T) {
	var mediumH, microH, checkMedH, checkMicroH float32
	checkedMed, checkedMicro := true, true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Fill().Padding(16).Gap(8).AlignItems(ui.Center).Children(func() {
			c.Key("med")
			m := tag.Tag(c, "usw1", tag.Options{Tone: tag.TagNeutral, Variant: tag.TagSubtle})
			mediumH = m.LayoutBounds().H
			c.Key("micro")
			s := tag.Tag(c, "usw1", tag.Options{
				Tone:       tag.TagNeutral,
				Variant:    tag.TagSubtle,
				Size:       tag.TagMicro,
				Monospace:  true,
				Borderless: true,
			})
			microH = s.LayoutBounds().H
			c.Key("check-med")
			cm := tag.CheckableTag(c, &checkedMed, "usw1", tag.Options{Tone: tag.TagNeutral, Variant: tag.TagSubtle})
			checkMedH = cm.LayoutBounds().H
			c.Key("check-micro")
			cs := tag.CheckableTag(c, &checkedMicro, "usw1", tag.Options{
				Tone:       tag.TagNeutral,
				Variant:    tag.TagSubtle,
				Size:       tag.TagMicro,
				Monospace:  true,
				Borderless: true,
			})
			checkMicroH = cs.LayoutBounds().H
		})
	}, 420, 120)
	tt.Frame()
	if mediumH < 23 || microH <= 0 || microH >= mediumH {
		t.Fatalf("expected TagMicro shorter than TagMedium: micro=%.1f medium=%.1f", microH, mediumH)
	}
	if checkMedH < 23 || checkMicroH <= 0 || checkMicroH >= checkMedH {
		t.Fatalf("expected CheckableTag TagMicro shorter than TagMedium: micro=%.1f medium=%.1f", checkMicroH, checkMedH)
	}
}
