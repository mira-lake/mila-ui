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

// Within 2 DIP of the end counts as settled for a smooth return to latest.
func streamNearEnd(atEnd bool, y, maxY float32) bool {
	return atEnd || maxY <= 0 || y >= maxY-2
}

func markdownStreamMessage(row ui.ListRow) ui.Element {
	// List rows meet the scroll clip, so paint the ring inside the row.
	tokens := theme.TokensOf()
	ui.Effect(func() { row.Element().FocusRingOffset(-tokens.Get().Focus.Width) })
	return ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(16, 16))
}

// Native FollowEnd re-arms after any layout that still reaches the end, so
// hold before layout while paused at the bottom, visible, and still growing.
func (d *markdownReaderDemo) bindStreamSelectionHold(list *ui.ListElement[string, string], active func() bool) {
	ui.Watch(func() [2]bool {
		return [2]bool{len(list.SelectedTexts()) > 0, list.Selecting()}
	}, func(next, _ [2]bool) {
		if next[0] && ui.Untrack(list.AtEnd) && (d.Running.Peek() || !ui.Untrack(d.Reader.Revealed)) {
			d.holdingSelection.Set(true)
		}
	})
	ui.Watch(func() bool {
		return d.holdingSelection.Get() && list.AtEnd() && (d.Running.Get() || !d.Reader.Revealed()) && active()
	}, func(hold, _ bool) {
		if hold {
			list.HoldPlace()
			ui.AfterFrame(list.HoldPlace)
		}
	})
}

func (d *markdownReaderDemo) syncStreamFollow(v streamPosition) {
	if !v.atEnd {
		d.holdingSelection.Set(false)
	}
	if d.resumingFollow {
		switch {
		case streamNearEnd(v.atEnd, v.y, v.max):
			// Hand off to the list as soon as it reaches the end. A
			// lingering glide must not scroll back to an older offset.
			d.List.ScrollToEnd()
			d.resumingFollow, d.resumeTarget = false, 0
			d.hasNewBelow.Set(false)
			d.seenSourceLen = v.size
			return
		case v.max > d.resumeTarget:
			d.resumeTarget = v.max
			d.StreamScroll.ScrollTo(0, v.max, ui.Smooth)
			return
		case v.scrolling:
			return
		}
		d.resumingFollow, d.resumeTarget = false, 0
	}
	if v.atEnd {
		d.hasNewBelow.Set(false)
		if !d.holdingSelection.Peek() {
			d.seenSourceLen = v.size
		}
	} else if v.size > d.seenSourceLen {
		d.hasNewBelow.Set(true)
	}
}

func (d *markdownReaderDemo) jumpToLatest(reduced bool) {
	d.holdingSelection.Set(false)
	d.hasNewBelow.Set(false)
	if reduced || streamNearEnd(d.List.AtEnd(), d.StreamScroll.Y(), d.StreamScroll.MaxY()) {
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

func (d *markdownReaderDemo) cancelStreamResume(ev ui.ScrollEvent) bool {
	if ev.DY > 0 && d.StreamScroll.MaxY() > 0 && d.List.AtEnd() {
		d.holdingSelection.Set(false)
	}
	d.interruptStreamResume()
	return false
}
