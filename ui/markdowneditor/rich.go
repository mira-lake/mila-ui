package markdowneditor

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (v *view) richBody() {
	ui.Show(func() bool { return v.FormattingOpen() }, func() {
		mount.KeyedAny(func() any { v.revisionSignal().Get(); return v.doc }, func(raw any) {
			doc, _ := raw.(*richtext.Document)
			v.formatBar(doc)
		})
	})
	ui.Show(func() bool {
		v.metrics.Get()
		return !v.lossyNoticeDismissed && ui.Untrack(func() bool { return v.Info().HasLossyBlocks() })
	}, func() {
		surface.Banner(surface.BannerOptions{
			Tone: func() surface.BannerTone { return surface.BannerInfo }, Message: v.label("LossyNotice"), Flush: true,
			Actions: func() {
				style := button.Style{Variant: button.Neutral, Size: button.Compact}
				bindAction(v, button.Button(v.label("SwitchToSource"), button.Options{Style: style}), func() { v.changeMode(ModeSource) })
				style.Variant = button.Quiet
				dismiss := button.IconButton(v.label("DismissNotice"), icons.X(), style).KeepFocus()
				(&mount.HandoffOnRemoval{
					PreventScroll: true,
					Candidates: func() []ui.Element {
						if !v.available() || v.Mode() != ModeRich || !v.input.Valid() {
							return nil
						}
						return []ui.Element{v.input}
					},
				}).Watch(dismiss)
				bindAction(v, dismiss, func() {
					v.lossyNoticeDismissed = true
					v.publish()
				})
			},
		}).Style(s.NoShrink(true), s.Padding(theme.SpaceMicro, theme.SpaceControl))
	})
	host := ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0),
		s.Align(s.Stretch), s.Justify(s.Center), s.Overflow(s.Clip))
	if !v.o.Frameless {
		host.Style(s.Background(func() s.Color {
			return v.tokens.Get().Surface.Card
		}))
	}
	padY, padX := theme.SpacePanel, theme.SpaceSection
	if v.o.Frameless {
		padY, padX = theme.SpaceControl, theme.SpaceGroup
	}
	// Leave at least half the remaining height for text in short editors.
	pad := s.PercentTrack(25).Max(padY)
	colStyle := s.Of(s.PaddingX(padX), s.Columns(s.Tracks(s.Fr(1))), s.Rows(s.Tracks(pad, s.Fr(1), pad)))
	maxW := v.o.MaxWidth
	if maxW == 0 {
		maxW = defaultReadingWidth
	}
	if maxW > 0 && maxW <= math.MaxFloat32 {
		colStyle = s.Of(colStyle, s.MaxWidth(maxW))
	}
	host.Children(func() {
		col := ui.Box().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip), colStyle)
		col.Children(func() {
			canvas := ui.Column().Style(s.RowStart(2), s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip))
			canvas.Children(func() {
				theme.WithTokens(v.canvasTokens(), func() { v.richCanvas() }).Style(s.Background(s.Transparent), s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0))
				v.overlays(canvas)
			})
		})
	})
}

// Only native constructor options belong in this key. Colors, selection,
// text, labels and the toolbar never replace the editing surface.
type richConfig struct {
	doc                       *richtext.Document
	family, mono, placeholder string
	size                      float32
	readOnly                  bool
}

func (v *view) readRichConfig() richConfig {
	t := v.tokens.Get().Typography
	size := uimath.FinitePositiveOr(v.o.BodySize, t.ReadingSize)
	return richConfig{
		doc:         v.doc,
		family:      t.ReadingFont,
		mono:        t.MonoFont,
		placeholder: prop.ReadText(v.o.Placeholder),
		size:        size,
		readOnly:    v.readOnly(),
	}
}

func (v *view) richCanvas() {
	config := ui.NewSignal[any](nil).OwnedWrite()
	var first int
	readers.WatchAny(func() any {
		v.revisionSignal().Get()
		return v.readRichConfig()
	}, func(raw, old any) {
		next := raw.(richConfig)
		prev, _ := old.(richConfig)
		if next.doc == prev.doc && !next.readOnly && v.richComposition().Peek() && v.input.Valid() {
			v.commitBeforeRebuild(next.doc)
		}
		first = 0
		if next.doc == prev.doc {
			if rows := next.doc.VisibleParagraphs(); len(rows) != 0 {
				first = rows[0].Index
			}
		}
		config.Set(raw)
	})
	mount.KeyedAny(config.Get, func(raw any) {
		cfg := raw.(richConfig)
		v.mountRich(cfg)
		if first > 0 {
			cfg.doc.ScrollToParagraph(first, s.Start)
		}
	})
}

// Only the native client knows the actual replacement range. Blur it
// before rebuilding and defer the host callback until the new view is live.
func (v *view) commitBeforeRebuild(doc *richtext.Document) {
	v.finishRich(true)
	if v.richBefore == nil {
		return
	}
	after := doc.Version()
	md := ui.Untrack(func() string { return v.Markdown() })
	if !v.takeChange(md) {
		return
	}
	if ctx := v.ctx(); ctx != nil {
		ctx.Post(func() {
			if v.State.view == v && v.doc == doc && v.Mode() == ModeRich && doc.Version() == after {
				v.o.OnChange(md)
			}
		})
	}
}

// A native composition can produce several temporary replacements or
// leave a deletion without a final edit. Compare only the settled draft.
func (v *view) takeChange(md string) bool {
	before := v.richBefore
	v.richBefore = nil
	return before == nil || *before != md
}

func (v *view) flushChange() {
	if md := v.pendingChange; md != nil {
		v.pendingChange = nil
		if v.takeChange(*md) {
			v.o.OnChange(*md)
		}
	}
}

func (v *view) mountRich(cfg richConfig) {
	doc := cfg.doc
	var el ui.Element
	live := func() bool {
		return v.available() && el.Valid() && v.input == el && v.doc == doc && v.Mode() == ModeRich
	}
	var pressed, hit, open bool
	mark := v.richComposition()
	var marking, pending, committing bool
	var originalText richtext.Text
	var anchor, caret int
	var markedVer uint64

	clearMark := func() {
		pending = false
		originalText = richtext.Text{}
		if v.State.view == v && v.input == el && mark.Peek() {
			mark.Set(false)
		}
	}
	// Native Markdown shortcuts can edit twice in one handler. Keep
	// the final user snapshot even if the host edits again in this batch.
	edits := ui.NewSignal(uint64(0))
	var coalesce, mergeText bool
	readers.WatchSeeded(uint64(0), edits.Get, func(_, _ uint64) { v.flushChange() })
	var pressEpoch uint64
	el = richtext.EditorBase(doc, richtext.EditorOptions{
		Font: cfg.family, FontSize: cfg.size, LineHeight: theme.LineHeightReading, Theme: buildRichTheme(cfg.mono),
		ReadOnly: cfg.readOnly, Placeholder: cfg.placeholder,
		OnChange: func() {
			if committing || !el.Valid() {
				return
			}
			if pending {
				focused := ui.Untrack(el.Focused)
				if marking && focused {
					markedVer = doc.Version()
					return
				}
				// A key or pointer can edit again in the same handler.
				coalesce = focused
				clearMark()
			}
			v.updateSlash()
			if (coalesce || v.pendingChange != nil) && v.o.OnChange != nil {
				coalesce = false
				v.pendingChange = new(v.Markdown())
				edits.Set(doc.Version())
			} else {
				v.changed()
			}
		},
		OnLink: func(url string) {
			if !live() || !open || pressEpoch != v.epoch {
				return
			}
			if v.o.OnLink != nil {
				v.o.OnLink(url)
			} else if ui.SafeToOpen(url) {
				if ctx := v.ctx(); ctx != nil {
					ctx.OpenURL(url)
				}
			}
		},
		OnLinkCommand: func() {
			if live() {
				v.openLink()
			}
		},
		OnCommand: func(name string) bool {
			if !live() {
				return true
			}
			if name == "link" && !v.readOnlyPeek() {
				v.openLink()
				return true
			}
			return false
		},
		OnKey: func(key ui.Key, mods ui.Modifiers) bool {
			if !live() {
				return true
			}
			if key == ui.KeyK && (mods == ui.Cmd || mods == ui.Ctrl) && !v.readOnlyPeek() {
				v.openLink()
				return true
			}
			return v.slashKey(key, mods)
		},
	}).Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).FocusRing(false).
		Label(func() string { return v.editorLabel("Label") })
	mount.IgnoreInheritedRepeat(el)
	v.input = el
	if v.revealCaret {
		v.revealCaret = false
		readers.Untrack(func() {
			_, caret := doc.Selection()
			if caret > 0 {
				doc.ScrollToParagraph(doc.Text().Slice(0, caret).ParagraphCount()-1, 0)
			}
		})
	}
	clearMark()
	finish := func(commit bool) {
		if !pending || v.doc != doc {
			return
		}
		if commit && doc.Version() == markedVer {
			committing = true
			// Stay within the editor so host blur handlers see only the
			// final result of the command, never the intermediate mark.
			v.body.TabStop(false).Focus(ui.FocusOptions{PreventScroll: true})
			el.Focus(ui.FocusOptions{PreventScroll: true})
			committing = false
			clearMark()
			return
		}
		pending = false
		if doc.Version() == markedVer {
			// A replacement can join a previous commit and erase redo.
			// Only reload if it changed text, since SetText clears history.
			if !doc.Text().Same(originalText) {
				doc.SetText(originalText)
			}
			doc.SetSelection(anchor, caret)
		} else {
			// Host edits need not move the caret. Drop the virtual mark
			// explicitly before blur can insert it into the host's edit.
			doc.SetSelection(doc.Selection())
		}
		clearMark()
		v.changed()
	}
	v.finishRich = finish
	settle := func() {
		if pending && !committing {
			clearMark()
			v.changed()
		}
	}
	// Native selection commands and host edits can bypass ObserveInput.
	readers.WatchFunc(func() bool {
		active := mark.Get()
		if active {
			doc.Selection()
		}
		return active
	}, func(active, prev bool) {
		if !active || !prev || !pending || committing {
			return
		}
		if doc.Version() != markedVer {
			finish(false)
		} else if marking {
			marking = false
		} else {
			settle()
		}
	}, nil)
	ui.OnCleanup(func() {
		v.flushChange()
		finish(false)
		if v.input == el {
			v.finishRich = nil
			v.input = ui.Element{}
		}
		el = ui.Element{}
		doc = nil
	})
	el.OnFocusLeave(func() {
		v.flushChange()
		settle()
	})
	var endOnRelease bool
	mount.ObserveInput(el, func(ev ui.InputEvent) {
		// A native replacement can send an empty mark immediately before
		// the committed text. Let that edit replace the pending deletion.
		if ev.Kind != ui.InputText || !mergeText {
			v.flushChange()
		}
		mergeText = ev.Kind == ui.InputCompose && ev.Text == "" && pending
		coalesce = false
		if ev.Kind != ui.InputCompose {
			marking = false
		}
		if ev.Kind == ui.InputText {
			switch ev.Text {
			case " ", "*", "_", "~", "`":
				coalesce = true
			}
		}
		switch ev.Kind {
		case ui.InputCompose, ui.InputText:
			endOnRelease = false
			if ev.Kind == ui.InputCompose && ev.Text != "" && !cfg.readOnly && el.Focused() && live() {
				if !mark.Peek() {
					originalText, markedVer = doc.Text(), doc.Version()
					anchor, caret = doc.Selection()
					if v.o.OnChange != nil {
						v.richBefore = new(v.Markdown())
					}
				}
				// Purely virtual marks publish no document change, and the
				// native client exposes no marked range to the view.
				if !marking {
					marking = true
					ui.Current().Post(func() { marking = false })
				}
				pending = true
				mark.Set(true)
			} else if pending {
				clearMark()
				if v.richBefore != nil {
					// Empty marks can also precede a commit. Flush on the
					// next input or departure if either beats the posted turn.
					md := new(v.Markdown())
					v.pendingChange = md
					ui.Current().Post(func() {
						if v.pendingChange == md {
							v.flushChange()
						}
					})
				}
			}
		case ui.InputPointerDown:
			pressed = ev.Button == 0
			endOnRelease = pressed && pending
		case ui.InputPointerUp, ui.InputKeyUp:
			if ev.Kind == ui.InputPointerUp {
				hit = ev.Button == 0 && !ev.Canceled
			}
			if endOnRelease {
				endOnRelease = false
				settle()
			}
		case ui.InputKeyDown:
			// Navigation commits even at a boundary where the caret stays put.
			switch ev.Key {
			case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyBackspace, ui.KeyDelete:
				endOnRelease = pending
			}
			// The native read-only client consumes Undo without editing.
			// Send this key up the normal host chain, then restore focus
			// only if the host hasn't moved it elsewhere.
			if cfg.readOnly && ev.Key == ui.KeyZ && ev.Mods&^ui.Shift == ui.Cmd && el.Focused() {
				v.body.TabStop(false).Focus(ui.FocusOptions{PreventScroll: true})
				if ctx := v.ctx(); ctx != nil {
					ctx.Post(func() {
						if live() && v.body.Focused() {
							el.Focus(ui.FocusOptions{PreventScroll: true})
						}
					})
				}
			}
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		open = false
		switch ev.Kind {
		case ui.PointerPress:
			pressEpoch = v.epoch
			pressed, hit = ev.Button == 0, false
		case ui.PointerRelease:
			open, pressed, hit = pressed && hit && ev.Button == 0, false, false
		case ui.PointerCancel:
			pressed, hit = false, false
		}
	})
}

func (v *view) edit(fn func(*richtext.Document)) {
	if !v.available() || v.readOnlyPeek() || v.Mode() != ModeRich {
		return
	}
	doc := v.doc
	before := doc.Version()
	if v.finishRich != nil {
		v.finishRich(true)
	}
	fn(doc)
	if v.doc != doc || v.Mode() != ModeRich || !v.available() {
		return
	}
	if v.input.Valid() && !v.input.Focused() {
		v.input.Focus()
	}
	if v.doc == doc && doc.Version() != before {
		v.changed()
	}
}
