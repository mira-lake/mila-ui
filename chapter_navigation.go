package mila

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

// ChapterRef includes stable original round and optional chapter identity.
// Empty Chapter means a normal round, never absence from the directory.
type ChapterRef struct{ Session, Round, Chapter, Window, Source, Version string }
type ChapterEntry struct {
	Ref                                        ChapterRef
	Number                                     int
	Title, Summary, Original, AssistantExcerpt string
	CanEdit, CanRemove                         bool
	Pending                                    bool
	Failure                                    string
}

// ChapterDescription distinguishes omitted (keep) from explicit replacement,
// including explicit clear. Never reconstruct missing descriptions from summaries.
type ChapterDescription struct {
	Replace bool
	Text    string
}
type ChapterEdit struct {
	Ref         ChapterRef
	Title       string
	Description ChapterDescription
	Remove      bool
}

// ChapterDraft is local and retained by original ref while hidden. Limits come
// from actual host/native validation, not an invented UI quota; zero is unlimited.
type ChapterDraft struct {
	Ref                ChapterRef
	Title, Description string
	ReplaceDescription bool
	Failure            string
}

func (d *ChapterDraft) Intent(titleLimit, descriptionLimit int) (ChapterEdit, bool) {
	d.Failure = ""
	if strings.TrimSpace(d.Title) == "" {
		d.Failure = "标题不能为空"
		return ChapterEdit{}, false
	}
	if titleLimit > 0 && utf8.RuneCountInString(d.Title) > titleLimit {
		d.Failure = "标题超过来源允许长度"
		return ChapterEdit{}, false
	}
	if d.ReplaceDescription && descriptionLimit > 0 && utf8.RuneCountInString(d.Description) > descriptionLimit {
		d.Failure = "说明超过来源允许长度"
		return ChapterEdit{}, false
	}
	return ChapterEdit{Ref: d.Ref, Title: d.Title, Description: ChapterDescription{d.ReplaceDescription, d.Description}}, true
}

// ChapterNavigationState retains window-local directory/drafts. Query is sent
// to the host's full index, not used to pretend loaded entries cover all history.
type ChapterNavigationState struct {
	Open, Pinned      bool
	Query, RoundDraft string
	Scroll            ui.ScrollState
	Drafts            map[ChapterRef]*ChapterDraft
}
type ChapterNavigationOptions struct {
	Entries                      []ChapterEntry
	Coverage, Failure            string
	Loading, Narrow              bool
	TitleLimit, DescriptionLimit int
	Search                       func(string)
	JumpNumber                   func(string)
	Select                       func(ChapterRef)
	Edit                         func(ChapterEdit)
	Refresh, More                func()
	Start, Latest                func()
}

// ChapterNavigation consumes the index from round one in original order. Host
// filters/searches/pages it, owns revisions/persistence and validates one chapter
// per round. Selecting a narrow drawer closes it only on actual selection.
func ChapterNavigation(c *ui.Context, s *ChapterNavigationState, o ChapterNavigationOptions) ui.Element {
	return ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceControl).Children(func() {
		ui.Row(c).FillWidth().Gap(SpaceInline).Children(func() {
			ui.Text(c, "轮次与章节").FontWeight(600).Grow(1)

			if o.Refresh != nil {
				StyleButton(c, ui.Button(c, "↻"), ButtonStyle{Variant: Quiet, Size: Small, Disabled: o.Loading}).Label("刷新目录").OnClick(o.Refresh)
			}
			ui.Checkbox(c, &s.Pinned, "固定")
		})
		StyleInput(c, ui.TextInput(c, &s.Query)).Label("查找原话").Placeholder("查找原话").FillWidth()
		if o.Search != nil {
			StyleButton(c, ui.Button(c, "查找"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() { o.Search(s.Query) })
		}
		ui.Row(c).FillWidth().Gap(SpaceInline).Children(func() {
			StyleInput(c, ui.TextInput(c, &s.RoundDraft)).Label("跳到轮次").Placeholder("轮号").Grow(1).MinWidth(0)
			if o.JumpNumber != nil {
				StyleButton(c, ui.Button(c, "跳转"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() { o.JumpNumber(s.RoundDraft) })
			}
		})
		if o.Coverage != "" {
			ui.Text(c, o.Coverage).FontSize(FontCaption)
		}
		if o.Failure != "" {
			ui.Text(c, o.Failure).TextColor(c.Theme().Danger).Selectable()
		}
		ui.Scroll(c).TrackScroll(&s.Scroll).FillWidth().Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceInline).Children(func() {
				if o.Start != nil {
					StyleButton(c, ui.Button(c, "会话开始"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(o.Start)
				}
				if o.Latest != nil {
					StyleButton(c, ui.Button(c, "回到最新"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() { s.Open = false; o.Latest() })
				}
				for _, entry := range o.Entries {
					e := entry
					c.Key(e.Ref)
					ui.Column(c).FillWidth().MinWidth(0).Children(func() {
						label := fmt.Sprintf("第 %d 轮", e.Number)
						if e.Ref.Chapter != "" {
							label += " · ◆ " + e.Title
						}
						b := StyleButton(c, ui.Button(c, label), ButtonStyle{Variant: Quiet, Disabled: o.Select == nil}).FillWidth().Justify(ui.Start)
						if e.Ref.Chapter != "" {
							b.TextColor(c.Theme().Accent)
						}
						b.OnClick(func() {
							if o.Select != nil {
								o.Select(e.Ref)
								if o.Narrow && !s.Pinned {
									s.Open = false
								}
							}
						})
						if e.Original != "" {
							ui.Text(c, e.Original).SingleLine().FontSize(FontCaption)
						}
						if e.Failure != "" {
							ui.Text(c, e.Failure).TextColor(c.Theme().Danger).Selectable()
						}
						if e.Summary != "" {
							ui.Text(c, e.Summary).FontSize(FontCaption)
						}
						if e.CanEdit && o.Edit != nil {
							d := s.Drafts[e.Ref]
							if d != nil {
								chapterDraftView(c, d, o, e.Pending)
							}
							StyleButton(c, ui.Button(c, "编辑章节"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() {
								if s.Drafts == nil {
									s.Drafts = map[ChapterRef]*ChapterDraft{}
								}
								if s.Drafts[e.Ref] == nil {
									s.Drafts[e.Ref] = &ChapterDraft{Ref: e.Ref, Title: e.Title, Description: e.Summary}
								}
							})
						}
						if e.CanRemove && o.Edit != nil {
							StyleButton(c, ui.Button(c, "移除章节标记"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() { o.Edit(ChapterEdit{Ref: e.Ref, Remove: true}) })
						}
					})
				}
				if o.More != nil {
					StyleButton(c, ui.Button(c, "继续读取目录"), ButtonStyle{Variant: Quiet, Size: Small, Disabled: o.Loading}).OnClick(o.More)
				}
			})
		})
	})
}
func chapterDraftView(c *ui.Context, d *ChapterDraft, o ChapterNavigationOptions, pending bool) {
	c.Key("chapter-draft")
	ui.Column(c).FillWidth().Gap(SpaceInline).Children(func() {
		SettingRow(c, FieldOptions{Label: "章节标题", Stacked: true}, func() ui.Element {
			return StyleInput(c, ui.TextInput(c, &d.Title)).FillWidth()
		})
		ui.Checkbox(c, &d.ReplaceDescription, "替换说明（留空明确清除）")
		SettingRow(c, FieldOptions{Label: "章节说明", Stacked: true}, func() ui.Element {
			return StyleInput(c, ui.TextInput(c, &d.Description)).FillWidth().Disabled(!d.ReplaceDescription)
		})
		if d.Failure != "" {
			ui.Text(c, d.Failure).TextColor(c.Theme().Danger)
		}
		StyleButton(c, ui.Button(c, "保存章节"), ButtonStyle{Size: Small, Disabled: pending}).OnClick(func() {
			if intent, ok := d.Intent(o.TitleLimit, o.DescriptionLimit); ok {
				o.Edit(intent)
			}
		})
	})
}

// ChapterTick uses one native tooltip for hover/focus; directory-open suppresses
// thinking/tool summary. Clicking emits location and never edits history.
func ChapterTick(c *ui.Context, e ChapterEntry, directoryOpen bool, selectRound func(ChapterRef)) ui.Element {
	b := StyleButton(c, ui.Button(c, fmt.Sprint(e.Number)), ButtonStyle{Variant: Quiet, Size: Small, Disabled: selectRound == nil}).Label(fmt.Sprintf("第 %d 轮", e.Number))
	if e.Ref.Chapter != "" {
		b.TextColor(c.Theme().Accent)
	}
	if !directoryOpen {
		b.Description(strings.TrimSpace(e.Title + " " + e.Original + " " + e.AssistantExcerpt))
		ui.TooltipBase(c, b, func(tip ui.Element) {
			tip.MaxWidth(280).Children(func() {
				InfoCard(c).FillWidth().MinWidth(0).Gap(SpaceMicro).Children(func() {
					if e.Ref.Chapter != "" && e.Title != "" {
						ui.Text(c, e.Title).SingleLine().FontWeight(600)
					}
					if e.Original != "" {
						ui.Text(c, e.Original).SingleLine().MinWidth(0)
					}
					if e.AssistantExcerpt != "" {
						ui.Text(c, e.AssistantExcerpt).MaxLines(2).MinWidth(0).FontSize(FontCaption)
					}
				})
			})
		})
	}
	return b.OnClick(func() {
		if selectRound != nil {
			selectRound(e.Ref)
		}
	})
}
