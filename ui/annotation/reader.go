package annotation

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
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
// Passing a nil state retires any prior mounted state and returns an empty element.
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
	current := s.core.SyncDocument(d.coreDoc())
	if current && s.doc != d {
		s.doc = d
	}
	if current || (!s.core.IsDiffView() && s.diff.to != d) {
		s.diff = revisionDiff{}
	}
	noticeVisible := !current && !c.WindowHidden() && root.Bounds().H > 0
	if s.core.SetReaderNoticeVisible(noticeVisible) {
		c.After(0)
	}
	s.labels(c)

	size, height := annotationcore.NormalizeTypography(o.FontSize, o.LineHeight)
	tok := theme.TokensOf(c)
	available := current && !o.ReadOnly && !root.IsDisabled() && !c.WindowHidden()
	root.Children(func() {
		if !current {
			renderRevisionBar(c, s, o)
		}
		scope := ui.Column(c.Key("ann-scope-" + s.stateID())).FillWidth().MinWidth(0).Gap(14).Selectable().Bind(&s.reader).Description(o.Label)
		if tok.Traits.StrokeElevation {
			scope.Padding(14).Radius(tok.Radius.Card).Border(theme.BorderWidthBase, tok.Border.Hairline)
		}
		if available {
			capture := func() { s.core.RequestCapture() }
			scope.OnShortcut(ui.Ctrl, ui.KeyK, capture).OnShortcut(ui.Super, ui.KeyK, capture)
			// Observe the selection region so a drag can end in the space
			// between paragraphs. Marker presses and native copy menus do
			// not collect the source selection left by an earlier gesture.
			scope.ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
					s.core.ClearClick()
				}
				if ev.Kind != ui.InputPointerUp || ev.Button != 0 || ev.Canceled ||
					!s.reader.FocusWithin(c) || s.reader.Focused(c) {
					return
				}
				for _, note := range s.core.NoteRecords() {
					if u := s.noteUI[note.ID]; u != nil && u.marker.Focused(c) {
						return
					}
				}
				capture()
			})
		}
		clickNotes := s.core.TakeReadyClick()
		wasCapture := s.core.TakeCapture()
		if wasCapture || len(clickNotes) > 0 {
			parts := scope.SelectedTexts()
			if wasCapture && available && len(parts) > 0 {
				s.selectedScratch = s.selectedScratch[:0]
				for _, part := range parts {
					id, found := s.ids[part.ID]
					s.selectedScratch = append(s.selectedScratch, annotationcore.SelectedSpan{
						ParagraphID: id,
						Found:       found,
						Text:        part.Text,
						Start:       part.Start,
						End:         part.End,
					})
				}
				rng, ok := d.coreDoc().ResolveSelection(s.selectedScratch)
				clear(s.selectedScratch)
				s.selectedScratch = s.selectedScratch[:0]
				if ok {
					_ = s.Select(d, fromCoreRange(rng))
				}
			} else if len(clickNotes) > 0 && len(parts) == 0 && current && !root.IsDisabled() && !c.WindowHidden() {
				clicked := clickNotes
				doc := d
				onLocate := o.OnLocate
				mount.ScheduleAction(c, "annotation-highlight-click", func() {
					if c.WindowHidden() || root.IsDisabled() || !s.core.SameDocument(doc.coreDoc()) {
						return
					}
					if id := s.core.PickNoteClick(clicked); id != 0 {
						if note, ok := s.core.NoteByID(id); ok && s.LocateNote(id) {
							if onLocate != nil {
								onLocate(fromCoreNote(note))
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
		if available && s.core.HasOpenSelection() {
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
		nPara := d.coreDoc().ParagraphCount()
		if s.ids == nil {
			s.ids = make(map[uint64]string, nPara)
		} else {
			clear(s.ids)
		}
		env := &paragraphActionEnv{state: s, onLocate: o.OnLocate}
		view := paragraphRenderer{
			state:      s,
			doc:        d,
			env:        env,
			current:    current,
			compact:    readerWidth(c, root, 0) < 480,
			size:       size,
			lineHeight: height,
			options:    o,
			onTab:      enterInput,
		}
		scope.Children(func() {
			if !current && s.core.IsDiffView() {
				renderRevisionDiff(c, s, d, size, height)
				return
			}
			coreDoc := d.coreDoc()
			for i := range nPara {
				p := coreDoc.Paragraph(i)
				if part := view.render(c.Key(annotationSafeKey("ann-p-", p.ID)), p, i, tok); part.Valid() {
					anchor = part
				}
			}
		})
		if !s.core.HasOpenSelection() || !editorAvailable() {
			s.editor.CancelFocus()
			// A freshly created inline draft span has zero bounds until its
			// first layout commits; preserve the one-shot focus request so it
			// fires once the floating popover mounts on the next frame.
			awaitingAnchor := available && !root.IsDisabled() && s.core.HasOpenSelection() &&
				!o.Embedded && anchor.Valid() && anchor.LayoutBounds().H == 0
			if !awaitingAnchor {
				s.core.ClearFocusInput()
			}
			return
		}
		bar := func() { selectionInput(c, s, o, editorAvailable) }
		if o.Embedded {
			ui.Column(c.Key("comment")).FillWidth().MinWidth(0).Gap(8).Padding(12).
				Background(tok.Surface.Base).Border(1, tok.Border.Base).Radius(tok.Radius.Card).Children(bar)
		} else {
			width := readerWidth(c, root, 24)
			panel := surface.PopoverWith(c.Key("ann-pop-"+strconv.FormatUint(scope.ID(), 16)), anchor, s.core.OpenPtr(), surface.PopoverOptions{
				Width:     min(360, width),
				MaxHeight: 226,
				Padding:   12,
				Gap:       8,
			}, bar)
			if panel.Valid() {
				if !motion.Reduced(c, o.ReduceMotion) {
					panel.Transition(ui.ElementTransition{Duration: theme.DurationFast, Height: true, Position: true, Enter: &ui.Motion{Opacity: .9, Y: 2}})
				}
				if panel.OverlayShortcut(0, ui.KeyEscape) && editorAvailable() {
					s.Cancel()
					s.reader.Focus(c)
				}
				if panel.Dismissed() && editorAvailable() {
					s.Cancel()
				}
			}
		}
	})
	return root
}

func (s *State) labels(c *ui.Context) {
	language := i18n.ResolveLocale(c)
	if s.labelsLanguage == language {
		return
	}
	records := s.core.NoteRecords()
	s.labelsLanguage, s.countLabel = language, strconv.Itoa(len(records))
	for i, note := range records {
		u := s.noteUIFor(note.ID)
		u.number = strconv.Itoa(i + 1)
		args := map[string]any{"number": i + 1}
		u.label = i18n.Text(c, "annotationNumber", args)
		u.cardLabel = i18n.Text(c, "annotationCard", args)
		u.openLabel = i18n.Text(c, "annotationOpenNote", args)
		u.sourceLabel = i18n.Text(c, "annotationLocateSource", args)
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
	if !s.core.MatchesLocation(id, source) || c.WindowHidden() || target.IsDisabled() {
		return
	}
	target.ScrollIntoView()
	if s.core.ConsumeLocationIfPlaced(id, source, target.Bounds().H > 0) {
		target.Focus()
		return
	}
	// A Hidden ancestor still builds the target, whose previous bounds can
	// be visible. Wait for the requested target's first visible layout.
	pending := s.core.BeginLocationPlacement()
	services := c.Services()
	target.DrawOver(func(_ *ui.Painter, bounds ui.Rect) {
		if bounds.H > 0 && s.core.MarkLocationPlaced(pending) {
			services.Invalidate()
		}
	})
}

func sourceChangedNotice(c *ui.Context) ui.Element {
	return surface.Banner(c, surface.BannerOptions{
		Tone:       surface.BannerNeutral,
		Message:    i18n.Text(c, "annotationChanged", nil),
		Borderless: true,
		Wrap:       true,
		Role:       ui.RoleStatus,
	}).FillWidth()
}
