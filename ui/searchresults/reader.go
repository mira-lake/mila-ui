package searchresults

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Preview belongs to one immutable source snapshot. Height and Active are
// reactive bindings. Reveal returns zero while inactive and otherwise the
// current selection serial, suitable for FadePreview.
type Preview struct {
	Document *Document
	Height   func() float32
	Active   func() bool
	Reveal   func() uint64
	state    *State
}

// OnReveal registers the reader's selection handler. Call it once at mount.
// It runs fn once per active selection, including an explicit choice
// of the same hit. Returning to a hidden reader preserves manual selection
// and scrolling. Use Result.Match for full-source byte offsets.
func (p Preview) OnReveal(fn func(Result)) {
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

func (v *panelView) back() {
	if !v.available() {
		return
	}
	v.preview.Set(false)
	ui.Flush()
	if _, ok := v.state.Selected(); ok {
		v.list.Focus()
	} else {
		v.state.input.Focus()
	}
}

func (v *panelView) watchNavigation() {
	type navigation struct {
		narrow bool
		search *byte
		valid  bool
	}
	readers.WatchSnapshot(func() navigation {
		v.state.track()
		return navigation{v.narrow(), v.state.searchID, v.hasHit()}
	}, func(next, prev navigation) {
		focused := v.right.Valid() && v.right.FocusWithin()
		switch {
		case !next.valid:
			v.preview.Set(false)
			if focused || v.list.Valid() && v.list.FocusWithin() {
				v.state.input.Focus()
			}
		case next.search != prev.search:
			v.preview.Set(false)
		case next.narrow && !prev.narrow:
			v.preview.Set(focused)
		}
	})
}

func (v *panelView) selectionAction() activation {
	return activation{serial: v.displayed, blocked: !v.current()}
}

func (v *panelView) reader() {
	v.right = ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Overflow(s.Clip)).Hidden(func() bool { return v.narrow() && !v.preview.Get() })
	v.right.OnShortcut(0, ui.KeyEscape, v.back).OnShortcut(ui.Alt, ui.KeyEnter, v.open)
	v.right.Children(func() {
		ui.Row().Hidden(func() bool { return !v.hasHit() }).Style(v.barStyle(readerToolsHeight, 0, 6)).Children(v.tools)
		if v.options.Preview != nil {
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Padding(readerPadding)).Children(v.previews)
		}
	})
}

func (v *panelView) tools() {
	st := v.state
	separator := func() { ui.Box().Style(s.Size(1, 14), s.NoShrink(true), s.Background(v.divider)) }
	hideBack := func() bool { return !v.narrow() && v.options.Preview != nil }
	v.backButton = button.Button(v.label("Back"), button.Options{Style: v.buttonStyle(button.Quiet)}).Hidden(hideBack)
	v.action(v.backButton, v.selectionAction, func(int) { v.back() })
	ui.Show(func() bool { return !hideBack() }, separator)
	ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
		ui.DynamicOn(func() *Document { return v.selected.Get().hit.document }, func(d *Document) {
			if d == nil {
				return
			}
			path := d.path
			if path == "" {
				path = d.title
			}
			v.fileIcon(d.iconName)
			ui.Text(path).Style(s.Grow(1), s.MinWidth(0), s.FontWeight(500), s.SingleLine(true), s.Ellipsis("…"), v.style(func(t *theme.Tokens) s.Attr {
				return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Primary))
			})).Tooltip(path)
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
		v.action(b, v.selectionAction, func(int) {
			if !disabled() {
				st.selectIndex(st.selected + step)
				v.enter()
			}
		})
	}
	if v.options.OnOpen != nil {
		separator()
		b := button.Button(v.label("Open"), button.Options{Style: v.buttonStyle(button.Neutral)})
		v.action(b, v.selectionAction, func(int) { v.open() })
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
	type location struct {
		batch uint64
		doc   *Document
	}
	readers.WatchSnapshot(func() location { return location{v.batch.Get(), v.selected.Get().hit.document} }, func(now, prev location) {
		// Transfer only direct reader focus, after the replacement is
		// mounted and its Hidden binding has been applied.
		transfer = nil
		if now.doc != prev.doc && v.readers[prev.doc].Focused() {
			transfer = now.doc
		}
		if now.batch != prev.batch {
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
		} else if _, mounted := v.readers[now.doc]; now.doc == nil || mounted {
			return
		}
		if now.doc != nil {
			key := previewKey{now.doc}.String()
			if visited[key] == nil {
				order = append(order, key)
				visited[key] = now.doc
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
			selected := func() bool { return v.selected.Get().hit.document == d }
			active := func() bool {
				return selected() && (!v.narrow() || v.preview.Get()) && !v.hidden.Get() && v.visible.Get()
			}
			reveal := func() uint64 {
				if !active() {
					return 0
				}
				return v.selected.Get().serial
			}
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Hidden(func() bool { return !selected() }).Children(func() {
				reader := v.options.Preview(Preview{Document: d, Height: func() float32 { return v.geo.Get().content }, Active: active, Reveal: reveal, state: v.state})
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
							v.back()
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
