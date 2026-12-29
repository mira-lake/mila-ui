package markdownexamples

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// SourceModel holds retained state for toggling between rendered Markdown and raw source.
type SourceModel struct {
	Reader       markdown.State
	SourceScroll *ui.ScrollState
	ShowSource   *ui.Signal[bool]
}

// NewSourceModel creates retained state for MarkdownReader10.
func NewSourceModel() *SourceModel {
	return &SourceModel{
		SourceScroll: ui.NewScrollState(),
		ShowSource:   ui.NewSignal(false),
	}
}

// Close releases retained reader state on permanent retirement.
func (m *SourceModel) Close() { m.Reader.Reset() }

// SectionJumpModel holds retained state for deferred heading navigation in MarkdownReader12.
type SectionJumpModel struct {
	Reader             markdown.State
	Section24Requested *ui.Signal[bool]
}

// NewSectionJumpModel creates retained state for MarkdownReader12.
func NewSectionJumpModel(openLink func(string)) *SectionJumpModel {
	m := &SectionJumpModel{
		Section24Requested: ui.NewSignal(false),
	}
	m.Reader.Native.OnLink = func(dest string) bool {
		if strings.HasPrefix(dest, "#") {
			m.Reader.ScrollToAnchor(dest)
			return true
		}
		if openLink != nil {
			openLink(dest)
		}
		return true
	}
	return m
}

// Close releases retained reader state on permanent retirement.
func (m *SectionJumpModel) Close() { m.Reader.Reset() }

// FocusRailModel holds retained FocusRailState and per-reply markdown.State owners.
type FocusRailModel struct {
	Rail    markdown.FocusRailState
	Replies [2]markdown.State
}

// Close releases the focus rail and every reply reader on permanent retirement.
func (m *FocusRailModel) Close() {
	m.Rail.Reset()
	for i := range m.Replies {
		m.Replies[i].Reset()
	}
}

// MarkdownReader10 demonstrates switching between rendered Markdown and verbatim raw source.
//
//mila:example MarkdownReader-10
func MarkdownReader10(model *SourceModel, originalSource string) {
	// Retain model.Reader (call Reset on retirement), model.SourceScroll = ui.NewScrollState(),
	// and model.ShowSource = ui.NewSignal(false) outside View.
	label := func() string {
		if model.ShowSource.Get() {
			return "View rendered"
		}
		return "View source"
	}
	button.Button(label, button.Options{
		Style: button.Style{Variant: button.Quiet, Size: button.Small},
	}).KeepFocus().OnClick(func() { model.ShowSource.Set(!model.ShowSource.Peek()) })
	ui.Column().Key("rendered").Hidden(model.ShowSource).Children(func() {
		markdown.Reader(&model.Reader, originalSource, markdown.ReaderOptions{
			Title:      prop.Str("README.md"),
			Height:     220,
			BodySize:   16,
			Controls:   true,
			Paused:     model.ShowSource.Get,
			CopySource: true,
		})
	})
	ui.Column().Key("source").Hidden(func() bool { return !model.ShowSource.Get() }).Children(func() {
		markdown.RawBlock(originalSource, model.SourceScroll, 260)
	})
	// Original-source export preserves CRLF, tabs, and trailing spaces verbatim.
}

// MarkdownReader11 demonstrates transparent fallbacks for images, raw HTML, math, and diagrams.
//
//mila:example MarkdownReader-11
func MarkdownReader11(model *ReaderModel, source string, active *ui.Signal[bool]) {
	// Retain model.Reader on the owning model and call model.Reader.Reset() when clearing the view.
	// Without LoadImage, images display their alt text with zero network fetches.
	// Without Math or Code["mermaid"], formula and diagram sources stay readable.
	// Add only explicitly host-authorized loaders/renderers on model.Reader.Native.
	markdown.Reader(&model.Reader, source, markdown.ReaderOptions{
		Title:      prop.Str("README.md"),
		Height:     0,
		Controls:   true,
		CopySource: true,
		CopyCode:   false,
		BodySize:   16,
		Style:      codeblock.CodeStyleMila,
		ColorMode:  codeblock.CodeColorAuto,
		Streaming:  prop.False,
		Paused:     func() bool { return active != nil && !active.Get() },
	})
}

// MarkdownReader12 demonstrates long-document heading tracking and programmatic section navigation.
//
//mila:example MarkdownReader-12
func MarkdownReader12(model *SectionJumpModel, source string, active *ui.Signal[bool]) {
	// Retain model.Reader (call Reset on retirement) and model.Section24Requested outside View.
	// Route "#..." links to model.Reader.ScrollToAnchor and use Section24Requested for explicit button jumps.
	ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		markdown.Reader(&model.Reader, source, markdown.ReaderOptions{
			Title:         prop.Str("README.md"),
			Height:        340,
			Controls:      true,
			CopySource:    true,
			TrackHeadings: true,
			BodySize:      16,
			Style:         codeblock.CodeStyleMila,
			ColorMode:     codeblock.CodeColorAuto,
			Paused:        func() bool { return active != nil && !active.Get() },
		})
		ui.Watch(func() string {
			if !model.Section24Requested.Get() || model.Reader.Scroll().MaxY() <= 0 {
				return ""
			}
			for _, heading := range model.Reader.Headings() {
				if heading.Label == "Section 24" {
					return heading.ID
				}
			}
			return ""
		}, func(id, _ string) {
			if id == "" || model.Reader.View() == nil {
				return
			}
			offset := max(0, model.Reader.View().Shown().Y-model.Reader.Scroll().Y())
			if model.Reader.ScrollToHeading(id, offset) {
				model.Section24Requested.Set(false)
			}
		})
		button.Button("Go to section 24", button.Options{}).KeepFocus().OnClick(func() {
			model.Section24Requested.Set(true)
		})
	})
}

// MarkdownReader13 demonstrates built-in literal in-document find with match navigation.
//
//mila:example MarkdownReader-13
func MarkdownReader13(model *ReaderModel, source string, active *ui.Signal[bool]) {
	// Outside View: retain model.Reader (markdown.State) and call Reset() when clearing the view.
	markdown.Reader(&model.Reader, source, markdown.ReaderOptions{
		Title:      prop.Str("README.md"),
		Height:     340,
		Find:       true,
		Controls:   true,
		CopySource: true,
		CopyCode:   false,
		BodySize:   16,
		Style:      codeblock.CodeStyleMila,
		ColorMode:  codeblock.CodeColorAuto,
		Streaming:  prop.False,
		Paused:     func() bool { return active != nil && !active.Get() },
	})
}

// MarkdownReader14 demonstrates a conversation FocusRail tracking prose replies while skipping tool rows.
//
//mila:example MarkdownReader-14
func MarkdownReader14(model *FocusRailModel, replySources [2]string, active *ui.Signal[bool], renderToolSummary func(string)) {
	// Outside View: retain one FocusRailState per conversation container and one
	// markdown.State per reply; call Reset() on each when clearing the view.
	replyOpts := markdown.ReaderOptions{
		BodySize:   16,
		Style:      codeblock.CodeStyleMila,
		ColorMode:  codeblock.CodeColorAuto,
		HideHeader: true,
		CopyCode:   true,
		Paused:     func() bool { return active != nil && !active.Get() },
	}
	markdown.FocusRail(&model.Rail, markdown.FocusRailOptions{
		Height: 520,
	}, func(sc *markdown.FocusRailScope) {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Children(func() {
			renderToolSummary("Read 6 files · 12s")
			sc.Track("reply-1", func() {
				markdown.Reader(&model.Replies[0], replySources[0], replyOpts)
			})
			renderToolSummary("Ran 3 commands and updated 4 files")
			sc.Track("reply-2", func() {
				markdown.Reader(&model.Replies[1], replySources[1], replyOpts)
			})
		})
	})
}
