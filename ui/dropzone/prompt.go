package dropzone

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

type promptText struct{ heading, description, drop, note string }

func computePromptLabels(
	locale, label, desc, dropCopy, noteCopy, accept string,
	singleFile bool,
	maxFiles int,
	hasUpload bool,
) promptText {
	if label == "" {
		label = i18n.TextFor(locale, "dropzoneLabel", nil)
	}
	if desc == "" {
		desc = i18n.TextFor(locale, "dropzoneDescription", nil)
	}
	if dropCopy == "" {
		switch {
		case hasUpload:
			dropCopy = i18n.TextFor(locale, "dropzoneDropUpload", nil)
		case singleFile:
			dropCopy = i18n.TextFor(locale, "dropzoneDropSingle", nil)
		default:
			dropCopy = i18n.TextFor(locale, "dropzoneDropMultiple", nil)
		}
	}
	if noteCopy == "" {
		switch {
		case accept != "":
			noteCopy = i18n.TextFor(locale, "dropzoneAccepted", map[string]any{"accept": accept})
		case maxFiles == 1:
			noteCopy = i18n.TextFor(locale, "dropzoneUpToSingle", nil)
		default:
			noteCopy = i18n.TextFor(locale, "dropzoneUpToCount", map[string]any{"count": maxFiles})
		}
	}
	return promptText{heading: label, description: desc, drop: dropCopy, note: noteCopy}
}

var (
	promptTriggerBase    s.Attr
	promptHeadingBase    s.Attr
	promptDescWrapBase   s.Attr
	promptDescTextBase   s.Attr
	promptNoteSlotBase   s.Attr
	promptNoteInnerBase  s.Attr
	promptNoteSpacerBase s.Attr
	promptNoteTextBase   s.Attr
)

func initPromptStyles() {
	promptTriggerBase = s.Of(
		s.Direction(s.Vertical),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Transparent),
		s.PaddingLeft(20),
		s.PaddingRight(20),
	)
	promptHeadingBase = s.Of(
		s.FontWeight(500),
		s.TextAlign(s.Center),
		s.MaxWidth(s.Percent(100)),
		s.SingleLine(true),
		s.Ellipsis("\u2026"),
	)
	promptDescWrapBase = s.Of(
		s.Padding(6, 0, 0, 0),
		s.Align(s.Center),
		s.MaxWidth(s.Percent(100)),
	)
	promptDescTextBase = s.Of(
		s.LineHeight(1.45),
		s.TextAlign(s.Center),
	)
	promptNoteSlotBase = s.Of(
		s.Align(s.Center),
		s.MaxWidth(s.Percent(100)),
		s.Overflow(s.Clip),
	)
	promptNoteInnerBase = s.Of(
		s.Align(s.Center),
		s.MaxWidth(s.Percent(100)),
		s.NoShrink(true),
	)
	promptNoteSpacerBase = s.Of(s.Height(6))
	promptNoteTextBase = s.Of(
		s.LineHeight(1.35),
		s.TextAlign(s.Center),
		s.SingleLine(true),
		s.Ellipsis("\u2026"),
	)
}

func (v *dropzoneView) mountPrompt(zoneRadius *ui.Animated) {
	rowsInside := ui.NewMemo(func() bool {
		return v.inside && v.itemCount.Get() > 0
	})

	padTopTarget := func() float32 {
		if v.compact.Get() {
			return 16
		}
		return 26
	}
	padBotTarget := func() float32 {
		ri := rowsInside.Get()
		if v.compact.Get() {
			if ri {
				return 10
			}
			return 16
		}
		if ri {
			return 24
		}
		return 34
	}

	initTop := ui.Untrack(padTopTarget)
	initBot := ui.Untrack(padBotTarget)
	padTop := newTrackedAnimated(initTop, smoothSpring, padTopTarget, v.effReduced.Get)
	padBot := newTrackedAnimated(initBot, smoothSpring, padBotTarget, v.effReduced.Get)

	// The entire prompt is the activation and file drop surface.
	btn := ui.ButtonBase().BaseStyle(promptTriggerBase).DimDisabled(false)
	v.triggerSlot.Bind(btn)

	paintutil.BindFocusRing(btn, v.tokReader, nil)

	btn.Style(
		s.Radius(func() float32 { return zoneRadius.Get() }),
		s.PaddingTop(func() float32 { return padTop.Get() }),
		s.PaddingBottom(func() float32 { return padBot.Get() }),
		s.Cursor(func() s.CursorShape {
			dis := v.effDisabled.Get()
			drag := v.dragging.Get()
			if dis {
				return s.CursorDefault
			}
			if drag {
				return s.CursorCopy
			}
			if v.options.OnPickFiles == nil {
				return s.CursorDefault
			}
			return s.CursorPointer
		}),
		s.Disabled(s.Cursor(s.CursorDefault)),
	)

	headingText := ui.NewMemo(func() string {
		p := v.promptMemo.Get()
		if v.dragging.Get() {
			return p.drop
		}
		return p.heading
	})
	btn.Label(headingText)

	if v.options.OnPickFiles != nil {
		btn.OnHover(func(over bool) {
			v.promptHovered.Set(over && v.availableNow())
		})
	}
	blocked := mount.GuardTargetRelease(btn, func() func() bool {
		seq := v.unavailableSeq
		return func() bool { return seq == v.unavailableSeq }
	})
	btn.OnClick(func() {
		if !blocked() {
			v.activatePicker()
		}
	})

	var descElem, noteElem ui.Element
	btn.Children(func() {
		v.mountPromptIllustration()

		ui.Text(headingText).Style(
			promptHeadingBase,
			s.Dynamic(func() s.Attr {
				tok := v.tokReader.Get()
				ink := tok.Text.Primary
				if v.effDisabled.Get() {
					ink = tok.Disabled.Text
				}
				return s.Of(
					s.FontSize(tok.Typography.Body),
					s.TextColor(ink),
					s.Disabled(s.TextColor(tok.Disabled.Text)),
				)
			}),
		)

		ui.Column().BaseStyle(promptDescWrapBase).Children(func() {
			descElem = ui.Text(func() string { return v.promptMemo.Get().description }).Style(
				promptDescTextBase,
				s.Dynamic(func() s.Attr {
					tok := v.tokReader.Get()
					ink := tok.Text.Secondary
					if v.effDisabled.Get() {
						ink = tok.Disabled.Text
					}
					return s.Of(
						s.FontSize(tok.Typography.Body),
						s.TextColor(ink),
						s.Disabled(s.TextColor(tok.Disabled.Text)),
					)
				}),
			)
		})

		noteTarget := func() float32 {
			if v.compact.Get() {
				return 0
			}
			return 1
		}
		initNote := ui.Untrack(noteTarget)
		noteOpen := newTrackedAnimated(initNote, smoothSpring, noteTarget, v.effReduced.Get)
		noteVisible := ui.NewSignal(initNote > 0.01).OwnedWrite()
		readers.WatchUint64(func() uint64 {
			var bits uint64
			if v.compact.Get() {
				bits |= 1
			}
			if noteOpen.Settled() {
				bits |= 2
			}
			return bits
		}, func(bits, _ uint64) {
			if bits&1 == 0 {
				noteVisible.Set(true)
			} else if bits&2 != 0 {
				noteVisible.Set(false)
			}
		})

		var noteInner ui.Element
		noteSlot := ui.Column().BaseStyle(promptNoteSlotBase).
			Hidden(func() bool { return !noteVisible.Get() }).
			AccessHidden(v.compact)
		noteSlot.Children(func() {
			noteInner = ui.Column().BaseStyle(promptNoteInnerBase).Style(
				s.MinHeight(func() float32 {
					line := math.Ceil(float64(v.tokReader.Get().Typography.Caption * 1.35))
					return 6 + max(16, float32(line))
				}),
			)
			noteInner.Children(func() {
				ui.Box().BaseStyle(promptNoteSpacerBase)
				noteElem = ui.Text(func() string { return v.promptMemo.Get().note }).Style(
					promptNoteTextBase,
					s.Dynamic(func() s.Attr {
						tok := v.tokReader.Get()
						ink := tok.Text.Muted
						if v.effDisabled.Get() {
							ink = tok.Disabled.Text
						}
						return s.Of(
							s.FontSize(tok.Typography.Caption),
							s.TextColor(ink),
							s.Disabled(s.TextColor(tok.Disabled.Text)),
						)
					}),
				)
			})
		})
		noteInnerSize := noteInner.Size()
		noteSlot.Style(
			s.Height(func() s.Length {
				p := noteOpen.Get()
				if p >= 1 {
					return s.Auto
				}
				return s.Px(noteInnerSize.Get().Height * p)
			}),
			ui.LiveOpacity(func() float32 { return uimath.Clamp[float32](noteOpen.Get()*1.25, 0, 1) }),
		)
	})

	if descElem.Valid() {
		btn.DescribedBy(descElem)
	}
	if noteElem.Valid() {
		btn.DescribedBy(noteElem)
	}
}
