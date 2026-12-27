package gallery

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	uimarkdown "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

var markdownReaderIDs = []string{"markdown-reader-basic", "markdown-reader-inline", "markdown-reader-lists", "markdown-reader-quotes", "markdown-reader-tables", "markdown-reader-links", "markdown-reader-code", "markdown-reader-wrap", "markdown-reader-themes", "markdown-reader-source", "markdown-reader-fallbacks", "markdown-reader-document", "markdown-stream-reply", "markdown-stream-incomplete", "markdown-stream-selection", "markdown-stream-messages", "markdown-reader-find", "markdown-focus-rail"}
var markdownReaderCodes = []string{"MarkdownReader-01", "MarkdownReader-02", "MarkdownReader-03", "MarkdownReader-04", "MarkdownReader-05", "MarkdownReader-06", "MarkdownReader-07", "MarkdownReader-08", "MarkdownReader-09", "MarkdownReader-10", "MarkdownReader-11", "MarkdownReader-12", "MarkdownStream-01", "MarkdownStream-02", "MarkdownStream-03", "MarkdownStream-04", "MarkdownReader-13", "MarkdownReader-14"}

func markdownReaderIndex(id string) int { return stringIndex(markdownReaderIDs, id) }

type markdownReaderFamily struct{ Forms, Previews, Modules [18]*markdownReaderDemo }

func (f *markdownReaderFamily) form(i int, preview bool) *markdownReaderDemo {
	a := &f.Forms
	if preview {
		a = &f.Previews
	}
	if a[i] == nil {
		a[i] = newMarkdownReaderDemo(i)
	}
	return a[i]
}
func (f *markdownReaderFamily) module(i int) *markdownReaderDemo {
	if f.Modules[i] == nil {
		f.Modules[i] = newMarkdownReaderDemo(i)
	}
	return f.Modules[i]
}

type markdownReaderDemo struct {
	locale                                                                     string
	Reader                                                                     uimarkdown.State
	TableReaders                                                               [2]uimarkdown.State
	Messages                                                                   [2]uimarkdown.State
	ThreadRail                                                                 uimarkdown.FocusRailState
	ThreadReplies                                                              [5]uimarkdown.State
	Handles                                                                    [3]ui.Element
	Source, Style, Mode, Body, Choice, Reveal, Feedback, FocusMode, TableWidth *ui.Signal[string]
	Raw, FocusRail, ReduceMotion, Done, Running                                *ui.Signal[bool]
	jumpHeading                                                                *ui.Signal[string]
	StreamBase                                                                 string
	Chunk                                                                      int
	Chunks                                                                     []string
	Due, PausedAt                                                              time.Time
	List                                                                       *ui.ListElement[string, string]
	SourceScroll, StreamScroll                                                 *ui.ScrollState
	railFrame, tableFrame, streamStage                                         ui.Element
	seenSourceLen                                                              int
	hasNewBelow, seenSelectionEnd                                              *ui.Signal[bool]
	resumingFollow                                                             bool
	resumeTarget                                                               float32
	surfaceTheme                                                               *ui.Theme
	surfaceParent                                                              ui.Theme
}

func newMarkdownReaderDemo(i int) *markdownReaderDemo {
	d := &markdownReaderDemo{
		locale: "zh-Hans",
		Style:  ui.NewSignal("mila"), Mode: ui.NewSignal("auto"), Body: ui.NewSignal(strconv.Itoa(int(theme.TokensFor(nil).Typography.ReadingSize))),
		Choice: ui.NewSignal("emphasis"), Reveal: ui.NewSignal("word"), Feedback: ui.NewSignal(""), FocusMode: ui.NewSignal("conversation"),
		TableWidth: ui.NewSignal("narrow"),
		Raw:        ui.NewSignal(false), FocusRail: ui.NewSignal(i == 17), ReduceMotion: ui.NewSignal(false),
		Done: ui.NewSignal(i < 12 || i > 15), Running: ui.NewSignal(false), jumpHeading: ui.NewSignal(""), hasNewBelow: ui.NewSignal(false), seenSelectionEnd: ui.NewSignal(false),
		SourceScroll: ui.NewScrollState(), StreamScroll: ui.NewScrollState(),
	}
	source := markdownSampleFor(i, d.locale)
	if i == 16 {
		source = markdownFindDocument(d.locale)
	}
	if i == 17 {
		source = markdownFocusRailDocument(d.locale)
	}
	d.Reader.Native.OnLink = func(dest string) bool {
		if i == 11 && dest == "#section-24" {
			d.jumpHeading.Set("Section 24")
			return true
		}
		if strings.HasPrefix(dest, "#") {
			d.Reader.ScrollToAnchor(dest)
			return true
		}
		d.Feedback.Set(dest)
		return true
	}
	if i >= 12 && i <= 15 {
		d.Reader.Native.Reveal = &markdown.Reveal{Unit: markdown.AtOnce, Fade: -1}
		if i == 13 {
			d.StreamBase = markdownPartialFor(d.locale)[0].Open
			source = d.StreamBase
		} else {
			fix := markdownStreamFixtureFor(i, d.locale)
			d.StreamBase = fix.Base
			d.Chunks = fix.Chunks
			source = fix.Initial
		}
		if i == 15 {
			d.seenSourceLen = len(source)
			d.Reader.Native.ShareSelection = true
			for j := range d.Messages {
				d.Messages[j].Native.ShareSelection = true
			}
		}
	}
	if i == 4 {
		for j := range d.TableReaders {
			d.TableReaders[j].Native.OnLink = d.Reader.Native.OnLink
		}
	}
	d.Source = ui.NewSignal(source).OwnedWrite()
	return d
}

func markdownCopy(locale, key string) string { return galleryText(locale, "markdownReader"+key) }
func markdownStreamActionLabel(locale string, i int) string {
	if i == 14 {
		return markdownCopy(locale, "Start")
	}
	return galleryText(locale, "markdownReplayFromStart")
}
func markdownRevealUnit(id string) (markdown.RevealUnit, string) {
	switch id {
	case "character":
		return markdown.ByCharacter, "ByCharacter"
	case "line":
		return markdown.ByLine, "ByLine"
	case "once":
		return markdown.AtOnce, "AtOnce"
	default:
		return markdown.ByWord, "ByWord"
	}
}

func (d *markdownReaderDemo) start() {
	if d.Running.Peek() || len(d.Chunks) == 0 {
		return
	}
	unit, _ := markdownRevealUnit(d.Reveal.Peek())
	d.Reader.Native.Reveal = &markdown.Reveal{Unit: unit, CatchUp: 140 * time.Millisecond, Fade: 700 * time.Millisecond}
	d.Chunk, d.Due, d.PausedAt = 0, time.Time{}, time.Time{}
	d.resumingFollow, d.resumeTarget, d.seenSourceLen = false, 0, len(d.StreamBase)
	d.hasNewBelow.Set(false)
	d.seenSelectionEnd.Set(false)
	d.Done.Set(false)
	d.Source.Set(d.StreamBase)
	if d.List != nil {
		d.List.ScrollToEnd()
	}
	d.Running.Set(true)
}

func (d *markdownReaderDemo) watchStream(active func() bool) {
	c := ui.Current()
	const interval = 110 * time.Millisecond
	ui.Watch(func() bool { return d.Running.Get() && active() }, func(run, _ bool) {
		if !run {
			return
		}
		if d.Due.IsZero() {
			d.Due = c.Now().Add(interval)
		} else if !d.PausedAt.IsZero() {
			d.Due = d.Due.Add(c.Now().Sub(d.PausedAt))
		}
		d.PausedAt = time.Time{}
		var cancel func()
		var appendChunk func()
		appendChunk = func() {
			if !d.Running.Peek() || !ui.Untrack(active) {
				return
			}
			d.Source.Set(d.Source.Peek() + d.Chunks[d.Chunk])
			d.Chunk++
			if d.Chunk == len(d.Chunks) {
				d.Done.Set(true)
				d.Running.Set(false)
				return
			}
			d.Due = c.Now().Add(interval)
			cancel = c.After(interval, appendChunk)
		}
		cancel = c.After(max(0, d.Due.Sub(c.Now())), appendChunk)
		ui.OnCleanup(func() {
			cancel()
			if d.Running.Peek() && d.PausedAt.IsZero() {
				d.PausedAt = c.Now()
			}
		})
	})
}

func (d *markdownReaderDemo) resolvedStyle(i int, globalStyle codeblock.CodeStyle) codeblock.CodeStyle {
	if i != 8 && i != 16 && globalStyle != codeblock.CodeStyleAuto {
		return globalStyle
	}
	return codeblock.CodeStyle(d.Style.Get())
}

func (d *markdownReaderDemo) resolvedBodySize() float32 {
	body, _ := strconv.ParseFloat(d.Body.Get(), 32)
	return float32(body)
}

func (d *markdownReaderDemo) bindReaderState(st *uimarkdown.State, i int, globalStyle codeblock.CodeStyle, trackFocusRail bool) {
	if i == 8 || i == 16 || globalStyle == codeblock.CodeStyleAuto {
		ui.Watch(d.Style.Get, func(next, _ string) {
			st.SetStyle(codeblock.CodeStyle(next))
		})
	}
	ui.Watch(d.Mode.Get, func(next, _ string) {
		st.SetColorMode(codeblock.CodeColorMode(next))
	})
	if trackFocusRail {
		ui.Watch(d.FocusRail.Get, func(next, _ bool) {
			st.SetFocusRail(next)
		})
	}
}

func (d *markdownReaderDemo) options(i int, active func() bool, globalStyle codeblock.CodeStyle, bodySize float32) uimarkdown.MarkdownReaderOptions {
	o := uimarkdown.MarkdownReaderOptions{
		Title: prop.Str("README.md"), Label: prop.Str("document"), Height: markdownReaderHeight(i),
		BodySize:  bodySize,
		Style:     ui.Untrack(func() codeblock.CodeStyle { return d.resolvedStyle(i, globalStyle) }),
		ColorMode: codeblock.CodeColorMode(d.Mode.Peek()),
		Controls:  true, CopySource: true, CopyCode: i == 6 || i == 7 || i == 8 || i == 17,
		Paused: func() bool { return !active() || d.Raw.Get() }, Find: i == 16, TrackHeadings: i == 11 || i == 17,
	}
	if i >= 12 && i <= 15 {
		o.Title = prop.Str("reply.md")
		o.Streaming = inverted(d.Done)
	}
	if i == 17 {
		o.FocusRail = d.FocusRail.Peek()
	}
	return o
}

// Short documents flow naturally. Long documents and replies keep a stable
// viewport so appending content does not move the demo controls out of reach.
func markdownReaderHeight(i int) float32 {
	switch i {
	case 5, 6, 8, 11, 16:
		return 340
	case 17:
		return 480
	case 9:
		return 220
	case 12, 14:
		return 300
	case 13:
		return 200
	default:
		return 0
	}
}

func renderMarkdownReaderWithStyle(i int, d *markdownReaderDemo, active bool, globalStyle codeblock.CodeStyle) {
	mountMarkdownReader(i, d, func() bool { return active }, globalStyle)
}

func mountMarkdownReader(i int, d *markdownReaderDemo, active func() bool, globalStyle codeblock.CodeStyle) {
	c := ui.Current()
	ui.Watch(c.Locale, func(locale, _ string) {
		d.syncLocale(i, locale)
	})
	ui.OnCleanup(func() {
		clear(d.Handles[:])
		d.railFrame = ui.Element{}
		d.tableFrame = ui.Element{}
		d.streamStage = ui.Element{}
	})
	parent := theme.TokensOf()
	surface := ui.NewMemo(func() *theme.Tokens {
		tok := parent.Get()
		face := tok.Native
		if face == nil {
			face = theme.Theme(tok.Mode != theme.AppearanceLight)
		}
		mode := d.Mode.Get()
		if mode != "light" && mode != "dark" {
			return tok
		}
		dark := mode == "dark"
		if d.surfaceTheme == nil || d.surfaceTheme.Dark != dark || d.surfaceParent != *face {
			d.surfaceParent = *face
			d.surfaceTheme = codeblock.ApplyFace(face, codeblock.CodeStyleMila, dark)
			d.surfaceTheme.Background = face.Background
			if face.Dark != dark {
				d.surfaceTheme.Background = theme.Theme(dark).Background
			}
		}
		return theme.TokensPtrFor(d.surfaceTheme)
	})
	frame := theme.WithTokens(surface, nil).Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(20), style.Radius(8))
	// The reader owns find visibility from its first layout. Only gate
	// background playback and rail motion on the outer viewport.
	running := active
	if i >= 12 && i <= 15 || i == 17 {
		gate := overlay.TrackAvailability(frame, nil, nil)
		running = func() bool { return active() && stageVisible(gate.Get()) }
	}
	if i == 12 || i == 14 || i == 15 {
		d.watchStream(running)
	}
	frame.Children(func() { renderMarkdownReaderBody(i, d, running, globalStyle) })
}

func renderMarkdownReaderBody(i int, d *markdownReaderDemo, active func() bool, globalStyle codeblock.CodeStyle) {
	c := ui.Current()
	if i == 5 {
		d.Reader.Native.LinkMenu = func(m *ui.Menu, dest string) {
			m.Item(markdownCopy(c.Locale(), "RecordLinkIntent")).OnClick(func() {
				d.Feedback.Set(dest)
			})
			m.Separator()
			m.EditItems()
		}
	}
	ui.DynamicOn(d.resolvedBodySize, func(bodySize float32) {
		o := d.options(i, active, globalStyle, bodySize)
		if i == 4 {
			o.Controls = false
			o.CopySource = false
			o.Actions = func() {
				button.IconButton(
					i18n.Live(c, "markdownWrapCode"),
					icons.WrapText(),
					button.Style{Variant: button.Quiet, Size: button.Compact},
				).Checked(d.Reader.WrapCode).KeepFocus().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
					if !d.Reader.WrapCode() {
						return style.Attr{}
					}
					if tok.Traits.StrokeElevation {
						return style.Of(
							style.Background(style.Palette.Background),
							style.BorderWidth(theme.BorderWidthBase),
							style.BorderColor(style.Palette.Focus),
							style.TextColor(style.Palette.Focus),
						)
					}
					return style.Of(
						style.Background(style.Palette.Accent.Alpha(0.1)),
						style.TextColor(style.Palette.Accent),
					)
				})).OnClick(func() {
					d.Reader.SetWrapCode(!ui.Untrack(d.Reader.WrapCode))
				})
				button.CopyButton(i18n.Live(c, "markdownCopySource"), func() string {
					return d.Source.Get() + "\n" + markdownTablesNarrowFor(c.Locale())
				}, button.CopyButtonOptions{Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true}})
			}
			tok := theme.TokensOf()
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceSection)).Children(func() {
				d.bindReaderState(&d.Reader, i, globalStyle, false)
				uimarkdown.Reader(&d.Reader, d.Source, o).Ref(&d.Handles[0])
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
					ui.Row().Key("table-width-bar").Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.Center)).Children(func() {
						ui.Text(func() string { return galleryText(c.Locale(), "composerShellWidthLabel") }).Style(paintutil.Caption(tok))
						segmented.Segmented(d.TableWidth, func() []segmented.SegmentOption {
							locale := c.Locale()
							return []segmented.SegmentOption{
								{ID: "narrow", Label: galleryText(locale, "editableTextNarrow")},
								{ID: "wide", Label: galleryText(locale, "modelSelectorBasicWidthRegular")},
							}
						}, segmented.Options{
							Label: func() string { return galleryText(c.Locale(), "composerShellWidthLabel") },
							Size:  button.Small,
						}).Key("table-width")
					})
					ui.DynamicOn(d.TableWidth.Get, func(mode string) {
						narrow := mode != "wide"
						readerIdx := 0
						maxW := float32(480)
						badgeKey := "envEditorNarrow"
						if !narrow {
							readerIdx = 1
							maxW = 760
							badgeKey = "listWide"
						}
						local := o
						local.Height = 0
						local.Actions = nil
						local.HideHeader = true
						local.CopySource = false
						local.Controls = false
						d.bindReaderState(&d.TableReaders[readerIdx], i, globalStyle, false)
						ui.Column().Key("table-frame-"+mode).Ref(&d.tableFrame).Style(
							style.Width(style.Fill),
							style.MaxWidth(maxW),
							style.MinWidth(0),
							style.Padding(theme.SpaceGroup),
							style.Gap(theme.SpaceTight),
							style.Overflow(style.Clip),
							paintutil.HairlineBorder(tok),
							paintutil.CardRadius(tok),
						).Children(func() {
							ui.Text(func() string { return galleryText(c.Locale(), badgeKey) }).Style(paintutil.MicroCaption(tok))
							uimarkdown.Reader(&d.TableReaders[readerIdx], func() string { return markdownTablesNarrowFor(c.Locale()) }, local).Ref(&d.Handles[1])
						})
					})
				})
			})
			return
		}
		if i == 9 {
			ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
				label := func() string {
					if d.Raw.Get() {
						return markdownCopy(c.Locale(), "ViewRendered")
					}
					return markdownCopy(c.Locale(), "ViewSource")
				}
				button.Button(label, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Style(style.AlignSelf(style.Start)).KeepFocus().OnClick(toggleFlag(d.Raw))
				ui.Column().Key("rendered").Style(style.Width(style.Fill)).Hidden(d.Raw).Children(func() {
					d.bindReaderState(&d.Reader, i, globalStyle, false)
					uimarkdown.Reader(&d.Reader, d.Source, o).Ref(&d.Handles[0])
				})
				ui.Column().Key("raw").Style(style.Width(style.Fill)).Hidden(inverted(d.Raw)).Children(func() { uimarkdown.RawBlock(d.Source, d.SourceScroll, 260) })
			})
			return
		}
		if i == 15 {
			reduced := motion.Reduced()
			tok := theme.TokensOf()
			ui.Column().Key("stream-stage").Ref(&d.streamStage).Style(
				style.Width(style.Fill),
				style.Height(380),
				style.Overflow(style.Clip),
				paintutil.HairlineBorder(tok),
				paintutil.CardRadius(tok),
			).Children(func() {
				list := ui.List(func() []string { return []string{"question", "context", "reply"} }, stringKey, func(id string, row ui.ListRow) {
					markdownStreamMessage(row).OnScroll(d.cancelStreamResume).Children(func() {
						local := o
						local.Height = 0
						local.HideHeader = true
						local.CopySource = false
						switch id {
						case "question":
							local.Streaming = nil
							d.bindReaderState(&d.Messages[0], i, globalStyle, false)
							uimarkdown.Reader(&d.Messages[0], func() string {
								q, _ := markdownStreamThreadMessages(c.Locale())
								return q
							}, local).Ref(&d.Handles[0])
						case "context":
							local.Streaming = nil
							d.bindReaderState(&d.Messages[1], i, globalStyle, false)
							uimarkdown.Reader(&d.Messages[1], func() string {
								_, ctx := markdownStreamThreadMessages(c.Locale())
								return ctx
							}, local).Ref(&d.Handles[1])
						default:
							d.bindReaderState(&d.Reader, i, globalStyle, false)
							uimarkdown.Reader(&d.Reader, d.Source, local).Ref(&d.Handles[2])
						}
					})
				}).FollowEnd().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill), style.MinWidth(0))
				d.List = list
				if d.hasNewBelow.Peek() {
					list.HoldPlace()
				}
				list.Selectable().Focusable().Label(func() string { return galleryText(c.Locale(), "catalog_markdown_stream_messages_name") })
				ui.Effect(func() { list.FocusRingOffset(-tok.Get().Focus.Width) })
				list.OnKey(func(ev ui.KeyEvent) bool {
					// Only a pointer selection needs a Tab starting point. Leave
					// keyboard focus on links and other controls in the reply.
					if ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0 && !list.Focused() {
						for _, part := range list.SelectedTexts() {
							if part.Element.Focused() && !part.Element.FocusVisible() {
								list.Focus(ui.FocusOptions{PreventScroll: true})
								break
							}
						}
					}
					return false
				})
				ui.Watch(reduced.Get, func(off, _ bool) {
					if off {
						list.FollowAnimation(ui.Animation{})
					} else {
						list.FollowAnimation(ui.Smooth)
					}
				})
				mount.ObserveInput(list.TrackScroll(d.StreamScroll), func(ev ui.InputEvent) {
					if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputKeyDown {
						d.interruptStreamResume()
					}
				})
				ui.OnCleanup(func() {
					if d.List == list {
						if d.resumingFollow {
							// A detached list cannot cancel a pending scroll. Restore
							// its last displayed position on the next mount.
							scroll := d.StreamScroll
							scroll.ScrollTo(scroll.X(), scroll.Y())
							d.resumingFollow, d.resumeTarget = false, 0
							d.hasNewBelow.Set(len(d.Source.Peek()) > d.seenSourceLen)
						}
						d.List = nil
					}
				})
				readers.WatchAny(func() any {
					// Target also covers the time between a request and its first frame.
					_, _, pending := d.StreamScroll.Target()
					return streamPosition{list.AtEnd(), pending, d.StreamScroll.Y(), d.StreamScroll.MaxY(), len(d.Source.Get())}
				}, func(next, prev any) {
					v := next.(streamPosition)
					if prev == nil && v == (streamPosition{}) {
						return
					}
					d.syncStreamFollow(v)
				})
				d.streamFooter(reduced)
			})
			return
		}
		renderDocument := func() {
			source := d.Source.Get
			if i == 16 {
				source = func() string { return markdownFindDocument(c.Locale()) }
			}
			if i == 17 {
				source = func() string { return markdownFocusRailDocument(c.Locale()) }
			}
			d.bindReaderState(&d.Reader, i, globalStyle, i == 17)
			mountDoc := func() {
				uimarkdown.Reader(&d.Reader, source, o).Ref(&d.Handles[0])
			}
			if i == 17 {
				galleryWithReduced(d.ReduceMotion, mountDoc, style.Width(style.Fill), style.MinWidth(0))
			} else if i == 14 {
				reduced := motion.Reduced()
				scroll := d.Reader.Scroll()
				ui.Watch(func() bool {
					return scroll.MaxY() > 2 && scroll.Y() >= scroll.MaxY()-4
				}, func(atEnd, _ bool) {
					if atEnd && d.Done.Peek() {
						d.seenSelectionEnd.Set(true)
					}
				})
				ui.Box().Key("stream-selection-stage").Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
					mountDoc()
					ui.Show(func() bool {
						return d.Source.Get() != d.StreamBase && scroll.MaxY() > 2 && scroll.Y() < scroll.MaxY()-4 && (d.Running.Get() || d.Done.Get())
					}, func() {
						label := func() string {
							locale := c.Locale()
							if d.Running.Get() {
								return galleryText(locale, "markdownStreamAppendingBelow")
							}
							if d.seenSelectionEnd.Get() {
								return galleryText(locale, "markdownStreamJumpEnd")
							}
							return galleryText(locale, "markdownStreamCompleteJump")
						}
						ui.Row().Key("selection-jump-pill").Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(12), style.Justify(style.Center)).PassThrough(true).Children(func() {
							button.Button(label, button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}, Content: func() {
								ui.Icon(icons.ArrowDown()).Style(style.Width(13), style.Height(13), paintutil.SecondaryText(theme.TokensOf()), style.NoShrink(true)).AccessHidden(true)
								ui.Text(label).Style(theme.TextRoleStyle(theme.TextCaption), style.FontWeight(500), style.SingleLine(true))
							}}).Style(style.Height(28), style.Gap(6), style.Padding(0, 12), theme.Style(func(t *theme.Tokens) style.Attr {
								return style.Of(t.FloatingStyle(), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(t.Border.Floating), style.Radius(theme.RadiusPill), style.Hover(style.Background(t.Surface.Hover), style.BorderColor(t.Border.Strong)), style.Pressed(style.Background(t.Surface.Pressed)))
							})).KeepFocus().OnClick(func() {
								jumpMarkdownScroll(scroll, math.MaxFloat32, reduced.Peek() || c.Instant())
							})
						})
					})
				})
			} else {
				mountDoc()
			}
			if o.TrackHeadings {
				d.watchHeading()
			}
		}
		if i == 17 {
			ui.Show(textEquals(d.FocusMode, "document"), renderDocument, func() { renderFocusRailConversation(d, active, globalStyle, bodySize) })
		} else {
			renderDocument()
		}
	})
}

// A link may arrive before layout. Resolve it once the reader has committed
// both the target heading and its scroll extent.
func (d *markdownReaderDemo) watchHeading() {
	ui.Watch(func() string {
		label := d.jumpHeading.Get()
		if label == "" || d.Reader.Scroll().MaxY() <= 0 {
			return ""
		}
		for _, h := range d.Reader.Headings() {
			if h.Label == label {
				return h.ID
			}
		}
		return ""
	}, func(id, _ string) {
		if id == "" {
			return
		}
		offset := float32(12)
		if d.jumpHeading.Peek() == "Section 24" {
			offset = 0
			if v := d.Reader.View(); v != nil {
				offset = max(0, v.Shown().Y-d.Reader.Scroll().Y())
			}
		}
		if d.Reader.ScrollToHeading(id, offset) {
			d.jumpHeading.Set("")
		}
	})
}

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

func renderMarkdownStyleControls(d *markdownReaderDemo) {
	c := ui.Current()
	tok := theme.TokensOf()
	label := func(key string) picker.SelectOptions {
		return picker.SelectOptions{Label: func() string { return markdownCopy(c.Locale(), key) }}
	}
	modes := func() []picker.SelectOption {
		locale := c.Locale()
		return []picker.SelectOption{
			{ID: "auto", Label: markdownCopy(locale, "ModeAuto")},
			{ID: "light", Label: markdownCopy(locale, "ModeLight")},
			{ID: "dark", Label: markdownCopy(locale, "ModeDark")},
		}
	}
	field := func(key string, control func()) {
		ui.Column().Key("field-"+key).Style(style.Gap(theme.SpaceMicro), style.Align(style.Start)).Children(func() {
			ui.Text(func() string { return markdownCopy(c.Locale(), key) }).Style(paintutil.Caption(tok))
			control()
		})
	}
	ui.Row().Key("markdown-style-controls").Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceGroup), style.Align(style.End)).Children(func() {
		field("CodeTheme", func() {
			picker.Select(d.Style, codeBlockStyles, label("CodeTheme")).Style(style.Width(200))
		})
		field("CodeAppearance", func() {
			picker.Select(d.Mode, modes, label("CodeAppearance")).Style(style.Width(180))
		})
		field("BodySize", func() {
			segmented.Segmented(d.Body, []segmented.SegmentOption{
				{ID: "14", Label: "14"},
				{ID: "16", Label: "16"},
			}, segmented.Options{
				Label: func() string { return markdownCopy(c.Locale(), "BodySize") },
				Size:  button.Small,
			}).Key("body-size")
		})
	})
}

func (s *State) markdownReaderSections(i int) documentDetail {
	module := s.Browser.ModuleStageOnly
	var d *markdownReaderDemo
	if module {
		d = s.MarkdownReaders.module(i)
	} else {
		d = s.MarkdownReaders.form(i, false)
	}
	maxLane := float32(760)
	if i == 15 {
		maxLane = 540
	}
	var settings func()
	if i >= 11 {
		settings = func() {
			c := ui.Current()
			switch i {
			case 16:
				renderMarkdownStyleControls(d)
			case 11:
				button.Button(liveText(markdownCopy, "LastSection"), button.Options{}).Style(style.AlignSelf(style.Start)).KeepFocus().OnClick(setText(d.jumpHeading, "Section 24"))
			case 13:
				choices := func() []picker.SelectOption {
					locale := c.Locale()
					out := make([]picker.SelectOption, 0, len(markdownPartial))
					for _, p := range markdownPartial {
						out = append(out, picker.SelectOption{ID: p.ID, Label: markdownCopy(locale, "Partial"+p.ID)})
					}
					return out
				}
				partialLabel := liveText(markdownCopy, "PartialInput")
				ui.Row().Key("partial-controls").Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.End)).Children(func() {
					codeLabeledField("partial-input", partialLabel, 220, func() {
						picker.Select(d.Choice, choices, picker.SelectOptions{
							Label: partialLabel,
							OnChange: func() {
								for _, p := range markdownPartialFor(c.Locale()) {
									if p.ID == d.Choice.Peek() {
										d.StreamBase = p.Open
										d.Source.Set(p.Open)
										d.Done.Set(false)
										return
									}
								}
							},
						}).Style(style.Width(style.Fill))
					})
					button.Button(liveText(markdownCopy, "CompleteSyntax"), button.Options{}).KeepFocus().OnClick(func() {
						for _, p := range markdownPartialFor(c.Locale()) {
							if p.ID == d.Choice.Peek() {
								d.Source.Set(p.Closed)
								d.Done.Set(true)
								return
							}
						}
					})
				})
			case 17:
				modes := func() []picker.SelectOption {
					locale := c.Locale()
					return []picker.SelectOption{
						{ID: "conversation", Label: markdownCopy(locale, "FocusModeConversation")},
						{ID: "document", Label: markdownCopy(locale, "FocusModeDocument")},
					}
				}
				focusLabel := liveText(markdownCopy, "FocusMode")
				codeLabeledField("focus-mode", focusLabel, 220, func() {
					picker.Select(d.FocusMode, modes, picker.SelectOptions{Label: focusLabel}).Style(style.Width(style.Fill))
				})
				galleryWithReduced(d.ReduceMotion, func() {
					toggle.Switch(d.FocusRail, toggle.SwitchOptions{Label: liveText(markdownCopy, "FocusRail")})
					toggle.Switch(d.ReduceMotion, toggle.SwitchOptions{Label: liveText(markdownCopy, "ReduceMotion")})
				})
				reduced := motion.Reduced()
				ui.Show(textEquals(d.FocusMode, "document"), func() {
					ui.Row().Key("focus-jumps").Style(style.Gap(8), style.Wrap(true)).Children(func() {
						button.Button(liveText(markdownCopy, "JumpTable"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).KeepFocus().OnClick(func() { d.jumpHeading.Set(markdownFocusRailHeading(c.Locale(), "table")) })
						button.Button(liveText(markdownCopy, "JumpCode"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).KeepFocus().OnClick(func() { d.jumpHeading.Set(markdownFocusRailHeading(c.Locale(), "code")) })
						button.Button(liveText(markdownCopy, "JumpEnd"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).KeepFocus().OnClick(func() {
							jumpMarkdownScroll(d.Reader.Scroll(), math.MaxFloat32, d.ReduceMotion.Peek() || reduced.Peek() || c.Instant())
						})
					})
				}, func() {
					ui.Row().Key("focus-jumps").Style(style.Gap(8), style.Wrap(true)).Children(func() {
						button.Button(liveText(markdownCopy, "JumpTop"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).KeepFocus().OnClick(func() {
							jumpMarkdownScroll(d.ThreadRail.Scroll(), 0, d.ReduceMotion.Peek() || reduced.Peek() || c.Instant())
						})
						button.Button(liveText(markdownCopy, "JumpEnd"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).KeepFocus().OnClick(func() {
							jumpMarkdownScroll(d.ThreadRail.Scroll(), math.MaxFloat32, d.ReduceMotion.Peek() || reduced.Peek() || c.Instant())
						})
					})
				})
			default:
				if i == 12 {
					opts := func() []picker.SelectOption {
						locale := c.Locale()
						return []picker.SelectOption{{ID: "word", Label: markdownCopy(locale, "ByWord")}, {ID: "character", Label: markdownCopy(locale, "ByCharacter")}, {ID: "line", Label: markdownCopy(locale, "ByLine")}, {ID: "once", Label: markdownCopy(locale, "AtOnce")}}
					}
					revealLabel := liveText(markdownCopy, "Reveal")
					ui.Row().Key("reveal-controls").Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.End)).Children(func() {
						codeLabeledField("reveal", revealLabel, 220, func() {
							picker.Select(d.Reveal, opts, picker.SelectOptions{Label: revealLabel}).Style(style.Width(style.Fill))
						})
						button.Button(func() string { return markdownStreamActionLabel(c.Locale(), i) }, button.Options{Style: button.Style{Variant: button.Neutral}}).KeepFocus().Disabled(d.Running).OnClick(func() {
							d.start()
						})
					})
				} else {
					button.Button(func() string { return markdownStreamActionLabel(c.Locale(), i) }, button.Options{Style: button.Style{Variant: button.Neutral}}).Style(style.AlignSelf(style.Start)).KeepFocus().Disabled(d.Running).OnClick(func() {
						d.start()
					})
				}
			}
		}
	}
	var feedback func()
	if i == 5 || i == 9 || i == 10 || i == 11 || (i >= 12 && i <= 15) || i == 17 {
		feedback = func() {
			key := "SourceHint"
			switch i {
			case 5:
				key = "LinkHint"
			case 10:
				key = "FallbackHint"
			case 11:
				key = "LongHint"
			case 17:
				key = "FocusRailHint"
			default:
				if i >= 12 && i <= 15 {
					key = "StreamHint"
				}
			}
			ui.Text(liveText(markdownCopy, key)).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.6))
			if i == 5 {
				ui.Text(d.Feedback).Hidden(textEquals(d.Feedback, "")).Style(theme.TextRoleStyle(theme.TextCaption)).Selectable()
			}
			if i >= 12 && i <= 14 {
				d.streamStatus()
			}
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: markdownCopy(s.locale, "Usage"),
			Preview: func(width float32) {
				available := width - 2
				if !module {
					available -= 2 * documentExampleInset
				}
				lane := style.Width(min(maxLane, max(float32(0), available)))
				if i == 15 {
					// Keep the same list mounted as the preview lane resizes.
					lane = style.Of(style.Width(style.Fill), style.MaxWidth(maxLane))
				}
				ui.Column().Style(lane, style.MinWidth(0), style.AlignSelf(style.Center), style.Gap(theme.SpaceControl)).Children(func() {
					if i == 8 && !module {
						ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(0, 20)).Children(func() {
							renderMarkdownStyleControls(d)
						})
					}
					renderMarkdownReaderWithStyle(i, d, true, s.mountedCodeStyle(d.Style, i != 8 && i != 16))
				})
			},
			Settings: settings,
			Feedback: feedback,
		}},
		Code: compiledExample(markdownReaderCodes[i]),
	}
}
func markdownReaderPage(i int) int {
	if i == 16 {
		return 613
	}
	if i == 17 {
		return 801
	}
	return 356 + i
}

func markdownReaderCatalogEntry(i int) CatalogEntry {
	id := markdownReaderIDs[i]
	page := markdownReaderPage(i)
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: page, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "Markdown 阅读器", Category: "阅读与媒体", Topic: "markdown-reader", Guide: "markdown", sourceFile: "markdown_reader.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.markdownReaderSections(i) }}
}

func jumpMarkdownScroll(scroll *ui.ScrollState, y float32, reduced bool) {
	if reduced {
		scroll.ScrollTo(0, y)
		return
	}
	scroll.ScrollTo(0, y, ui.Smooth)
}

func renderFocusRailConversation(d *markdownReaderDemo, active func() bool, globalStyle codeblock.CodeStyle, bodySize float32) {
	c := ui.Current()
	opts := d.options(17, active, globalStyle, bodySize)
	opts.Height = 0
	opts.HideHeader = true
	opts.Controls = false
	opts.CopySource = false
	opts.FocusRail = false
	opts.TrackHeadings = false
	opts.Label = nil
	opts.Title = nil
	muted := theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted })
	toolRow := func(key string, text func() string) {
		ui.Row().Key(key).Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(4, 0), style.Gap(6), style.Align(style.Center)).Children(func() {
			ui.Icon(icons.Wrench()).Style(style.Width(13), style.Height(13), style.TextColor(muted), style.NoShrink(true)).AccessHidden(true)
			ui.Text(text).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(muted), style.SingleLine(true), style.Ellipsis("…"))
		})
	}
	userBubble := func(key string, text func() string, bind *ui.Element) {
		ui.Row().Key(key).Style(style.Width(style.Fill), style.MinWidth(0), style.Justify(style.End), style.Padding(4, 0)).Children(func() {
			card := ui.Column().Style(style.MaxWidth(540), theme.Style(func(tok *theme.Tokens) style.Attr {
				return style.Of(style.Background(tok.Surface.Inset), style.BorderWidth(1), style.BorderColor(tok.Border.Subtle), style.Radius(tok.Radius.Card))
			}), style.Padding(10, 14))
			if bind != nil {
				card.Ref(bind)
			}
			card.Children(func() {
				ui.Text(text).Style(paintutil.BodySize(theme.TokensOf()), style.LineHeight(1.6), paintutil.PrimaryText(theme.TokensOf())).Selectable()
			})
		})
	}

	d.ThreadRail.SetEnabled(d.FocusRail.Peek())
	ui.Watch(d.FocusRail.Get, func(next, _ bool) {
		d.ThreadRail.SetEnabled(next)
	})
	for idx := range d.ThreadReplies {
		d.bindReaderState(&d.ThreadReplies[idx], 17, globalStyle, false)
	}
	galleryWithReduced(d.ReduceMotion, func() {
		uimarkdown.FocusRail(&d.ThreadRail, uimarkdown.FocusRailOptions{
			Height: 520,
		}, func(sc *uimarkdown.FocusRailScope) {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12), style.Padding(4, 0, 12, 0), style.PaddingEnd(18)).Children(func() {
				userBubble("user-1", func() string { return focusRailThreadFor(c.Locale()).User1 }, &d.Handles[1])
				toolRow("tool-1", func() string { return focusRailThreadFor(c.Locale()).Tools[0] })
				sc.Track("ai-1", func() {
					uimarkdown.Reader(&d.ThreadReplies[0], func() string { return focusRailThreadFor(c.Locale()).Replies[0] }, opts)
				})
				toolRow("tool-2", func() string { return focusRailThreadFor(c.Locale()).Tools[1] })
				sc.Track("ai-2", func() {
					uimarkdown.Reader(&d.ThreadReplies[1], func() string { return focusRailThreadFor(c.Locale()).Replies[1] }, opts)
				})
				toolRow("tool-3", func() string { return focusRailThreadFor(c.Locale()).Tools[2] })
				sc.Track("ai-3", func() {
					uimarkdown.Reader(&d.ThreadReplies[2], func() string { return focusRailThreadFor(c.Locale()).Replies[2] }, opts)
				})
				userBubble("user-2", func() string { return focusRailThreadFor(c.Locale()).User2 }, &d.Handles[2])
				toolRow("tool-4", func() string { return focusRailThreadFor(c.Locale()).Tools[3] })
				sc.Track("ai-4", func() {
					uimarkdown.Reader(&d.ThreadReplies[3], func() string { return focusRailThreadFor(c.Locale()).Replies[3] }, opts)
				})
				toolRow("tool-5", func() string { return focusRailThreadFor(c.Locale()).Tools[4] })
				sc.Track("ai-5", func() {
					uimarkdown.Reader(&d.ThreadReplies[4], func() string { return focusRailThreadFor(c.Locale()).Replies[4] }, opts)
				})
			})
		}).Ref(&d.railFrame)
	}, style.Width(style.Fill), style.MinWidth(0))
}
