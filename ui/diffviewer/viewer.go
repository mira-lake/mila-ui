package diffviewer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures a retained comparison. Each non-nil Func supplies the
// corresponding live value. CopyNew exports the current normalized New text.
// Actions builds a slot for host commands in the header.
type Options struct {
	Title, OldTitle, NewTitle                 string
	Height                                    float32
	Style                                     codeblock.CodeStyle
	ColorMode                                 codeblock.CodeColorMode
	Theme                                     *editor.Theme
	Controls, CopyNew, HideHeader, HideStatus bool
	// Frameless omits the card border and rounding in continuous file streams.
	Frameless bool
	// ShowScopeContext shows the enclosing scope of a uniquely identified
	// collapsed gap. Partly expanded and ambiguous gaps omit the hint.
	ShowScopeContext bool
	// ReduceMotion suppresses optional transitions in addition to window preferences.
	ReduceMotion bool
	Disabled     bool
	Actions      func()

	TitleFunc, OldTitleFunc, NewTitleFunc func() string
	HeightFunc                            func() float32
	StyleFunc                             func() codeblock.CodeStyle
	ColorModeFunc                         func() codeblock.CodeColorMode
	ThemeFunc                             func() *editor.Theme
	ControlsFunc, CopyNewFunc             func() bool
	HideHeaderFunc, HideStatusFunc        func() bool
	FramelessFunc, ShowScopeContextFunc   func() bool
	ReduceMotionFunc, DisabledFunc        func() bool

	// Advance RevisionFunc after changing native fields, annotations or buffer
	// pointers. Ordinary edits through either Buffer are observed directly.
	RevisionFunc func() uint64
	// LayoutFunc controls the split/unified choice. With it, the toolbar
	// proposes changes to OnLayoutChange and reads back the host's decision.
	// Without it, the toolbar writes DiffState.Layout before notifying the host.
	LayoutFunc     func() editor.DiffLayout
	OnLayoutChange func(editor.DiffLayout)
	EditableFunc   func() bool
}

type panes struct {
	old, new *editor.Buffer
	layout   editor.DiffLayout
}
type viewConfig struct {
	panes
	revision                                               uint64
	editable, wrap, noNumbers, expanded, fit, noBackground bool
	indicators                                             editor.DiffIndicators
}
type observation struct {
	old, new                   *editor.Buffer
	oldVersion, newVersion     uint64
	comparing, editable, empty bool
}
type viewer struct {
	c              *ui.Context
	d              *editor.DiffState
	o              Options
	root, stage    ui.Element
	notes          ui.Element
	host           *paintutil.HostProbe
	config         *ui.Signal[viewConfig]
	changes        *ui.Signal[uint64]
	app            *ui.Memo[*appearance]
	observed       *ui.Memo[*observation]
	stats          diffviewercore.StatsCache
	scope          diffviewercore.ScopeHintCache
	scopeHunks     []diffviewercore.Hunk
	expansion      *ui.Signal[uint64]
	annHeights     map[diffviewercore.AnnotationKey]float64
	splitWord      diffviewercore.SplitWordCache
	gutterBands    []diffviewercore.GutterBand
	fillerStripes  [][2][2]float32
	wordHighlights []diffviewercore.SplitWordHighlight
	nav            *ui.Signal[diffviewercore.HunkNav]
	panels         panels
	composing      bool
	hunk           hunkOverlay
	release        func()
}

func (v *viewer) controls() bool   { return readers.Resolve(v.o.Controls, v.o.ControlsFunc) }
func (v *viewer) hideStatus() bool { return readers.Resolve(v.o.HideStatus, v.o.HideStatusFunc) }
func (v *viewer) reduced() bool    { return readers.Resolve(v.o.ReduceMotion, v.o.ReduceMotionFunc) }
func (v *viewer) height() float32 {
	return diffviewercore.ResolveViewerHeight(readers.Resolve(v.o.Height, v.o.HeightFunc))
}

func (v *viewer) snapshot() viewConfig {
	v.changes.Get()
	d, o := v.d, v.o
	rev := readers.Resolve(0, o.RevisionFunc)
	return viewConfig{
		panes: panes{d.Old, d.New, readers.Resolve(d.Layout, o.LayoutFunc)}, revision: rev,
		editable: readers.Resolve(d.Editable, o.EditableFunc), wrap: d.Wrap, noNumbers: d.NoLineNumbers,
		expanded: d.ExpandUnchanged, fit: d.FitContent, noBackground: d.NoBackground, indicators: d.Indicators,
	}
}

func (v *viewer) publish() { v.changes.Set(v.changes.Peek() + 1) }

func (v *viewer) configure(next viewConfig, refresh bool) {
	d := v.d
	if next.old == nil {
		next.old = editor.NewBuffer("")
	}
	if next.new == nil {
		next.new = editor.NewBuffer("")
	}
	d.Old, d.New, d.Layout, d.Editable = next.old, next.new, next.layout, next.editable
	prev := v.config.Peek()
	if prev.old != next.old || prev.new != next.new {
		v.stats.Reset()
		v.splitWord.Reset()
		v.scope = diffviewercore.ScopeHintCache{}
		v.scopeHunks = nil
		if prev.old != nil {
			// End the old input session before the native client can receive
			// a late commit against its replacement buffer.
			if v.composing && v.stage.FocusWithin() {
				v.stage.Focus(ui.FocusOptions{PreventScroll: true})
			}
			v.composing = false
			d.SetSelectedLines(editor.DiffLineRange{}, false)
			d.SetScrollY(0)
		}
	}
	v.config.Set(next)
	if prev.old != nil && refresh {
		d.Refresh()
	}
}

func (v *viewer) observe() observation {
	v.changes.Get()
	cfg := v.config.Get()
	d := v.d
	comparing := d.Comparing()
	return observation{d.Old, d.New, d.Old.Version(), d.New.Version(), comparing, cfg.editable, d.Old.Len() == 0 && d.New.Len() == 0 && !comparing}
}

func (v *viewer) statsNow() diffviewercore.StatsCache {
	ob := v.observed.Get()
	if ob.comparing {
		v.stats.MarkComparing()
	} else if v.stats.NeedsUpdate(ob.oldVersion, ob.newVersion, ob.editable) {
		hunks := copyHunks(v.stats.Hunks, v.d.Hunks())
		added, deleted := v.d.Stats()
		v.stats.Commit(ob.oldVersion, ob.newVersion, ob.editable, hunks, added, deleted)
	}
	return v.stats
}

// DiffViewer mounts native editors and returns the enclosing comparison
// including its tools and status. Keep one non-nil DiffState per mounted
// comparison. To switch states, key a ui.DynamicOn by the state pointer.
// Configure renderers before mounting. Default renderers and font family
// stay installed until unmount. Buffer changes preserve native undo and
// reset the viewport and line selection when a buffer is replaced.
func DiffViewer(d *editor.DiffState, o Options) ui.Element {
	return mountViewer(d, o, nil)
}

func mountViewer(d *editor.DiffState, o Options, preview *readOnlyPreview) ui.Element {
	if d == nil {
		panic("diffviewer: DiffViewer requires a non-nil *editor.DiffState")
	}
	c := ui.Current()
	v := &viewer{
		c: c, d: d, o: o,
		config: ui.NewSignal(viewConfig{}), changes: ui.NewSignal(uint64(0)),
		expansion: ui.NewSignal(uint64(0)), nav: ui.NewSignal(diffviewercore.HunkNav{}),
	}
	v.root = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	hidden := c.WindowHidden()
	v.panels.init()
	v.host = paintutil.NewHostProbe(false, nil, nil)
	v.host.Attach(v.root)
	readers.WatchSnapshot(v.snapshot, func(n, _ viewConfig) {
		// A preview knows exactly which native fields it copied. Keep
		// the new revision for input ownership even when only a renderer
		// changed and the native parts need no new layout.
		refresh := true
		if preview != nil {
			refresh, preview.dirty = preview.dirty, false
		}
		v.configure(n, refresh)
	})
	v.observed = ui.NewMemoFunc(func() *observation { return new(v.observe()) }, func(a, b *observation) bool { return *a == *b })
	v.app = v.appearance()
	v.root.Children(func() {
		theme.WithAppearance(func() *theme.Appearance { return &v.app.Get().face }, func() {
			frame := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip), theme.Style(func(tok *theme.Tokens) s.Attr {
				if readers.Resolve(o.Frameless, o.FramelessFunc) {
					return s.Attr{}
				}
				return s.Of(s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Base), s.Radius(tok.Radius.Card))
			})).Disabled(func() bool { return hidden.Get() || readers.Resolve(o.Disabled, o.DisabledFunc) })
			frame.Children(func() {
				ui.Show(func() bool { return !readers.Resolve(o.HideHeader, o.HideHeaderFunc) }, v.header)
				// Mount the native comparison before the toolbar reads its stats.
				tools := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
				v.install()
				v.stage = ui.Column().TabStop(false).Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip), s.Dynamic(func() s.Attr {
					if v.config.Get().fit {
						return s.Attr{}
					}
					return s.Height(v.height())
				}))
				// The stage sees a press before the native grip takes capture.
				var auxiliary bool
				v.stage.ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputKeyDown && (ev.Key == ui.KeyLeft || ev.Key == ui.KeyRight) && v.notes.Valid() {
						v.notes.Relayout()
					}
					if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputPointerUp {
						auxiliary = ev.Kind == ui.InputPointerDown && ev.Button != 0
					}
				})
				v.stage.Children(func() {
					mount.Keyed(func() panes { return v.config.Get().panes }, func(_ panes) {
						var input ui.Element
						readers.Untrack(func() { input = editor.DiffView(d) })
						input.Style(s.Width(s.Fill), s.MinWidth(0), s.Dynamic(func() s.Attr {
							if v.config.Get().fit {
								return s.Attr{}
							}
							return s.Of(s.Height(s.Fill), s.MinHeight(0), s.Shrink(1))
						}))
						v.bindPanels(input)
						v.paintGutter(input)
						if d.Layout == editor.DiffSplit {
							v.guardGrip(input, &auxiliary)
							v.fileNotes(input)
						}
					})
					ui.Show(func() bool { return v.observed.Get().empty }, v.empty)
					v.hunkBar()
				})
				tools.Children(func() { ui.Show(v.controls, v.toolbar) })
				ui.Show(func() bool { return !v.hideStatus() }, v.status)
			})
		}).Style(s.Width(s.Fill), s.MinWidth(0))
	})
	return v.root
}

func toCoreSide(s editor.DiffSide) diffviewercore.Side {
	if s == editor.DiffNew {
		return diffviewercore.SideNew
	}
	return diffviewercore.SideOld
}

func fromCoreSide(s diffviewercore.Side) editor.DiffSide {
	if s == diffviewercore.SideNew {
		return editor.DiffNew
	}
	return editor.DiffOld
}

func toCoreLayout(l editor.DiffLayout) diffviewercore.Layout {
	if l == editor.DiffUnified {
		return diffviewercore.LayoutUnified
	}
	return diffviewercore.LayoutSplit
}

func toCoreIndicators(ind editor.DiffIndicators) diffviewercore.Indicators {
	if ind == editor.DiffBars {
		return diffviewercore.IndicatorsBars
	}
	return diffviewercore.IndicatorsClassic
}

func toCoreInline(in editor.DiffInline) diffviewercore.InlineMode {
	switch in {
	case editor.DiffInlineChar:
		return diffviewercore.InlineChar
	case editor.DiffInlineNone:
		return diffviewercore.InlineNone
	default:
		return diffviewercore.InlineWord
	}
}

func toCoreHunk(h editor.DiffHunk) diffviewercore.Hunk {
	return diffviewercore.Hunk{
		OldStart: h.OldStart,
		OldEnd:   h.OldEnd,
		NewStart: h.NewStart,
		NewEnd:   h.NewEnd,
	}
}

func copyHunks(dst []diffviewercore.Hunk, src []editor.DiffHunk) []diffviewercore.Hunk {
	if cap(dst) < len(src) {
		dst = make([]diffviewercore.Hunk, len(src))
	} else {
		dst = dst[:len(src)]
	}
	for i, h := range src {
		dst[i] = toCoreHunk(h)
	}
	return dst
}

func toCoreRect(r ui.Rect) diffviewercore.Rect {
	return diffviewercore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func fromCoreRect(r diffviewercore.Rect) ui.Rect {
	return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}
