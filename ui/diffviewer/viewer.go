package diffviewer

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures a retained comparison. CopyNew exports the current
// normalized New text. Actions builds a slot for host commands in the header.
// Disable the viewer using native Element.Disabled on the returned element or
// an ancestor container, and configure reduced motion via theme.WithReducedMotion
// or motion.Adopt.
type Options struct {
	// Title sets the header title text. Nil uses the localized default.
	Title prop.Text
	// OldTitle sets the old-side label in the header version caption.
	OldTitle prop.Text
	// NewTitle sets the new-side label in the header version caption.
	NewTitle prop.Text
	// Height sets the diff viewport height in DIPs when positive.
	Height float32
	// Style selects the syntax color scheme for code panes.
	Style codeblock.CodeStyle
	// ColorMode pins light or dark mode for the comparison surface.
	ColorMode codeblock.CodeColorMode
	// Theme optionally overrides the native syntax palette.
	Theme *editor.Theme
	// Controls shows the toolbar with hunk navigation, layout, wrap, find, and go-to-line controls.
	Controls bool
	// CopyNew adds a toolbar button that exports the normalized New buffer text.
	CopyNew bool
	// HideHeader hides the header bar and version caption.
	HideHeader bool
	// HideStatus hides the bottom status bar.
	HideStatus bool
	// Frameless omits the card border and rounding in continuous file streams.
	Frameless bool
	// ShowScopeContext shows the enclosing scope of a uniquely identified
	// collapsed gap. Partly expanded and ambiguous gaps omit the hint.
	ShowScopeContext bool
	// Actions builds optional host commands in the header.
	Actions func()
	// Revision signals changes to native DiffState fields, annotations, or buffer
	// pointers. Ordinary edits through either Buffer are observed directly.
	Revision func() uint64
	// Layout controls the split/unified choice. When non-nil, the toolbar
	// proposes changes to OnLayoutChange and reads back the host's decision.
	// When nil, the toolbar writes DiffState.Layout before notifying the host.
	Layout func() editor.DiffLayout
	// OnLayoutChange runs when the user toggles split/unified layout from the toolbar.
	OnLayoutChange func(editor.DiffLayout)
	// Editable optionally controls whether the New buffer is editable; nil
	// preserves DiffState.Editable.
	Editable prop.Bool
}

type panes struct {
	old, new *editor.Buffer
	layout   editor.DiffLayout
}

type viewInput struct {
	panes
	revision                                                       uint64
	editable, original, connectors                                 bool
	wrap, noNumbers, expanded, fit, noBackground, ignoreWhitespace bool
	sideMinBits                                                    uint32
	fontFamily                                                     string
	indicators                                                     editor.DiffIndicators
}

// A writable original changes how the native comparison treats trailing
// newlines and whether the empty file has a line of its own.
func (v viewInput) comparesEditable() bool {
	return v.editable || v.original && v.layout == editor.DiffSplit
}

type viewConfig struct {
	viewInput
	gen, paneGen, layoutGen uint64
}

func sameViewConfig(a, b *viewConfig) bool {
	return a == b || (a != nil && b != nil && *a == *b)
}

func sameHunkNav(a, b *diffviewercore.HunkNav) bool {
	return a == b || (a != nil && b != nil && *a == *b)
}

type observation struct {
	gen                                          uint64
	old, new                                     *editor.Buffer
	oldVersion, newVersion                       uint64
	comparing, editable, empty, ignoreWhitespace bool
}

func (ob *observation) currentText(d *editor.DiffState) bool {
	return ob.old == d.Old && ob.new == d.New &&
		ob.oldVersion == d.Old.Version() && ob.newVersion == d.New.Version()
}

type viewer struct {
	c              *ui.Context
	d              *editor.DiffState
	o              Options
	preview        *readOnlyPreview
	root, stage    ui.Element
	notes, input   ui.Element
	patchLine      *ui.Signal[int]
	tokens         ui.Reader[*theme.Tokens]
	dis            *disabledTracker
	avail          *overlay.AvailabilityGate
	installedFont  string
	installed      bool
	resetOther     bool
	config         *ui.Signal[*viewConfig]
	cfgGen         uint64
	paneGen        uint64
	changes        *ui.Signal[uint64]
	app            *ui.Memo[*appearance]
	observed       *ui.Memo[*observation]
	stats          diffviewercore.StatsCache
	scope          diffviewercore.ScopeHintCache
	scopeIgnoreWS  bool
	expansion      *ui.Signal[uint64]
	annHeights     map[diffviewercore.AnnotationKey]float64
	annHeightsGen  uint64
	splitWord      diffviewercore.SplitWordCache
	textCache      *gutterTextCache
	gutterBands    []diffviewercore.GutterBand
	fillerStripes  [][2][2]float32
	wordHighlights []diffviewercore.SplitWordHighlight
	nav            *ui.Signal[*diffviewercore.HunkNav]
	panels         panels
	composing      bool
	composeSide    editor.DiffSide
	hunk           hunkOverlay
	release        func()
}

func (v *viewer) height() float32 {
	return diffviewercore.ResolveViewerHeight(v.o.Height)
}

func (v *viewer) snapshot() viewConfig {
	v.changes.Get()
	d, o := v.d, v.o
	var rev uint64
	if o.Revision != nil {
		rev = o.Revision()
	}
	layout := d.Layout
	if o.Layout != nil {
		layout = o.Layout()
	}
	editable := prop.BoolOr(o.Editable, d.Editable)
	return viewConfig{
		viewInput: viewInput{
			panes:            panes{d.Old, d.New, layout},
			revision:         rev,
			editable:         editable,
			original:         d.EditableOriginal,
			connectors:       d.Connectors,
			wrap:             d.Wrap,
			noNumbers:        d.NoLineNumbers,
			expanded:         d.ExpandUnchanged,
			fit:              d.FitContent,
			noBackground:     d.NoBackground,
			ignoreWhitespace: d.IgnoreWhitespace,
			sideMinBits:      math.Float32bits(d.SideMin),
			fontFamily:       d.Font.Family,
			indicators:       d.Indicators,
		},
	}
}

func (v *viewer) publish() { v.changes.Set(v.changes.Peek() + 1) }

// Split scrolling leaves the unified line anchor intact. Unified
// scrolling leaves the split offset intact.
func (v *viewer) resetComparison() {
	v.d.SetSelectedLines(editor.DiffLineRange{}, false)
	v.d.SetScrollY(0)
	v.resetOther = true
}

func (v *viewer) enterLayout() {
	if v.resetOther {
		v.resetOther = false
		// Resetting the scroll also cancels a pending GoToHunk.
		if v.d.ScrollY() == 0 && v.d.Cursor() == 0 {
			v.d.SetScrollY(0)
		}
	}
}

func (v *viewer) configure(next viewConfig, refresh bool) {
	d := v.d
	if next.old == nil {
		next.old = editor.NewBuffer("")
	}
	if next.new == nil {
		next.new = editor.NewBuffer("")
	}
	d.Old, d.New, d.Layout, d.Editable = next.old, next.new, next.layout, next.editable
	if v.app != nil {
		v.syncFont(v.app.Peek().font)
		next.fontFamily = d.Font.Family
	}
	prev := v.config.Peek()
	if prev.old != next.old || prev.new != next.new {
		v.patchLine.Set(0)
		v.stats.Reset()
		v.splitWord.Reset()
		v.scope = diffviewercore.ScopeHintCache{}
		v.annHeightsGen = 0
		if prev.old != nil {
			// End the old input session before the native client can receive
			// a late commit against its replacement buffer.
			if v.composing && v.stage.FocusWithin() {
				v.stage.Focus(ui.FocusOptions{PreventScroll: true})
			}
			v.composing = false
			v.panels.resetScope = v.panels.resetScope || prev.new != next.new
			v.resetComparison()
		}
	} else {
		if prev.layout != next.layout {
			v.enterLayout()
		}
		if prev.ignoreWhitespace != next.ignoreWhitespace || prev.comparesEditable() != next.comparesEditable() {
			v.splitWord.Reset()
			v.scope.Reset()
		}
	}
	if prev.old == nil || prev.panes != next.panes {
		v.paneGen++
	}
	v.cfgGen++
	next.gen = v.cfgGen
	next.paneGen = v.paneGen
	next.layoutGen = prev.layoutGen
	if refresh {
		next.layoutGen = next.gen
	}
	v.config.Set(&next)
	if prev.old != nil && refresh {
		d.Refresh()
	}
}

func (v *viewer) observe() observation {
	v.changes.Get()
	cfg := v.config.Get()
	d := v.d
	comparing := d.Comparing()
	return observation{
		old: d.Old, new: d.New,
		oldVersion: d.Old.Version(), newVersion: d.New.Version(),
		comparing: comparing, editable: cfg.comparesEditable(),
		empty:            d.Old.Len() == 0 && d.New.Len() == 0 && !comparing,
		ignoreWhitespace: d.IgnoreWhitespace,
	}
}

func (v *viewer) statsNow() diffviewercore.StatsCache {
	ob := v.observed.Get()
	if ob.comparing {
		v.stats.MarkComparing()
	} else if v.stats.NeedsUpdate(ob.oldVersion, ob.newVersion, ob.editable, ob.ignoreWhitespace) {
		hunks := copyHunks(v.stats.Hunks, v.d.Hunks())
		added, deleted := v.d.Stats()
		v.stats.Commit(ob.oldVersion, ob.newVersion, ob.editable, ob.ignoreWhitespace, hunks, added, deleted)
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
		c: c, d: d, o: o, preview: preview,
		config:    ui.NewSignalFunc(&viewConfig{}, sameViewConfig),
		changes:   ui.NewSignal(uint64(0)),
		expansion: ui.NewSignal(uint64(0)),
		patchLine: ui.NewSignal(0).OwnedWrite(),
		nav:       ui.NewSignalFunc(&diffviewercore.HunkNav{}, sameHunkNav),
	}
	v.root = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	hidden := c.WindowHidden()
	v.panels.init()
	v.tokens = paintutil.ObserveTheme(v.root)
	v.dis = trackDisabled(v.root)
	indicator, _ := paintutil.PassiveCanvas(v.root, paintutil.WatchDisabledStyle)
	disabledSize := indicator.Size()
	v.root.OnKey(func(k ui.KeyEvent) bool {
		v.checkComposition()
		if k.Key != ui.KeyEscape || k.Mods != 0 || !v.live() || v.composing || d.DraggingLines() || v.panels.open() {
			return false
		}
		if _, ok := d.SelectedLines(); !ok {
			return false
		}
		d.SetSelectedLines(editor.DiffLineRange{}, false)
		if d.OnLineSelection != nil {
			d.OnLineSelection(editor.DiffLineRange{})
		}
		return true
	})

	var (
		snapInit bool
		snapGen  uint64
		pending  viewConfig
	)
	readers.WatchUint64(func() uint64 {
		next := v.snapshot()
		cur := v.config.Peek()
		if !snapInit || cur.old == nil || next.viewInput != cur.viewInput {
			snapInit = true
			pending = next
			snapGen++
		}
		return snapGen
	}, func(_, _ uint64) {
		next := pending
		pending = viewConfig{}
		// A preview knows exactly which native fields it copied. Keep
		// the new revision for input ownership even when only a renderer
		// changed and the native parts need no new layout.
		refresh := true
		if preview != nil {
			refresh, preview.dirty = preview.dirty, false
		}
		v.configure(next, refresh)
	})

	var obsGen uint64
	v.observed = ui.NewMemoFunc(func() *observation {
		ob := v.observe()
		obsGen++
		ob.gen = obsGen
		return &ob
	}, func(a, b *observation) bool {
		return a.old == b.old && a.new == b.new &&
			a.oldVersion == b.oldVersion && a.newVersion == b.newVersion &&
			a.comparing == b.comparing && a.editable == b.editable &&
			a.empty == b.empty && a.ignoreWhitespace == b.ignoreWhitespace
	})
	v.app = v.appearance()
	v.root.Children(func() {
		theme.WithAppearance(func() *theme.Appearance { return &v.app.Get().face }, func() {
			frame := ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Overflow(s.Clip),
				paintutil.CodeFrame(theme.TokensOf(), o.Frameless, false),
			).Disabled(hidden.Get)
			frame.Children(func() {
				if !o.HideHeader {
					v.header()
				}
				// Mount the native comparison before the toolbar reads its stats.
				tools := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
				v.install()
				v.stage = ui.Column().TabStop(false).Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip), s.Dynamic(func() s.Attr {
					if v.config.Get().fit {
						return s.Attr{}
					}
					return s.Height(v.height())
				}))
				v.avail = overlay.TrackAvailability(v.stage, v.dis.eff, nil)
				// The stage sees a press before the native grip takes capture.
				var auxiliary bool
				v.stage.OnScroll(func(ui.ScrollEvent) bool {
					v.panels.jump = nil
					return false
				})
				mount.ObserveInput(v.stage, func(ev ui.InputEvent) {
					if ev.Kind != ui.InputKeyUp && ev.Kind != ui.InputPointerUp {
						v.panels.jump = nil
					}
					if ev.Kind == ui.InputKeyDown && (ev.Key == ui.KeyLeft || ev.Key == ui.KeyRight) && v.notes.Valid() {
						v.notes.Relayout()
					}
					if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputPointerUp {
						auxiliary = ev.Kind == ui.InputPointerDown && ev.Button != 0
					}
				})
				v.stage.Children(func() {
					mount.KeyedUint64(func() uint64 { return v.config.Get().paneGen }, func(uint64) {
						ui.Dynamic(func() {
							// A layout change moves the editor to a different child position.
							editing := d.Editable && !d.EditableOriginal && (d.OnGutterButton == nil || d.RenderGutterButton == nil) &&
								ui.Untrack(v.input.FocusWithin) && v.c.FocusTakesText() && !ui.Untrack(v.panels.independent.FocusWithin)
							input := editor.DiffView(d)
							readers.Untrack(func() {
								input.Style(s.Width(s.Fill), s.MinWidth(0), s.Dynamic(func() s.Attr {
									if v.config.Get().fit {
										if v.observed.Get().empty {
											return s.MinHeight(v.height())
										}
										return s.Attr{}
									}
									return s.Of(s.Height(s.Fill), s.MinHeight(0), s.Shrink(1))
								}))
								if editing {
									d.Focus()
								}
								v.input = input
								v.bindPanels(input, disabledSize)
								v.paintGutter(input)
								if d.Layout == editor.DiffSplit {
									grip := v.guardGrip(input, &auxiliary)
									v.fileNotes(input, grip)
								}
							})
						})
					})
					ui.Show(func() bool {
						return v.observed.Get().empty && !v.panels.floating()
					}, func() { v.empty() })
					v.hunkBar()
				})
				v.mountEditAnchor()
				if o.Controls {
					tools.Children(func() { v.toolbar() })
				}
				if !o.HideStatus {
					v.status()
				}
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
	// InlineMode mirrors the native order, including both word variants.
	if in > editor.DiffInlineNone {
		return diffviewercore.InlineWord
	}
	return diffviewercore.InlineMode(in)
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
