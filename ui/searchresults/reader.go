package searchresults

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Preview belongs to one immutable source snapshot. Height and Active are
// reactive bindings. Reveal returns zero while inactive and otherwise the
// current selection serial, suitable for FadePreview.
type Preview struct {
	// Document is the immutable source snapshot displayed by this preview reader.
	Document *Document
	// Height reads the allocated preview viewport height in DIPs.
	Height prop.Float32
	// Active reports whether this document preview is currently visible and selected.
	Active func() bool
	// Reveal returns zero while inactive or the current selection serial when active.
	Reveal func() uint64
	state  *State
}

// OnReveal registers the reader's selection handler. Call it once at mount.
// It runs fn once per active selection, including an explicit choice
// of the same hit. Returning to a hidden reader preserves manual selection
// and scrolling. Use Result.Match for full-source byte offsets.
func (p Preview) OnReveal(fn func(Result)) {
	if fn == nil {
		return
	}
	st := p.state
	ui.Watch(p.Reveal, func(serial, _ uint64) {
		if serial == 0 || serial == st.revealed {
			return
		}
		if r, ok := st.Selected(); ok && r.document == p.Document && st.serial == serial {
			st.revealed = serial
			fn(r)
		}
	})
}

func (v *panelView) current() bool {
	return v.displayed != 0 && v.displayed == v.state.selection().serial && v.available()
}

func (v *panelView) open() {
	if v.options.OnOpen != nil && v.current() {
		v.options.OnOpen(v.state.results[v.state.selected])
	}
}

func (v *panelView) enter() {
	target := v.state.selection()
	if target.hit.document == nil || !v.available() {
		return
	}
	v.preview.Set(true)
	ui.Flush()
	if v.state.selection() != target || !v.available() {
		return
	}
	if reader := v.readers[target.hit.document]; reader.Valid() {
		reader.Focus()
	} else {
		v.backButton.Focus()
	}
}

func (v *panelView) escapePreview() {
	if v.available() {
		v.escape.Take()
		v.focusList(true)
	}
}

func (v *panelView) back() {
	if !v.available() {
		return
	}
	v.focusList(true)
}

// Local navigation can browse partial batches as they arrive.
func (v *panelView) focusList(allowLoading bool) {
	v.preview.Set(false)
	ui.Flush()
	if v.state.canFocusResults(allowLoading) {
		v.list.Focus()
	} else {
		v.state.input.Focus()
	}
}

func (v *panelView) watchNavigation() {
	c := ui.Current()
	readers.WatchUint64(func() uint64 {
		v.state.track()
		var searchGen uint64
		if v.state.searchID != nil {
			searchGen = v.state.searchGen
		}
		var bits uint64
		if v.narrow() {
			bits |= 2
		}
		if v.hasHit() {
			bits |= 1
		}
		return (searchGen << 2) | bits
	}, func(next, prev uint64) {
		focused := v.right.Valid() && v.right.FocusWithin()
		nextValid := next&1 != 0
		nextNarrow := next&2 != 0
		prevNarrow := prev&2 != 0
		nextSearch := next >> 2
		prevSearch := prev >> 2
		switch {
		case !nextValid:
			v.preview.Set(false)
			if focused || v.list.Valid() && v.list.FocusWithin() {
				v.state.input.Focus()
			}
		case nextSearch != prevSearch:
			v.preview.Set(false)
			if focused && nextNarrow {
				c.Post(func() {
					if v.state.panel != v || !v.root.Valid() || !v.available() {
						return
					}
					if ui.Untrack(c.FocusInOverlay) || ui.Untrack(c.Root().FocusWithin) {
						return
					}
					if !v.reading() && v.state.canFocusResults(true) && v.list.Valid() {
						v.list.Focus()
						if ui.Untrack(v.list.Focused) {
							return
						}
					}
					if v.state.input.Valid() {
						v.state.input.Focus()
					}
				})
			}
		case prevNarrow && !nextNarrow && v.options.Preview != nil && v.backButton.Focused():
			reader := v.readers[v.selDoc.Peek()]
			reader.Focus()
			if !reader.Focused() {
				// The list may still be hidden until the wide layout is applied.
				// Leave any focus acquired in the meantime alone.
				c.Post(func() {
					if v.current() && !v.narrow() && !ui.Untrack(c.FocusInOverlay) && !ui.Untrack(c.Root().FocusWithin) {
						v.list.Focus()
					}
				})
			}
		case nextNarrow && !prevNarrow:
			v.preview.Set(focused)
		}
	})
}

func (v *panelView) reader() {
	v.right = ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Overflow(s.Clip)).Hidden(func() bool { return v.narrow() && !v.preview.Get() })
	v.right.OnShortcut(0, ui.KeyEscape, func() { v.escapePreview() }).OnShortcut(ui.Alt, ui.KeyEnter, func() { v.open() })
	v.right.Children(func() {
		ui.Row().Hidden(func() bool { return !v.hasHit() }).Style(v.barStyle(readerToolsHeight, 0, 6)).Children(func() { v.tools() })
		if v.options.Preview != nil {
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Padding(readerPadding)).Children(func() { v.previews() })
		}
	})
}

func (v *panelView) tools() {
	st := v.state
	selectionAction := func() activation {
		return activation{serial: v.displayed, blocked: !v.current()}
	}
	separator := func() {
		ui.Box().Style(s.Size(1, 14), s.NoShrink(true), s.Background(func() s.Color { return v.divider() }))
	}
	hideBack := func() bool { return !v.narrow() && v.options.Preview != nil }
	v.backButton = button.Button(v.label("Back"), button.Options{Style: v.buttonStyle(button.Quiet)}).Hidden(hideBack).OnKey(mount.RepeatActivation)
	v.action(v.backButton, selectionAction, func(int) { v.back() })
	ui.Show(func() bool { return !hideBack() }, separator)
	ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
		ui.DynamicOn(func() *Document { return v.selDoc.Get() }, func(d *Document) {
			if d == nil {
				return
			}
			path := d.path
			if path == "" {
				path = d.title
			}
			v.fileIcon(d.iconName)
			ui.Text(path).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.FontWeight(500),
				s.SingleLine(true),
				s.Ellipsis("…"),
				paintutil.CaptionSize(v.tokens),
				paintutil.PrimaryText(v.tokens),
			).Tooltip(path)
		})
	})
	ui.Text(func() string {
		st.track()
		return fmt.Sprintf("%d / %d", st.selected+1, len(st.results))
	}).Style(v.positionStyle(), s.Padding(0, 4))
	for _, step := range []int{-1, 1} {
		name, glyph := "Next", icons.ChevronDown()
		if step < 0 {
			name, glyph = "Previous", icons.ChevronUp()
		}
		disabled := func() bool {
			st.track()
			return !v.hasHit() || st.selected+step < 0 || st.selected+step >= len(st.results)
		}
		b := button.IconButton(v.label(name), glyph, v.buttonStyle(button.Quiet)).Style(s.Size(24)).KeepFocus().Disabled(disabled)
		v.action(b, selectionAction, func(int) {
			if !disabled() {
				st.selectIndex(st.selected + step)
				v.enter()
			}
		})
	}
	if v.options.OnOpen != nil {
		separator()
		b := button.Button(v.label("Open"), button.Options{Style: v.buttonStyle(button.Neutral)})
		v.action(b, selectionAction, func(int) { v.open() })
	}
}

// The original snapshot distinguishes retained editors. Automation gets only
// a bounded identifier, never the document's text, title or path.
type previewKey struct{ document *Document }

// String returns the compact key shown in the automation tree.
func (k previewKey) String() string {
	if k.document == nil {
		return "preview-empty"
	}
	return keyutil.HashKey("preview-", k.document.id, k.document.version)
}

// Mount only visited documents. Keep their native nodes as the user moves
// between hits, evicting snapshots when a new batch drops or replaces them.
func (v *panelView) previews() {
	var transfer *Document
	visited := make(map[string]*Document)
	var order []string
	// Publish even when the order stays the same but a snapshot is replaced.
	docs := ui.NewSignalFunc([]string(nil), nil)
	type previewSnap struct {
		batch uint64
		doc   *Document
	}
	readers.WatchAny(func() any {
		return previewSnap{batch: v.batch.Get(), doc: v.selDoc.Get()}
	}, func(nextRaw, prevRaw any) {
		next := nextRaw.(previewSnap)
		var prev previewSnap
		if prevRaw != nil {
			prev = prevRaw.(previewSnap)
		}
		nowBatch, nowDoc := next.batch, next.doc
		prevBatch, prevDoc := prev.batch, prev.doc
		// Transfer only direct reader focus, after the replacement is
		// mounted and its Hidden binding has been applied.
		transfer = nil
		if nowDoc != prevDoc && v.readers[prevDoc].Focused() {
			transfer = nowDoc
		}
		if nowBatch != prevBatch {
			// Only a new result batch can invalidate existing readers.
			old := order
			order = nil
			for _, key := range old {
				d := visited[key]
				if i, ok := v.state.byDocument[d.id]; ok && v.state.results[i].document == d {
					order = append(order, key)
				} else {
					delete(visited, key)
				}
			}
		} else if _, mounted := v.readers[nowDoc]; nowDoc == nil || mounted {
			return
		}
		if nowDoc != nil {
			key := previewKey{nowDoc}.String()
			if visited[key] == nil {
				order = append(order, key)
				visited[key] = nowDoc
			}
		}
		// Within a batch only append past the end of the published prefix.
		docs.Set(slices.Clip(order))
	})
	ui.For(func() []string { return docs.Get() }, func(k string) string { return k }, func(k string) {
		// Distinct snapshots can have the same public ID and version.
		ui.DynamicOn(func() *Document {
			docs.Get()
			return visited[k]
		}, func(d *Document) {
			if d == nil {
				return
			}
			selected := func() bool { return v.selDoc.Get() == d }
			active := func() bool {
				return selected() && (!v.narrow() || v.preview.Get()) && v.gate.Get().CanAct()
			}
			reveal := func() uint64 {
				if !active() {
					return 0
				}
				return v.selSerial.Get()
			}
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Hidden(func() bool { return !selected() }).Children(func() {
				reader := v.options.Preview(Preview{
					Document: d,
					Height:   func() float32 { return v.readGeo().content },
					Active:   active,
					Reveal:   reveal,
					state:    v.state,
				})
				v.readers[d] = reader
				if reader.Valid() {
					ui.Watch(selected, func(on, _ bool) {
						if on && transfer == d && active() && v.available() {
							transfer = nil
							reader.Focus()
						}
					})
					// The native editor otherwise collapses the highlighted range
					// before Escape reaches the panel. Leave nested controls alone.
					reader.OnKey(func(k ui.KeyEvent) bool {
						if k.Key == ui.KeyEscape && k.Mods == 0 && reader.Focused() {
							v.escapePreview()
							return true
						}
						return false
					})
				}
				ui.OnCleanup(func() { delete(v.readers, d) })
			})
		})
	})
}
