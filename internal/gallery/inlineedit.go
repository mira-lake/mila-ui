package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/go-text/typesetting/segmenter"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/inlineedit"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var inlineEditIDs = []string{"inline-edit-selection", "inline-edit-embedded", "inline-edit-stream", "inline-edit-review", "inline-edit-error", "inline-edit-deletion"}

func inlineEditIndex(id string) int { return slices.Index(inlineEditIDs, id) }

type inlineEditFamily struct{ Forms, Previews, Modules [6]*inlineEditDemo }

func (f *inlineEditFamily) owner(i int, preview, module bool, language string) *inlineEditDemo {
	owners := &f.Forms
	if preview {
		owners = &f.Previews
	}
	if module {
		owners = &f.Modules
	}
	if owners[i] == nil {
		document := galleryText(language, "inlineEditDocument")
		owners[i] = &inlineEditDemo{
			Index: i, Language: language, Embedded: i == 1 || module,
			Text: ui.NewSignal(document), Original: ui.NewSignal(document),
			PlacementChoice: ui.NewSignal("below"), ShowDiff: ui.NewSignal(false),
			History: ui.NewSignal(new([]inlineEditStep)),
			Pending: ui.NewSignal((*inlineEditReply)(nil)), Feedback: ui.NewSignal(""),
		}
	}
	return owners[i]
}

// Seed the sample from a watch or a host action. Selecting and starting a
// request write editor signals, so neither belongs in the view body.
func (d *inlineEditDemo) prepare(language string) {
	if d.prepared && d.Language == language {
		return
	}
	d.Language = language
	if d.Text.Peek() == d.Original.Peek() && len(*d.History.Peek()) == 0 && d.Feedback.Peek() == "" {
		d.reset()
	}
	d.prepared = true
}

type inlineEditStep struct {
	before, after string
}

type inlineEditDemo struct {
	Edit            inlineedit.State
	Text, Original  *ui.Signal[string]
	prepared        bool
	History         *ui.Signal[*[]inlineEditStep]
	ShowDiff        *ui.Signal[bool]
	diffFrom        string
	diffTo          string
	diffCached      *textdiff.Comparison
	diffErr         error
	Index           int
	Language        string
	Embedded        bool
	PlacementChoice *ui.Signal[string]
	Pending         *ui.Signal[*inlineEditReply]
	Feedback        *ui.Signal[string]
	code            exampleCodeCache
}

func (d *inlineEditDemo) syncHistory() {
	history := *d.History.Peek()
	if len(history) > 0 && history[len(history)-1].after != d.Text.Peek() {
		d.History.Set(new([]inlineEditStep))
	}
}

func (d *inlineEditDemo) originalDiff() (*textdiff.Comparison, error) {
	original, text := d.Original.Get(), d.Text.Get()
	if (d.diffCached != nil || d.diffErr != nil) && d.diffFrom == original && d.diffTo == text {
		return d.diffCached, d.diffErr
	}
	cmp, err := textdiff.Compare(original, text, textdiff.Words)
	d.diffFrom, d.diffTo, d.diffCached, d.diffErr = original, text, cmp, err
	return cmp, err
}

func (d *inlineEditDemo) undo(locale string) {
	d.syncHistory()
	history := *d.History.Peek()
	if len(history) == 0 {
		return
	}
	last := len(history) - 1
	before := history[last].before
	history[last] = inlineEditStep{}
	if last == 0 {
		d.History.Set(new([]inlineEditStep))
	} else {
		d.History.Set(new(history[:last]))
	}
	d.Edit.Discard()
	d.Pending.Set(nil)
	d.Text.Set(before)
	if before == d.Original.Peek() {
		d.ShowDiff.Set(false)
	}
	d.Feedback.Set(galleryText(locale, "inlineEditUndone"))
}

func (d *inlineEditDemo) placement() inlineedit.BarPlacement {
	switch d.PlacementChoice.Get() {
	case "above":
		return inlineedit.PlacementAbove
	case "auto":
		return inlineedit.PlacementAuto
	default:
		return inlineedit.PlacementBelow
	}
}

type inlineEditReply struct {
	Request inlineedit.Request
	Frames  []*textdiff.Comparison
	Step    int
	Due     time.Time
	Clock   stageClock
}

// Exports can request a snippet before the editor has ever been mounted.
func (d *inlineEditDemo) initialPhase() inlineedit.Phase {
	switch d.Index {
	case 0:
		return inlineedit.Idle
	case 1:
		return inlineedit.Prompt
	case 2:
		return inlineedit.Generating
	case 4:
		return inlineedit.Failed
	default:
		return inlineedit.Review
	}
}

func (d *inlineEditDemo) reset() {
	d.Edit.Discard()
	d.prepared = true
	d.Pending.Set(nil)
	d.Feedback.Set("")
	original := galleryText(d.Language, "inlineEditDocument")
	d.Original.Set(original)
	d.Text.Set(original)
	d.History.Set(new([]inlineEditStep))
	d.ShowDiff.Set(false)
	d.diffFrom, d.diffTo, d.diffCached, d.diffErr = "", "", nil, nil
	phase := d.initialPhase()
	if phase == inlineedit.Idle {
		return
	}
	first := strings.SplitN(original, "\n", 2)[0]
	if err := d.Edit.Select(original, inlineedit.Selection{End: utf8.RuneCountInString(first)}); err != nil {
		d.Feedback.Set(err.Error())
		return
	}
	d.Edit.SetInstruction(galleryText(d.Language, "inlineEditInstruction"))
	if phase == inlineedit.Prompt {
		return
	}
	r, err := d.Edit.Begin()
	if err != nil {
		d.Feedback.Set(err.Error())
		return
	}
	if phase == inlineedit.Generating {
		d.request(r)
		return
	}
	if phase == inlineedit.Failed {
		d.Edit.Fail(r, galleryText(d.Language, "inlineEditDemoError"))
		return
	}
	next := galleryText(d.Language, "inlineEditResult")
	if d.Index == 5 {
		next = ""
	}
	comparison, err := textdiff.Compare(r.Text, next, textdiff.Words)
	if err == nil {
		err = d.Edit.Resolve(r, comparison)
	}
	if err != nil {
		d.Feedback.Set(err.Error())
	}
}

func (d *inlineEditDemo) request(r inlineedit.Request) {
	first := strings.SplitN(galleryText(d.Language, "inlineEditDocument"), "\n", 2)[0]
	next := r.Text
	if r.Text == first {
		next = galleryText(d.Language, "inlineEditResult")
		if r.Attempt%2 == 1 {
			next = galleryText(d.Language, "inlineEditAlternative")
		}
	} else {
		next = strings.NewReplacer(
			galleryText(d.Language, "inlineEditShorten1From"), galleryText(d.Language, "inlineEditShorten1To"),
			galleryText(d.Language, "inlineEditShorten2From"), galleryText(d.Language, "inlineEditShorten2To"),
		).Replace(next)
		if next == r.Text && len(r.Text) <= 4000 {
			next = fallbackInlineRewrite(d.Language, r.Text, r.Attempt)
		}
	}
	// Prepare this small fixture in the request action. Timed rendering only
	// publishes prepared snapshots, never recomputes comparisons.
	var seg segmenter.Segmenter
	seg.InitWithString(next)
	it := seg.GraphemeIterator()
	var frames []*textdiff.Comparison
	end, last := 0, 0
	for it.Next() {
		g := it.Grapheme()
		end = g.OffsetInBytes + g.LengthInBytes
		firstRune := g.Text[0]
		boundary := unicode.IsSpace(firstRune) || unicode.IsPunct(firstRune) || unicode.In(firstRune, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
		// Long caller-edited documents get one final sample, not a retained
		// comparison for every word. Short fixtures use at most 21 updates.
		if len(next) <= 4000 && end-last >= max(1, (len(next)+19)/20) && boundary {
			comparison, err := textdiff.Compare(r.Text, next[:end], textdiff.Words)
			if err != nil {
				d.Edit.Fail(r, "")
				return
			}
			frames = append(frames, comparison)
			last = end
		}
	}
	if last != len(next) || len(frames) == 0 {
		comparison, err := textdiff.Compare(r.Text, next, textdiff.Words)
		if err != nil {
			d.Edit.Fail(r, "")
			return
		}
		frames = append(frames, comparison)
	}
	d.Pending.Set(&inlineEditReply{Request: r, Frames: frames})
}

func fallbackInlineRewrite(language, text string, attempt int) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return text
	}
	hasCJK := false
	for _, r := range trimmed {
		if unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) {
			hasCJK = true
			break
		}
	}
	targetLocale := language
	if hasCJK && !strings.HasPrefix(targetLocale, "zh") {
		targetLocale = "zh-Hans"
	}
	if strings.HasPrefix(targetLocale, "zh") || hasCJK {
		runes := []rune(trimmed)
		excerpt := trimmed
		if len(runes) > 10 {
			excerpt = strings.TrimRight(string(runes[:8]), "，。、；：！？,.;:!? ") + "…"
		}
		key := "inlineEditFallbackSuffix"
		if attempt%2 == 1 {
			key = "inlineEditFallbackPrefix"
		}
		return galleryText(targetLocale, key, map[string]any{"text": excerpt})
	}
	words := strings.Fields(trimmed)
	excerpt := trimmed
	if len(words) > 4 {
		excerpt = strings.TrimRight(strings.Join(words[:4], " "), ",.;:!?") + "…"
	}
	key := "inlineEditFallbackSuffix"
	if attempt%2 == 1 {
		key = "inlineEditFallbackPrefix"
	}
	return galleryText(targetLocale, key, map[string]any{"text": excerpt})
}

func (d *inlineEditDemo) mountStream(stage ui.Element) {
	c := ui.Current()
	visible, hidden := stage.InView(ui.InViewOptions{}), c.WindowHidden()
	ui.Watch(func() *inlineEditReply {
		p := d.Pending.Get()
		if p == nil || hidden.Get() || !visible.Get() || d.Edit.Phase() != inlineedit.Generating {
			return nil
		}
		return p
	}, func(p, _ *inlineEditReply) {
		if p == nil {
			return
		}
		now := p.Clock.now(c.Now(), true)
		if p.Due.IsZero() {
			p.Due = now.Add(300 * time.Millisecond)
		}
		var cancel func()
		var publish func()
		publish = func() {
			if p != d.Pending.Peek() || hidden.Peek() || !visible.Peek() || d.Edit.Phase() != inlineedit.Generating {
				return
			}
			comparison := p.Frames[p.Step]
			p.Step++
			final := p.Step == len(p.Frames)
			var err error
			if final {
				err = d.Edit.Resolve(p.Request, comparison)
			} else {
				err = d.Edit.Preview(p.Request, comparison)
			}
			if p != d.Pending.Peek() {
				return
			}
			if err != nil || final {
				d.Pending.Set(nil)
				return
			}
			p.Due = p.Clock.now(c.Now(), true).Add(90 * time.Millisecond)
			cancel = c.After(90*time.Millisecond, publish)
		}
		cancel = c.After(max(0, p.Due.Sub(now)), publish)
		ui.OnCleanup(func() {
			cancel()
			p.Clock.now(c.Now(), false)
		})
	})
}

func renderInlineEdit(d *inlineEditDemo, preview bool) {
	c := ui.Current()
	ui.Watch(c.Locale, func(lang, _ string) {
		if lang == "" {
			lang = d.Language
		}
		d.prepare(lang)
	})
	msg := func(key string) func() string { return func() string { return galleryText(c.Locale(), key) } }
	options := inlineedit.Options{
		TextFunc:        d.Text.Get,
		DescriptionFunc: msg("inlineEditBody"),
		Embedded:        d.Embedded,
		ReadOnly:        preview,
		OnRequest:       d.request,
		OnCancel: func(r inlineedit.Request) {
			if p := d.Pending.Peek(); p != nil && p.Request.ID == r.ID {
				d.Pending.Set(nil)
			}
		},
		OnAccept: func(change inlineedit.Change) {
			if d.Text.Peek() != change.Before {
				return
			}
			if change.Before != change.After {
				d.History.Set(new(append(*d.History.Peek(), inlineEditStep{before: change.Before, after: change.After})))
			}
			d.Text.Set(change.After)
			d.Feedback.Set(galleryText(c.Locale(), "inlineEditAccepted"))
		},
	}
	if preview {
		ui.ScrollView().Key("excerpt").Style(style.Width(style.Fill), style.MaxHeight(145)).Children(func() { inlineedit.View(&d.Edit, options) })
		ui.Text(msg("inlineEditExcerpt")).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
		return
	}
	tooLarge := func() bool { return len(d.Original.Get()) > 256<<10 || len(d.Text.Get()) > 256<<10 }
	ui.Watch(d.Text.Get, func(_, _ string) {
		d.syncHistory()
		if tooLarge() {
			d.ShowDiff.Set(false)
		}
	})
	size := c.Size()
	stage := ui.Column().Style(style.Width(style.Fill), style.MaxWidth(760), style.MinHeight(340),
		style.Padding(func() float32 {
			if size.Get().Width < 600 {
				return 12
			}
			return 20
		}), style.Gap(16),
		style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Radius(16))
	d.mountStream(stage)
	stage.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Gap(8)).Children(func() {
			ui.Text(msg("inlineEditTitle")).Style(style.FontSize(18), style.FontWeight(600), style.Grow(1))
			ui.Row().Key("header-actions").Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				button.Button(msg("inlineEditUndo"), button.Options{
					Style: button.Style{Size: button.Small, Variant: button.Quiet},
					Icon:  icons.Undo2,
				}).Disabled(func() bool { return len(*d.History.Get()) == 0 }).OnClick(func() { d.undo(c.Locale()) })
				ui.DynamicOn(func() button.Variant {
					if d.ShowDiff.Get() {
						return button.Neutral
					}
					return button.Quiet
				}, func(v button.Variant) {
					button.Button(msg("inlineEditCompareOriginal"), button.Options{
						Style: button.Style{Size: button.Small, Variant: v},
						Icon:  icons.Diff,
					}).Disabled(func() bool { return tooLarge() || (d.Text.Get() == d.Original.Get() && !d.ShowDiff.Get()) }).OnClick(toggleFlag(d.ShowDiff))
				})
			})
		})
		ui.Show(d.ShowDiff, func() {
			cmp := ui.NewMemo(func() *textdiff.Comparison { v, _ := d.originalDiff(); return v })
			ui.Show(func() bool { return cmp.Get() != nil }, func() {
				textdiff.View(nil, textdiff.Options{ComparisonReader: cmp, FontSize: 16, LineHeight: 1.7})
			}, func() {
				ui.Text(func() string {
					_, err := d.originalDiff()
					if err != nil {
						return err.Error()
					}
					return ""
				}).Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted))
			})
		}, func() {
			// Placement changes the floating anchor. Keep the host source field and
			// document state outside this branch.
			mount.Keyed(d.placement, func(placement inlineedit.BarPlacement) {
				o := options
				o.Placement = placement
				inlineedit.View(&d.Edit, o)
			})
		})
	})
}

type inlineEditCodeKey struct {
	Embedded, HasProposal bool
	Phase                 inlineedit.Phase
	Placement             inlineedit.BarPlacement
}

func inlineEditUsage(d *inlineEditDemo) string {
	key := inlineEditCodeKey{Embedded: d.Embedded, Phase: d.Edit.Phase(), HasProposal: d.Edit.Proposal() != nil, Placement: d.placement()}
	if !d.prepared && key.Phase == inlineedit.Idle && d.Text.Get() == d.Original.Get() {
		key.Phase = d.initialPhase()
		key.HasProposal = key.Phase == inlineedit.Review
	}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		setup := "// Retain with the original document/window, outside View.\nvar edit inlineedit.State\n// document is a *ui.Signal[string]. The host supplies selectedRange and instruction.\n"
		if key.Phase != inlineedit.Idle {
			setup += "if err := edit.Select(document.Peek(), selectedRange); err != nil { return err }\nedit.SetInstruction(instruction)\n"
			if key.Phase != inlineedit.Prompt || key.HasProposal {
				setup += "request, err := edit.Begin()\nif err != nil { return err }\n"
				if key.HasProposal {
					setup += "comparison, err := textdiff.Compare(request.Text, completedText, textdiff.Words)\nif err != nil { return err }\nif err := edit.Resolve(request, comparison); err != nil { return err }\n"
					if key.Phase == inlineedit.Generating || key.Phase == inlineedit.Failed {
						setup += "request, err = edit.Begin()\nif err != nil { return err }\n"
					} else if key.Phase == inlineedit.Prompt {
						setup += "edit.EditInstruction()\n"
					}
				}
				if key.Phase == inlineedit.Generating {
					setup += "requestRewrite(request)\n"
				} else if key.Phase == inlineedit.Failed {
					setup += "edit.Fail(request, providerError)\n"
				}
			}
		}
		placementLine := ""
		if !key.Embedded {
			switch key.Placement {
			case inlineedit.PlacementAbove:
				placementLine = " Placement: inlineedit.PlacementAbove,"
			case inlineedit.PlacementAuto:
				placementLine = " Placement: inlineedit.PlacementAuto,"
			}
		}
		return setup + fmt.Sprintf(`// In View:
inlineedit.View(&edit, inlineedit.Options{
    TextFunc: document.Get, Embedded: %t,%s
    OnRequest: requestRewrite, // Host schedules the model or stream.
    OnCancel: cancelRewrite,   // Host cancels this exact Request.
    OnAccept: func(change inlineedit.Change) {
        if document.Peek() == change.Before { document.Set(change.After) }
    },
})
// Prepare textdiff.Compare(request.Text, result, textdiff.Words) outside View.
// Publish edit.Preview / Resolve / Fail on the original window via Window.Update.`, d.Embedded, placementLine)
	})
}

func (s *State) inlineEditSections(i int) documentDetail {
	d := s.InlineEdits.owner(i, false, s.Browser.ModuleStageOnly, s.locale)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: galleryText(s.locale, "inlineEditUsage"),
			Preview: func(_ float32) {
				renderInlineEdit(d, false)
			},
			Settings: func() {
				c := ui.Current()
				if !d.Embedded {
					ui.Column().Key("placement-setting").Style(style.Gap(6)).Children(func() {
						ui.Text(func() string { return galleryText(c.Locale(), "inlineEditPlacement") }).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
						segmented.Segmented(d.PlacementChoice, func() []segmented.SegmentOption {
							return []segmented.SegmentOption{
								{ID: "below", Label: galleryText(c.Locale(), "inlineEditPlacementBelow")},
								{ID: "above", Label: galleryText(c.Locale(), "inlineEditPlacementAbove")},
								{ID: "auto", Label: galleryText(c.Locale(), "inlineEditPlacementAuto")},
							}
						}, segmented.Options{LabelFunc: func() string { return galleryText(c.Locale(), "inlineEditPlacement") }, Size: button.Small})
					})
				}
				ui.Column().Key("source-setting").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
					ui.Text(func() string { return galleryText(c.Locale(), "inlineEditSource") }).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
					textarea.TextArea(d.Text, textarea.Options{LabelFunc: func() string { return galleryText(c.Locale(), "inlineEditSource") }, MinLines: 3, MaxLines: 8})
				})
				button.Button(func() string { return galleryText(c.Locale(), "inlineEditReset") }, button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}).OnClick(d.reset)
			},
			Feedback: func() {
				ui.Show(textDiffers(d.Feedback, ""), func() { ui.Text(d.Feedback).Role(ui.RoleStatus) })
			},
		}},
		BuildCode: func() string { return inlineEditUsage(d) },
	}
}

func inlineEditCatalogEntry(i int) CatalogEntry {
	id := inlineEditIDs[i]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 442 + i, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "AI 组件", NavigationModule: "AI 行内编辑", Category: "阅读与媒体", Topic: "inline-edit", Guide: "inline-edit", sourceFile: "inlineedit.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, size demoSize) {
		s.renderDocumentDetail(s.inlineEditSections(i), size.ContentWidth)
	}, sections: func(s *State) documentDetail { return s.inlineEditSections(i) }}
}
