package gallery

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/go-text/typesetting/segmenter"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/inlineedit"
)

var inlineEditIDs = []string{"inline-edit-selection", "inline-edit-embedded", "inline-edit-stream", "inline-edit-review", "inline-edit-error", "inline-edit-deletion"}

func inlineEditIndex(id string) int { return stringIndex(inlineEditIDs, id) }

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
			PlacementChoice: ui.NewSignal("auto"), ShowDiff: ui.NewSignal(false),
			History: ui.NewSignal(new([]inlineEditStep)),
			Pending: ui.NewSignal((*inlineEditReply)(nil)), Feedback: ui.NewSignal(inlineEditFeedback{}),
		}
	}
	return owners[i]
}

func (d *inlineEditDemo) untouched() bool {
	return d.Text.Peek() == d.Original.Peek() && len(*d.History.Peek()) == 0 && d.Feedback.Peek() == (inlineEditFeedback{})
}

// Seed the sample from a watch or a host action. Selecting and starting a
// request write editor signals, so neither belongs in the view body.
func (d *inlineEditDemo) prepare(language string) {
	if d.prepared && d.Language == language {
		return
	}
	d.Language = language
	if d.untouched() {
		d.reset()
	}
	d.prepared = true
}

type inlineEditStep struct {
	before, after string
}

// Localize receipts when displayed, keeping diagnostic text verbatim.
type inlineEditFeedback struct {
	key, diagnostic string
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
	Feedback        *ui.Signal[inlineEditFeedback]
}

func (d *inlineEditDemo) syncHistory() {
	history := *d.History.Peek()
	if len(history) > 0 && history[len(history)-1].after != d.Text.Peek() {
		d.History.Set(new([]inlineEditStep))
		d.Feedback.Set(inlineEditFeedback{})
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

func (d *inlineEditDemo) undo() {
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
	d.Feedback.Set(inlineEditFeedback{key: "inlineEditUndone"})
}

func (d *inlineEditDemo) placement() inlineedit.BarPlacement {
	switch d.PlacementChoice.Get() {
	case "above":
		return inlineedit.PlacementAbove
	case "below":
		return inlineedit.PlacementBelow
	default:
		return inlineedit.PlacementAuto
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
	d.Feedback.Set(inlineEditFeedback{})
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
	selEnd := utf8.RuneCountInString(first)
	instructionKey := "inlineEditInstruction"
	if d.Index == 5 {
		rest := original[len(first):]
		for strings.HasPrefix(rest, "\n") {
			selEnd++
			rest = rest[1:]
		}
		instructionKey = "inlineEditDeleteInstruction"
	}
	if err := d.Edit.Select(original, inlineedit.Selection{End: selEnd}); err != nil {
		d.Feedback.Set(inlineEditFeedback{diagnostic: err.Error()})
		return
	}
	d.Edit.SetInstruction(galleryText(d.Language, instructionKey))
	if phase == inlineedit.Prompt {
		return
	}
	r, err := d.Edit.Begin()
	if err != nil {
		d.Feedback.Set(inlineEditFeedback{diagnostic: err.Error()})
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
		d.Feedback.Set(inlineEditFeedback{diagnostic: err.Error()})
	}
}

type inlineEditIntent uint8

const (
	inlineIntentShorter inlineEditIntent = iota
	inlineIntentGrammar
	inlineIntentFormal
	inlineIntentDelete
	inlineIntentCustom
)

func normalizeInlineInstruction(instruction string) string {
	trimmed := strings.TrimRight(strings.ToLower(strings.TrimSpace(instruction)), ".。!！")
	return strings.Join(strings.Fields(trimmed), " ")
}

func isWholeDeletionInstruction(norm string) bool {
	if norm == "" {
		return false
	}
	if norm == normalizeInlineInstruction(galleryText("en", "inlineEditDeleteInstruction")) ||
		norm == normalizeInlineInstruction(galleryText("zh-Hans", "inlineEditDeleteInstruction")) {
		return true
	}
	switch norm {
	case "delete",
		"delete this",
		"delete it",
		"delete all",
		"delete selection",
		"delete the selection",
		"delete selected text",
		"delete the selected text",
		"delete this text",
		"delete paragraph",
		"delete this paragraph",
		"delete the paragraph",
		"delete the opening paragraph",
		"remove",
		"remove this",
		"remove it",
		"remove all",
		"remove selection",
		"remove the selection",
		"remove selected text",
		"remove the selected text",
		"remove this text",
		"remove paragraph",
		"remove this paragraph",
		"remove the paragraph",
		"remove the opening paragraph",
		"删除",
		"删掉",
		"删除这段",
		"删除这一段",
		"删除这段文字",
		"删除开头这一段",
		"删除所选",
		"删除所选内容",
		"删除选中",
		"删除选中内容",
		"删除全部",
		"删掉这段",
		"删掉这一段",
		"删掉这段文字",
		"删掉所选",
		"删掉所选内容",
		"整段删除",
		"删除整段":
		return true
	default:
		return false
	}
}

func classifyInlineInstruction(instruction string) inlineEditIntent {
	low := strings.ToLower(strings.TrimSpace(instruction))
	switch {
	case low == "":
		return inlineIntentShorter
	case isWholeDeletionInstruction(normalizeInlineInstruction(instruction)):
		return inlineIntentDelete
	case strings.Contains(low, "grammar") || strings.Contains(low, "spelling") || strings.Contains(low, "typo") || strings.Contains(low, "proofread") ||
		strings.Contains(low, "语法") || strings.Contains(low, "错别字") || strings.Contains(low, "校对"):
		return inlineIntentGrammar
	case strings.Contains(low, "formal") || strings.Contains(low, "professional") || strings.Contains(low, "正式") || strings.Contains(low, "书面"):
		return inlineIntentFormal
	case strings.Contains(low, "short") || strings.Contains(low, "concise") || strings.Contains(low, "brief") || strings.Contains(low, "condense") ||
		strings.Contains(low, "精简") || strings.Contains(low, "简短") || strings.Contains(low, "缩短"):
		return inlineIntentShorter
	default:
		return inlineIntentCustom
	}
}

func (d *inlineEditDemo) request(r inlineedit.Request) {
	first := strings.SplitN(galleryText(d.Language, "inlineEditDocument"), "\n", 2)[0]
	intent := classifyInlineInstruction(r.Instruction)
	next := r.Text
	if intent == inlineIntentDelete {
		next = ""
	} else if r.Text == first {
		switch intent {
		case inlineIntentGrammar:
			next = galleryText(d.Language, "inlineEditResultGrammar")
			if r.Attempt%2 == 1 {
				next = galleryText(d.Language, "inlineEditAlternativeGrammar")
			}
		case inlineIntentFormal:
			next = galleryText(d.Language, "inlineEditResultFormal")
			if r.Attempt%2 == 1 {
				next = galleryText(d.Language, "inlineEditAlternativeFormal")
			}
		case inlineIntentCustom:
			next = fallbackInlineRewrite(d.Language, r.Text, intent, r.Attempt)
		default:
			next = galleryText(d.Language, "inlineEditResult")
			if r.Attempt%2 == 1 {
				next = galleryText(d.Language, "inlineEditAlternative")
			}
		}
	} else {
		switch intent {
		case inlineIntentGrammar:
			next = strings.NewReplacer(
				"really excited", "excited",
				"will gradually become", "will become",
				"非常高兴地宣布，", "非常高兴地宣布：",
				"为了能够", "为了",
			).Replace(next)
		case inlineIntentFormal:
			next = strings.NewReplacer(
				"really excited to announce", "pleased to announce",
				"in order to", "to ensure",
				"Please send your suggestions", "Kindly submit your feedback",
				"非常高兴地宣布", "谨此通知",
				"为了能够", "为确保",
				"如有建议，请联系", "若有建议，请反馈至",
			).Replace(next)
		case inlineIntentShorter:
			next = strings.NewReplacer(
				galleryText(d.Language, "inlineEditShorten1From"), galleryText(d.Language, "inlineEditShorten1To"),
				galleryText(d.Language, "inlineEditShorten2From"), galleryText(d.Language, "inlineEditShorten2To"),
			).Replace(next)
		}
		if next == r.Text && len(r.Text) <= 4000 {
			next = fallbackInlineRewrite(d.Language, r.Text, intent, r.Attempt)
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

func fallbackInlineRewrite(language, text string, intent inlineEditIntent, attempt int) string {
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
	if intent != inlineIntentShorter {
		key := "inlineEditFallbackCustom"
		switch intent {
		case inlineIntentGrammar:
			key = "inlineEditFallbackGrammar"
		case inlineIntentFormal:
			key = "inlineEditFallbackFormal"
		}
		return galleryText(targetLocale, key, map[string]any{"text": trimmed})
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
	gate := overlay.TrackAvailability(stage, nil, nil)
	ui.Watch(func() *inlineEditReply {
		p := d.Pending.Get()
		if p == nil || !stageVisible(gate.Get()) || d.Edit.Phase() != inlineedit.Generating {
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
			if p != d.Pending.Peek() || !stageVisible(gate.Peek()) || d.Edit.Phase() != inlineedit.Generating {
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
	reentering := !preview && d.prepared
	ui.Watch(c.Locale, func(lang, _ string) {
		if lang == "" {
			lang = d.Language
		}
		if reentering {
			reentering = false
			if d.Edit.Phase() == inlineedit.Idle && d.initialPhase() != inlineedit.Idle && d.untouched() {
				d.Language = lang
				d.reset()
				return
			}
		}
		d.prepare(lang)
	})
	msg := func(key string) func() string { return func() string { return galleryText(c.Locale(), key) } }
	options := inlineedit.Options{
		Description: msg("inlineEditBody"),
		Embedded:    d.Embedded,
		ReadOnly:    prop.Flag(preview),
		OnRequest:   d.request,
		OnCancel: func(r inlineedit.Request) {
			if p := d.Pending.Peek(); p != nil && p.Request.ID == r.ID {
				d.Pending.Set(nil)
			}
		},
		OnAccept: func(change inlineedit.Change) {
			if d.Text.Peek() != change.Before {
				return
			}
			if change.Before == change.After {
				d.Feedback.Set(inlineEditFeedback{key: "inlineEditNoChange"})
				return
			}
			d.History.Set(new(append(*d.History.Peek(), inlineEditStep{before: change.Before, after: change.After})))
			d.Text.Set(change.After)
			d.Feedback.Set(inlineEditFeedback{key: "inlineEditAccepted"})
		},
	}
	if preview {
		ui.ScrollView().Key("excerpt").Style(style.Width(style.Fill), style.MaxHeight(145)).Children(func() { inlineedit.View(&d.Edit, d.Text.Get, options) })
		ui.Text(msg("inlineEditExcerpt")).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
		return
	}
	ui.Watch(d.Edit.Phase, func(phase, _ inlineedit.Phase) {
		if phase != inlineedit.Idle {
			d.Feedback.Set(inlineEditFeedback{})
		}
	})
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
			status := ui.NewMemo(func() string {
				receipt := d.Feedback.Get()
				switch {
				case receipt.key != "":
					return galleryText(c.Locale(), receipt.key)
				case receipt.diagnostic != "":
					return receipt.diagnostic
				case d.ShowDiff.Get():
					return galleryText(c.Locale(), "inlineEditComparing")
				case d.Edit.Phase() == inlineedit.Review:
					return galleryText(c.Locale(), "inlineEditReviewing")
				default:
					return ""
				}
			})
			ui.Show(func() bool { return status.Get() != "" }, func() {
				ui.Text(status).Role(ui.RoleStatus).Style(paintutil.MutedCaption(theme.TokensOf()))
			})
			ui.Row().Key("header-actions").Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				button.Button(msg("inlineEditUndo"), button.Options{
					Style: button.Style{Size: button.Compact, Variant: button.Quiet},
				}).Disabled(func() bool { return len(*d.History.Get()) == 0 }).OnClick(d.undo)
				ui.DynamicOn(func() button.Variant {
					if d.ShowDiff.Get() {
						return button.Neutral
					}
					return button.Quiet
				}, func(v button.Variant) {
					label := "inlineEditCompareOriginal"
					if v == button.Neutral {
						label = "inlineEditReturn"
					}
					button.Button(msg(label), button.Options{
						Style: button.Style{Size: button.Compact, Variant: v},
					}).Disabled(func() bool { return tooLarge() || (d.Text.Get() == d.Original.Get() && !d.ShowDiff.Get()) }).OnClick(func() {
						d.Feedback.Set(inlineEditFeedback{})
						d.ShowDiff.Set(!d.ShowDiff.Peek())
					})
				})
			})
		})
		ui.Show(d.ShowDiff, func() {
			cmp := ui.NewMemo(func() *textdiff.Comparison { v, _ := d.originalDiff(); return v })
			ui.Show(func() bool { return cmp.Get() != nil }, func() {
				textdiff.View(cmp.Get, textdiff.Options{FontSize: 16, LineHeight: 1.7})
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
			mount.KeyedInt(func() int { return int(d.placement()) }, func(placement int) {
				o := options
				o.Placement = inlineedit.BarPlacement(placement)
				inlineedit.View(&d.Edit, d.Text.Get, o)
			})
		})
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
								{ID: "auto", Label: galleryText(c.Locale(), "inlineEditPlacementAuto")},
								{ID: "below", Label: galleryText(c.Locale(), "inlineEditPlacementBelow")},
								{ID: "above", Label: galleryText(c.Locale(), "inlineEditPlacementAbove")},
							}
						}, segmented.Options{Label: func() string { return galleryText(c.Locale(), "inlineEditPlacement") }, Size: button.Small})
					})
				}
				ui.Column().Key("source-setting").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
					ui.Text(func() string { return galleryText(c.Locale(), "inlineEditSource") }).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
					textarea.TextArea(d.Text, textarea.Options{Label: func() string { return galleryText(c.Locale(), "inlineEditSource") }, MinLines: 3, MaxLines: 8}).OnChange(func() { d.Feedback.Set(inlineEditFeedback{}) })
				})
				button.Button(func() string { return galleryText(c.Locale(), "inlineEditReset") }, button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}).OnClick(d.reset)
			},
		}},
		Code: compiledExample(fmt.Sprintf("AIInlineEdit-%02d", i+1)),
	}
}

func inlineEditCatalogEntry(i int) CatalogEntry {
	id := inlineEditIDs[i]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 442 + i, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "AI 组件", NavigationModule: "AI 行内编辑", Category: "阅读与媒体", Topic: "inline-edit", Guide: "inline-edit", sourceFile: "inlineedit.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.inlineEditSections(i) }}
}
