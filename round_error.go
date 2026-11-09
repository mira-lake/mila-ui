package mila

import "github.com/egoist/mygo/ui"

// RoundErrorRef identifies the original native termination in one window
// incarnation. Error is the canonical ID shared by notification/end receipts.
type RoundErrorRef struct{ Session, Thread, Round, Error, Window string }

func (r RoundErrorRef) valid() bool {
	return r.Session != "" && r.Thread != "" && r.Round != "" && r.Error != "" && r.Window != ""
}

// RoundErrorCoverage describes detail availability, never termination or cause.
type RoundErrorCoverage uint8

const (
	RoundErrorMissing RoundErrorCoverage = iota
	RoundErrorEmpty
	RoundErrorPartial
	RoundErrorComplete
)

// RoundErrorDetail is a replacement snapshot. Explanation is native source copy,
// including any native review judgment; Raw always retains exact supplied bytes.
// JSON permits lossless formatting only for complete, valid JSON.
type RoundErrorDetail struct {
	Code, Explanation, Raw, Range string
	Coverage                      RoundErrorCoverage
	JSON                          bool
}

// RoundErrorRead captures the original source, body revision and request generation.
// Return it unchanged to Apply in the original Window.Update closure.
type RoundErrorRead struct {
	Ref              RoundErrorRef
	Source, Revision string
	Generation       uint64
}

// RoundErrorState is retained per original error/window, independently of active
// selection. Do not copy after use. Close on window disposal or target removal.
type RoundErrorState struct {
	Ref                        RoundErrorRef
	Source, Revision           string
	Open, Loading              bool
	Detail                     RoundErrorDetail
	Failure                    string
	Formatted                  bool
	RawScroll, FormattedScroll ui.ScrollState
	stale                      bool
	generation                 uint64
	pending                    RoundErrorRead
}

// BeginRead only captures a read intent; it has no execution or I/O capability.
func (s *RoundErrorState) BeginRead() (RoundErrorRead, bool) {
	if !s.Ref.valid() || s.Source == "" || !s.Open || s.Loading || !s.stale && (s.Detail.Coverage == RoundErrorComplete || s.Detail.Coverage == RoundErrorEmpty) {
		return RoundErrorRead{}, false
	}
	s.generation++
	s.pending = RoundErrorRead{s.Ref, s.Source, s.Revision, s.generation}
	s.Loading = true
	return s.pending, true
}

// Apply rejects obsolete, wrong-window and closed reads. Failure keeps all
// previously loaded content. Success replaces it, including explicitly empty data.
func (s *RoundErrorState) Apply(r RoundErrorRead, detail RoundErrorDetail, failure string) bool {
	if !s.Open || !s.Loading || r != s.pending || r.Ref != s.Ref || r.Source != s.Source || r.Revision != s.Revision {
		return false
	}
	s.Loading = false
	s.pending = RoundErrorRead{}
	s.Failure = failure
	if failure == "" {
		s.Detail = detail
		s.stale = false
	}
	return true
}

// Revise invalidates old reads for a new body revision on the same source.
// Loaded content, disclosure, modes and scroll remain on this original instance.
func (s *RoundErrorState) Revise(revision string) {
	if revision == s.Revision {
		return
	}
	s.Revision = revision
	s.invalidate()
	s.Failure = ""
	// Old complete content remains readable while the new revision is pending.
	s.stale = true
}
func (s *RoundErrorState) invalidate() {
	s.Loading = false
	s.pending = RoundErrorRead{}
	s.generation++
}

// Close ends local watching/acceptance, retaining readers. It never cancels or
// retries native execution. Reopening requires an explicit new read.
func (s *RoundErrorState) Close() { s.Open = false; s.invalidate() }

// RoundErrorOptions supplies a caller-confirmed native termination and the
// loaded original end slot. The caller canonicalizes duplicate receipts and
// renders exactly once at that slot, outside process folding/grouping containers.
// Slot must equal Ref; false termination/loaded facts produce no card.
type RoundErrorOptions struct {
	Ref, Slot              RoundErrorRef
	Source                 string
	Terminated, SlotLoaded bool
	Summary                string
	Read                   func(RoundErrorRead)
}

var roundErrorWarning = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M10.3 4.5a2 2 0 0 1 3.4 0l8 14A2 2 0 0 1 20 21H4a2 2 0 0 1-1.7-2.5zM12 9v5m0 3v.1"/></svg>`))

// RoundErrorCard builds an independent red disclosure at the caller's original
// ending slot. Set a stable key first. Summary wraps independently of the trigger.
// No error string, tool status, time or current round is used to infer termination.
func RoundErrorCard(c *ui.Context, s *RoundErrorState, o RoundErrorOptions) ui.Element {
	if !o.Terminated || !o.SlotLoaded || !o.Ref.valid() || o.Slot != o.Ref || s.Ref != o.Ref || s.Source != o.Source || o.Source == "" {
		s.Close()
		return ui.Element{}
	}
	t := c.Theme()
	return InfoCard(c).FillWidth().MinWidth(0).Background(t.Danger.Alpha(.10)).Border(1, t.Danger.Alpha(.5)).Children(func() {
		c.Key("round-error-disclosure")
		p := ui.CollapsibleBase(c, &s.Open)
		// Native disclosure keeps its keyboard/focus behavior, with a red face
		// across hover/press/open. Summary is not a fixed-height button child.
		styleButtonFace(c, p.Trigger, ButtonStyle{Variant: Danger, ReduceMotion: true}).FillWidth().MinWidth(0).MinHeight(44).Padding(8, 12).Gap(8).Label("本轮失败 · 原生终止详情").Children(func() {
			ui.Icon(c, roundErrorWarning).Size(20, 20).Shrink(0)
			ui.Text(c, "本轮失败").FontWeight(600).Grow(1).MinWidth(0)
			arrow := "›"
			if s.Open {
				arrow = "⌄"
			}
			ui.Text(c, arrow)
		})
		summary := o.Summary
		if summary == "" {
			summary = "原生已终止本轮，未提供具体原因。"
		}
		ui.Text(c, summary).FillWidth().MinWidth(0).LineHeight(1.5).Selectable()
		if !s.Open && s.Loading {
			s.Close()
		}
		p.Panel(func() {
			ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceControl).Children(func() {
				ui.Text(c, "原生错误详情").FontSize(FontCaption).TextColor(t.TextMuted)
				if s.stale {
					ui.Text(c, "新版待读 · 保留上次已加载详情").FontSize(FontCaption)
				}
				if o.Read != nil && (s.stale || (s.Detail.Coverage != RoundErrorComplete && s.Detail.Coverage != RoundErrorEmpty)) {
					label := "读取详情"
					if s.Detail.Coverage == RoundErrorPartial {
						label = "继续读取"
					}
					if s.Failure != "" {
						label = "重试读取"
					}
					if s.Loading {
						label = "读取中"
					}
					c.Key("round-error-read")
					StyleButton(c, ui.Button(c, label), ButtonStyle{Size: Small, Disabled: s.Loading}).KeepFocus().OnClick(func() {
						if r, ok := s.BeginRead(); ok {
							o.Read(r)
						}
					})
				}
				if s.Failure != "" {
					ui.Text(c, "详情读取失败 · "+s.Failure).TextColor(t.Danger).Selectable()
				}
				d := s.Detail
				switch d.Coverage {
				case RoundErrorMissing:
					ui.Text(c, "尚未取得详情")
					return
				case RoundErrorEmpty:
					ui.Text(c, "已取得 · 无详情")
					return
				}
				if d.Code != "" {
					ui.Text(c, "错误码："+d.Code).Selectable()
				}
				if d.Explanation != "" {
					ui.Text(c, "原生说明："+d.Explanation).LineHeight(1.5).Selectable()
				}
				extent := "完整原文"
				if d.Coverage == RoundErrorPartial {
					extent = "部分原文"
				}
				if d.Range != "" {
					extent += " · " + d.Range
				}
				ui.Text(c, extent).FontSize(FontCaption)
				formatted, err := FormatJSON(d.Raw)
				canFormat := d.JSON && d.Coverage == RoundErrorComplete && err == nil
				if canFormat {
					ui.Checkbox(c, &s.Formatted, "无损JSON格式化").KeepFocus()
				}
				c.Key("round-error-raw")
				ui.Column(c).FillWidth().MinWidth(0).Hidden(s.Formatted && canFormat).Children(func() { RawBlock(c, d.Raw, &s.RawScroll, 160) })
				c.Key("round-error-formatted")
				ui.Column(c).FillWidth().MinWidth(0).Hidden(!s.Formatted || !canFormat).Children(func() { RawBlock(c, formatted, &s.FormattedScroll, 160) })
			})
		})
	})
}
