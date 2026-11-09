package mila

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

// ActivityRef identifies one original occurrence in one window incarnation.
// Names and display order are never identity.
type ActivityRef struct{ Session, Turn, Call, Window string }

// ActivityCoverage describes supplied text, independently of execution status.
type ActivityCoverage uint8

const (
	ActivityMissing ActivityCoverage = iota
	ActivityEmpty
	ActivityPartial
	ActivityComplete
)

// ActivityText retains exact supplied bytes. Range describes the loaded window;
// Saved describes the separately known saved extent. Language is declared only.
// Markdown must be explicitly authorized by the source, never inferred.
type ActivityText struct {
	Label, Text, Language, Range, Saved string
	Coverage                            ActivityCoverage
	Markdown                            bool
}

// ActivityPart is one original text or media occurrence in an ordered detail.
// ID is stable and unique within the original call; a non-nil Media selects
// media presentation, otherwise Text is rendered with its own reader state.
type ActivityPart struct {
	ID    string
	Text  ActivityText
	Media *MediaItem
}

// ActivityDetail is a complete replacement snapshot, not an append instruction.
// Omit unknown sections; explicit empty sections use ActivityEmpty.
type ActivityDetail struct {
	Parameters, Result, Output, Error ActivityText
	Summary                           ActivityText
	Media                             []MediaItem
	Complete                          bool
	// Non-nil Parts replaces the simple section fields and trailing Media.
	// Supply original order, including repeated media occurrences. An empty
	// non-nil slice explicitly supplies no parts rather than reviving old fields.
	Parts []ActivityPart
}

// ActivityRead captures the original target, source identity and request generation.
// Pass it unchanged to Apply from the caller's Window.Update closure.
type ActivityRead struct {
	Ref        ActivityRef
	Source     string
	Generation uint64
}

// ActivityState owns local disclosure, loaded data and independent readers.
// Initialize once per original ref/source identity outside rendering; do not copy after use.
type ActivityState struct {
	Ref         ActivityRef
	Source      string
	Open        bool
	Detail      ActivityDetail
	Failure     string
	Loading     bool
	generation  uint64
	pending     ActivityRead
	readers     [5]activityReader
	partReaders map[string]*activityReader
}
type activityReader struct {
	Formatted     bool
	Raw, Rendered ui.ScrollState
	Markdown      markdown.Options
	ready         bool
	Code          editor.State
	json          jsonPresentation
}

// BeginRead emits no I/O. A caller capability must explicitly consume the token.
func (s *ActivityState) BeginRead() (ActivityRead, bool) {
	if !s.Open || s.Loading || s.Detail.Complete {
		return ActivityRead{}, false
	}
	s.generation++
	s.pending = ActivityRead{s.Ref, s.Source, s.generation}
	s.Loading = true
	return s.pending, true
}

// Apply rejects wrong targets, versions, windows, superseded and closed reads.
// Failure preserves all loaded text, media and coverage. Success can be empty.
func (s *ActivityState) Apply(r ActivityRead, detail ActivityDetail, failure string) bool {
	if !s.Open || !s.Loading || r != s.pending || r.Ref != s.Ref || r.Source != s.Source {
		return false
	}
	s.Loading = false
	s.pending = ActivityRead{}
	s.Failure = failure
	if failure == "" {
		s.Detail = detail
	}
	return true
}

// InvalidateRead rejects an obsolete read when the same source has newer body
// content. It preserves disclosure, loaded data, reader modes and scroll. A new
// explicit read can replace the old content without remounting the original card.
func (s *ActivityState) InvalidateRead() {
	s.Loading = false
	s.pending = ActivityRead{}
	s.generation++
	s.Detail.Complete = false
	s.Failure = ""
}

// Close cancels local read acceptance, retaining content/modes/scroll for reopening.
// Call on window/target removal too; it never cancels tool execution.
func (s *ActivityState) Close() {
	s.Open = false
	s.Loading = false
	s.pending = ActivityRead{}
	s.generation++
}

// ForgetParts releases local readers for part IDs the host has permanently
// removed from this original source. Parts still present in Detail are retained.
// Do not call for temporary hiding or a partial reading window. Apply source
// invalidation separately so obsolete reads cannot restore removed content.
// Call on the owning UI thread; this does not alter content or tool execution.
func (s *ActivityState) ForgetParts(ids ...string) {
	for _, id := range ids {
		if !slices.ContainsFunc(s.Detail.Parts, func(p ActivityPart) bool { return p.ID == id }) {
			delete(s.partReaders, id)
		}
	}
}

// ActivityOptions contains truthful caller copy and an optional read capability.
// Title may use a native parsed action; Name always retains the original tool.
// PublicSummary selects the same disclosure for a real publicly supplied summary.
// No terminal-round error or parent-task conclusion is inferred from Status.
type ActivityOptions struct {
	Ref                                   ActivityRef
	Source, Title, Name, Overview, Status string
	PublicSummary                         bool
	Read                                  func(ActivityRead)
	// Link is only used by explicitly declared Markdown content.
	Link func(ActivityRef, string)
}

// ActivityCard composes the shared surface/disclosure and exact reading parts.
// Key by original occurrence before calling; ordinary updates never reset Open.
func ActivityCard(c *ui.Context, s *ActivityState, o ActivityOptions) ui.Element {
	return InfoCard(c).FillWidth().MinWidth(0).Children(func() {
		if s.Ref != o.Ref || s.Source != o.Source {
			ui.Text(c, "原调用与阅读来源不匹配").Role(ui.RoleStatus)
			return
		}
		title := o.Title
		if title == "" {
			title = o.Name
		}
		parts := ui.CollapsibleBase(c, &s.Open)
		StyleButton(c, parts.Trigger, ButtonStyle{Variant: Quiet}).FillWidth().MinWidth(0).Label(title).Children(func() {
			ui.Text(c, title).SingleLine().FontWeight(600).MaxWidth(140)
			ui.Text(c, o.Overview).SingleLine().Grow(1).MinWidth(0).FontSize(FontCaption)
			ui.Text(c, o.Status).FontSize(FontCaption)
			arrow := "›"
			if s.Open {
				arrow = "⌄"
			}
			ui.Text(c, arrow)
		})
		parts.Panel(func() {
			ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceControl).Children(func() {
				ui.Row(c).FillWidth().Gap(8).Children(func() {
					ui.Text(c, o.Name+" · "+o.Source).Grow(1).MinWidth(0).FontSize(FontCaption).Selectable()
					if !s.Detail.Complete && o.Read != nil {
						label := "读取详情"
						if activityHasLoadedContent(s.Detail) {
							label = "继续读取"
						}
						if s.Failure != "" {
							label = "重试读取"
						}
						if s.Loading {
							label = "读取中"
						}
						StyleButton(c, ui.Button(c, label), ButtonStyle{Variant: Quiet, Size: Small, Disabled: s.Loading}).KeepFocus().OnClick(func() {
							if r, ok := s.BeginRead(); ok {
								o.Read(r)
							}
						})
					}
				})
				if s.Failure != "" {
					ui.Text(c, "读取失败 · "+s.Failure).TextColor(c.Theme().Danger).Selectable()
				}
				if s.Detail.Parts != nil {
					for _, part := range s.Detail.Parts {
						c.Key(part.ID)
						if part.Media != nil {
							MediaCard(c, *part.Media)
							continue
						}
						if s.partReaders == nil {
							s.partReaders = make(map[string]*activityReader)
						}
						if s.partReaders[part.ID] == nil {
							s.partReaders[part.ID] = &activityReader{}
						}
						activityText(c, s.partReaders[part.ID], part.Text, "正文", o)
					}
				} else if o.PublicSummary {
					activityText(c, &s.readers[0], s.Detail.Summary, "公开思考摘要", o)
				} else {
					for i, part := range []ActivityText{s.Detail.Parameters, s.Detail.Result, s.Detail.Output, s.Detail.Error} {
						if part.Label == "" && part.Coverage == ActivityMissing && part.Text == "" {
							continue
						}
						c.Key(i)
						activityText(c, &s.readers[i+1], part, []string{"参数", "结果", "运行输出／进度", "实际工具错误"}[i], o)
					}
				}
				if s.Detail.Parts == nil {
					for _, media := range s.Detail.Media {
						c.Key(media.Ref)
						MediaCard(c, media)
					}
				}
			})
		})
		// Collapsible's bound input has been applied before this point.
		if !s.Open && s.Loading {
			s.Close()
		}
	})
}

func activityText(c *ui.Context, r *activityReader, p ActivityText, fallback string, o ActivityOptions) {
	if p.Coverage != ActivityComplete || p.Language != "json" {
		r.json = jsonPresentation{}
	}
	label := p.Label
	if label == "" {
		label = fallback
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceInline).Children(func() {
		ui.Text(c, label).FontWeight(600)
		switch p.Coverage {
		case ActivityMissing:
			ui.Text(c, "尚未取得")
			return
		case ActivityEmpty:
			ui.Text(c, "已取得 · 明确为空")
			return
		}
		extent := "完整正文"
		if p.Coverage == ActivityPartial {
			extent = "部分正文"
		}
		if p.Range != "" {
			extent += " · " + p.Range
		}
		if p.Saved != "" {
			extent += " · 保存范围：" + p.Saved
		}
		ui.Text(c, extent).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
		formatted := p.Text
		jsonOK := false
		if p.Coverage == ActivityComplete && p.Language == "json" {
			formatted, jsonOK = r.json.format(p.Text)
		}
		canFormat := jsonOK || p.Markdown || (p.Language != "" && p.Language != "json")
		if canFormat {
			ui.Checkbox(c, &r.Formatted, "格式化 · "+label).KeepFocus()
		}
		c.Key("raw")
		ui.Column(c).FillWidth().Hidden(r.Formatted && canFormat).Children(func() { RawBlock(c, p.Text, &r.Raw, activityRawHeight(p.Text)) })
		c.Key("formatted")
		ui.Column(c).FillWidth().Hidden(!r.Formatted || !canFormat).Children(func() {
			if p.Markdown {
				if !r.ready {
					r.Markdown = ReadingMarkdown()
					r.ready = true
				}
				r.Markdown.OnLink = func(link string) {
					if o.Link != nil {
						o.Link(o.Ref, link)
					}
				}
				ui.Scroll(c).TrackScroll(&r.Rendered).Height(180).Children(func() { markdown.View(c, p.Text, &r.Markdown) })
			} else if jsonOK {
				RawBlock(c, formatted, &r.Rendered, activityRawHeight(formatted))
			} else {
				if r.Code.Buffer == nil {
					r.Code = editor.State{Buffer: editor.NewBuffer(p.Text), ReadOnly: true, KeepScrollbars: true, NoScrollPastEnd: true, Label: label}
				} else if r.Code.Buffer.String() != p.Text {
					r.Code.Buffer.Set(p.Text)
				}
				r.Code.Buffer.SetLanguage(editor.LanguageNamed(p.Language))
				editor.View(c, &r.Code).Height(180).FillWidth()
			}
		})
	})
}

// Raw text does not wrap. Size short blocks on the shared 24-DIP line grid,
// reserving one grid unit for padding; long output retains its scroll viewport.
func activityRawHeight(text string) float32 {
	return min(160, SpaceSection*float32(strings.Count(text, "\n")+2))
}

func activityHasLoadedContent(detail ActivityDetail) bool {
	if detail.Parts != nil {
		for _, part := range detail.Parts {
			if part.Media != nil || part.Text.Coverage != ActivityMissing {
				return true
			}
		}
		return false
	}
	return detail.Parameters.Coverage != ActivityMissing || detail.Result.Coverage != ActivityMissing || detail.Output.Coverage != ActivityMissing || detail.Summary.Coverage != ActivityMissing || detail.Error.Coverage != ActivityMissing || len(detail.Media) > 0
}
