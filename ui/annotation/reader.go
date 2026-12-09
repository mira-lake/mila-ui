package annotation

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"strconv"
)

// ReaderOptions controls annotation reading and collection. Embedded keeps the
// selection input in flow. ReadOnly keeps highlights, markers and native copying
// but prevents new comments. Selecting focuses the comment input so typing can
// begin immediately; press Escape to return focus to the reader, or Tab from
// the reader to re-enter an open draft. ReduceMotion also respects the system
// preference. OnLocate requests a host-owned review surface when a source
// marker or highlighted span is activated.
type ReaderOptions struct {
	Label                            string
	FontSize, LineHeight             float32
	Embedded, ReadOnly, ReduceMotion bool
	OnLocate                         func(Note)
}

type readerMountOwner struct{ state *State }

func retireReaderOwner(o readerMountOwner) {
	if o.state != nil {
		o.state.unmountReader()
	}
}

// Reader renders native selectable rich paragraphs, persistent range highlights
// and numbered margin markers. Paragraph text is never decorated with extra copy
// characters. Select with the pointer or Ctrl/Super+K after keyboard selection.
// A changed document leaves prior notes intact, disables capture and displays a
// source-change notice; Reset explicitly adopts a new source. Key before calling.
func Reader(c *ui.Context, s *State, d *Document, o ReaderOptions) ui.Element {
	if s == nil {
		sentinel := ui.Box(c).Absolute().Size(0, 0).Hidden(true).IgnoreInput(true).AccessHidden(true)
		mount.Bind(c, sentinel, "reader", readerMountOwner{}, retireReaderOwner)
		return ui.Element{}
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(12)
	mount.Bind(c, root, "reader", readerMountOwner{state: s}, retireReaderOwner)
	if d == nil {
		s.unmountReader()
		return root
	}
	current := s.document == nil || s.document.same(d)
	if current && s.document != d {
		s.document = d
		s.rebuild()
	}
	if current || (s.diffView != "diff" && s.diff.to != d) {
		s.diff = revisionDiff{}
	}
	noticeVisible := !current && !c.WindowHidden() && root.Bounds().H > 0
	if noticeVisible && !s.readerNoticeVisible {
		c.After(0)
	}
	s.readerNoticeVisible = noticeVisible
	s.labels(c)

	size, height := o.FontSize, o.LineHeight
	if !(size > 0 && size <= math.MaxFloat32) {
		size = 16
	}
	if !(height > 0 && height <= math.MaxFloat32) {
		height = 1.7
	}
	tok := theme.TokensOf(c)
	available := current && !o.ReadOnly && !root.IsDisabled() && !c.WindowHidden()
	root.Children(func() {
		if !current {
			renderRevisionBar(c, s, o)
		}
		scope := ui.Column(c.Key("ann-scope-" + s.stateID())).FillWidth().MinWidth(0).Gap(14).Selectable().Bind(&s.reader).Description(o.Label)
		if tok.Mode == theme.AppearanceBlack {
			scope.Padding(14).Radius(tok.Radius.Card).Border(theme.BorderWidthBase, tok.Border.Hairline)
		}
		if available {
			capture := func() { s.capture = true }
			scope.OnShortcut(ui.Ctrl, ui.KeyK, capture).OnShortcut(ui.Super, ui.KeyK, capture)
			// Observe the selection region so a drag can end in the space
			// between paragraphs. Marker presses and native copy menus do
			// not collect the source selection left by an earlier gesture.
			scope.ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
					s.clickPending = false
					s.clickNotes = nil
				}
				if ev.Kind != ui.InputPointerUp || ev.Button != 0 || ev.Canceled ||
					!s.reader.FocusWithin(c) || s.reader.Focused(c) {
					return
				}
				for i := range s.notes {
					if s.notes[i].marker.Focused(c) {
						return
					}
				}
				capture()
			})
		}
		clickNotes := s.clickReady
		s.clickReady = nil
		if s.capture || len(clickNotes) > 0 {
			wasCapture := s.capture
			s.capture = false
			parts := scope.SelectedTexts()
			if wasCapture && available && len(parts) > 0 {
				valid, last := true, -1
				for _, part := range parts {
					id, found := s.ids[part.ID]
					index := d.index[id]
					if !found || index <= last || d.paragraphs[index].text != part.Text {
						valid = false
						break
					}
					last = index
				}
				if valid {
					_ = s.Select(d, Range{Start: Position{Paragraph: s.ids[parts[0].ID], Offset: parts[0].Start},
						End: Position{Paragraph: s.ids[parts[len(parts)-1].ID], Offset: parts[len(parts)-1].End}})
				}
			} else if len(clickNotes) > 0 && len(parts) == 0 && current && !root.IsDisabled() && !c.WindowHidden() {
				clicked := clickNotes
				doc := d
				onLocate := o.OnLocate
				mount.ScheduleAction(c, "annotation-highlight-click", func() {
					if c.WindowHidden() || root.IsDisabled() || !s.document.same(doc) {
						return
					}
					if id := s.pickNoteClick(clicked); id != 0 {
						if note := s.note(id); note != nil && s.LocateNote(id) {
							if onLocate != nil {
								onLocate(note.Note)
							}
							c.After(0)
						}
					}
				})
			}
		}
		var anchor ui.Element
		editorAvailable := func() bool {
			return available && !root.IsDisabled() && (o.Embedded || anchor.Valid() && anchor.InView())
		}
		var enterInput func()
		if available && s.selection != nil && s.open {
			enterInput = func() {
				if editorAvailable() {
					s.editor.Focus(c)
				}
			}
			if s.reader.Focused(c) {
				scope.OnShortcut(0, ui.KeyTab, enterInput)
			}
			scope.OnShortcut(0, ui.KeyEscape, func() {
				if editorAvailable() {
					s.Cancel()
					s.reader.Focus(c)
				}
			})
		}
		if s.ids == nil {
			s.ids = make(map[uint64]string, len(d.paragraphs))
		} else {
			clear(s.ids)
		}
		view := paragraphRenderer{state: s, current: current, compact: readerWidth(c, root, 0) < 480,
			size: size, lineHeight: height, options: o, onTab: enterInput}
		scope.Children(func() {
			if !current && s.diffView == "diff" {
				renderRevisionDiff(c, s, d, size, height)
				return
			}
			for i, p := range d.paragraphs {
				if part := view.render(c.Key(annotationSafeKey("ann-p-", p.ID)), p, i, tok); part.Valid() {
					anchor = part
				}
			}
		})
		if s.selection == nil || !s.open || !editorAvailable() {
			s.editor.CancelFocus()
			// A freshly created inline draft span has zero bounds until its
			// first layout commits; preserve the one-shot focus request so it
			// fires once the floating popover mounts on the next frame.
			awaitingAnchor := available && !root.IsDisabled() && s.selection != nil && s.open &&
				!o.Embedded && anchor.Valid() && anchor.LayoutBounds().H == 0
			if !awaitingAnchor {
				s.focusInput = false
			}
			return
		}
		bar := func() { selectionInput(c, s, o, editorAvailable) }
		if o.Embedded {
			ui.Column(c.Key("comment")).FillWidth().MinWidth(0).Gap(8).Padding(12).
				Background(tok.Surface.Base).Border(1, tok.Border.Base).Radius(tok.Radius.Card).Children(bar)
		} else {
			panel := ui.PopoverBase(c.Key("ann-pop-"+strconv.FormatUint(scope.ID(), 16)), anchor, &s.open, func(panel ui.Element) {
				width := readerWidth(c, root, 24)
				surface.StylePopover(c, panel).Width(min(360, width)).Padding(12).Gap(8)
				if !motion.Reduced(c, o.ReduceMotion) {
					panel.Transition(ui.ElementTransition{Duration: theme.DurationFast, Height: true, Position: true, Enter: &ui.Motion{Opacity: .9, Y: 2}})
				}
				ui.Scroll(c.Key("input-scroll")).FillWidth().MaxHeight(200).MinHeight(0).Gap(8).Children(bar)
				if panel.OverlayShortcut(0, ui.KeyEscape) && editorAvailable() {
					s.Cancel()
					s.reader.Focus(c)
				}
			})
			if panel.Dismissed() && editorAvailable() {
				s.Cancel()
			}
		}
	})
	return root
}

func (s *State) labels(c *ui.Context) {
	language := c.Locale()
	if language == "" {
		language = "zh-Hans"
	}
	if s.labelsLanguage == language {
		return
	}
	s.labelsLanguage, s.countLabel = language, strconv.Itoa(len(s.notes))
	for i, note := range s.notes {
		note.number = strconv.Itoa(i + 1)
		args := map[string]any{"number": i + 1}
		note.label = i18n.Text(c, "annotationNumber", args)
		note.cardLabel = i18n.Text(c, "annotationCard", args)
		note.openLabel = i18n.Text(c, "annotationOpenNote", args)
		note.sourceLabel = i18n.Text(c, "annotationLocateSource", args)
	}
}

func readerWidth(c *ui.Context, root ui.Element, fallbackMargin float32) float32 {
	if width := root.Bounds().W; width > 0 {
		return width
	}
	width, _ := c.Size()
	return max(0, width-fallbackMargin)
}

func (s *State) revealNote(c *ui.Context, target ui.Element, id uint64, source bool) {
	request := s.location
	if request.id != id || request.source != source || c.WindowHidden() || target.IsDisabled() {
		return
	}
	target.ScrollIntoView()
	if request.placed && target.Bounds().H > 0 {
		target.Focus()
		s.location = noteLocation{}
		return
	}
	// A Hidden ancestor still builds the target, whose previous bounds can
	// be visible. Wait for the requested target's first visible layout.
	s.location.placed = false
	request.placed = false
	services := c.Services()
	target.DrawOver(func(_ *ui.Painter, bounds ui.Rect) {
		if bounds.H > 0 && s.location == request {
			s.location.placed = true
			services.Invalidate()
		}
	})
}

func sourceChangedNotice(c *ui.Context) {
	ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Start).Children(func() {
		ui.Icon(c, icons.Info()).Size(14, 14).TextColor(c.Theme().TextMuted)
		ui.Text(c, i18n.Text(c, "annotationChanged", nil)).Grow(1).MinWidth(0).FontSize(theme.TokensOf(c).Typography.Label).LineHeight(1.5).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
	})
}
