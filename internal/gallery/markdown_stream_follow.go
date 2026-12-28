package gallery

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (d *markdownReaderDemo) streamStatus() ui.Element {
	c := ui.Current()
	return ui.Text(func() string {
		key := "Waiting"
		if d.Running.Get() {
			key = "Receiving"
		}
		if d.Done.Get() {
			key = "BytesDone"
			if d.Reader.Revealed() {
				key = "VisibleDone"
			}
		}
		return markdownCopy(c.Locale(), key)
	}).Style(theme.TextRoleStyle(theme.TextCaption)).Role(ui.RoleStatus)
}

func (d *markdownReaderDemo) streamFooter(reduced ui.Reader[bool]) {
	tok := theme.TokensOf()
	list := d.List
	divider.Divider(divider.Options{Decorative: true})
	ui.Row().Style(
		style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true),
		theme.Style(func(t *theme.Tokens) style.Attr {
			caption := t.Typography.Style(theme.TextCaption)
			line := float32(math.Ceil(float64(caption.Size * caption.LineHeight)))
			return style.MinHeight(max(theme.ControlHeightLarge, 2*(line+theme.SpaceMicro)))
		}),
		style.Padding(theme.SpaceMicro, theme.SpaceTight), style.PaddingStart(theme.SpaceGroup), style.Gap(theme.SpaceInline),
		paintutil.SurfaceInset(tok),
	).Children(func() {
		d.streamStatus().Style(style.Grow(1), style.MinWidth(0), style.MaxLines(2), style.Ellipsis("…"), paintutil.SecondaryText(tok)).TooltipTruncated()
		latest := button.Button(func() string { return i18n.Text("codeBlockLatest", nil) }, button.Options{
			Style: button.Style{Variant: button.Neutral, Size: button.Small},
		}).Key("follow-pill").Style(style.NoShrink(true)).KeepFocus().OnClick(func() {
			d.jumpToLatest(reduced.Peek())
		})
		ui.Watch(func() bool { return d.hasNewBelow.Get() && !list.AtEnd() }, func(show, _ bool) {
			// Keep keyboard navigation in the conversation when the action disappears.
			if !show && latest.Focused() {
				list.Focus(ui.FocusOptions{PreventScroll: true})
			}
			latest.Hidden(!show)
		})
	})
}

type streamPosition struct {
	atEnd, scrolling bool
	y, max           float32
	size             int
}

func markdownStreamMessage(row ui.ListRow) ui.Element {
	// List rows meet the scroll clip, so paint the ring inside the row.
	tokens := theme.TokensOf()
	ui.Effect(func() { row.Element().FocusRingOffset(-tokens.Get().Focus.Width) })
	return ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(16, 16))
}

func (d *markdownReaderDemo) syncStreamFollow(v streamPosition) {
	if d.resumingFollow {
		switch {
		case v.atEnd || !v.scrolling:
			target := min(d.resumeTarget, v.max)
			if v.atEnd || v.max > 0 && v.y >= target-2 {
				// Hand off to the list as soon as it reaches the end. A
				// lingering glide must not scroll back to an older offset.
				d.List.ScrollToEnd()
				d.seenSourceLen = v.size
				d.hasNewBelow.Set(false)
			}
			d.resumingFollow, d.resumeTarget = false, 0
		case v.max > d.resumeTarget:
			d.resumeTarget = v.max
			d.StreamScroll.ScrollTo(0, d.resumeTarget, ui.Smooth)
		}
	}
	if v.atEnd || v.max <= 0 {
		d.hasNewBelow.Set(false)
		d.seenSourceLen = v.size
	} else if !d.resumingFollow && v.size > d.seenSourceLen {
		d.hasNewBelow.Set(true)
	}
}

func (d *markdownReaderDemo) jumpToLatest(reduced bool) {
	d.hasNewBelow.Set(false)
	if reduced || d.StreamScroll.MaxY() <= 0 {
		d.resumingFollow = false
		d.seenSourceLen = len(d.Source.Peek())
		d.List.ScrollToEnd()
		return
	}
	d.resumingFollow = true
	d.resumeTarget = d.StreamScroll.MaxY()
	d.StreamScroll.ScrollTo(0, d.resumeTarget, ui.Smooth)
}

func (d *markdownReaderDemo) interruptStreamResume() {
	if !d.resumingFollow {
		return
	}
	d.resumingFollow, d.resumeTarget = false, 0
	// Take over both queued and active motion without moving the text.
	d.List.ScrollBy(0)
	d.hasNewBelow.Set(len(d.Source.Peek()) > d.seenSourceLen && !d.List.AtEnd())
}

func (d *markdownReaderDemo) cancelStreamResume(ui.ScrollEvent) bool {
	d.interruptStreamResume()
	return false
}
