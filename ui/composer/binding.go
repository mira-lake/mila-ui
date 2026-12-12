package composer

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Refresh publishes direct writes to the exported fields. Draft and queue
// operations already publish changes. Call it on the window thread.
func (st *State) Refresh() {
	if st != nil && st.changes != nil {
		st.changes.Set(st.changes.Peek() + 1)
	}
}

func (st *State) queueChanged() {
	if st != nil && st.queueChanges != nil {
		st.queueChanges.Set(st.queueChanges.Peek() + 1)
	}
	st.Refresh()
}

type availability struct {
	probe       ui.Element
	disabled    *ui.Signal[bool]
	visible     ui.Reader[bool]
	host        ui.Element
	hidden      ui.Reader[bool]
	unavailable func() bool
	seen        bool
	alive       bool
}

// A singular transform on the disabled probe lets input handlers recheck
// inherited availability before the next frame publishes size or paint.
// The paint sample is coalesced and always publishes the latest value.
func observeAvailability(host ui.Element) *availability {
	c := ui.Current()
	a := &availability{host: host, hidden: c.WindowHidden(), visible: host.InView(ui.InViewOptions{}), disabled: ui.NewSignal(false), alive: true}
	ui.OnCleanup(func() { a.alive = false })
	var pending, latest bool
	host.Children(func() {
		a.probe = ui.Box().Style(paintutil.WatchDisabledStyle).IgnoreInput(true).PassThrough(true).AccessHidden(true)
		ui.Box().Style(paintutil.CanvasStyle).IgnoreInput(true).PassThrough(true).AccessHidden(true).Draw(func(p *ui.Painter, _ ui.Rect) {
			latest = p.Disabled()
			if pending || latest == a.disabled.Peek() {
				return
			}
			pending = true
			c.Post(func() {
				pending = false
				if a.alive {
					a.disabled.Set(latest)
				}
			})
		})
	})
	a.unavailable = ui.NewMemo(func() bool {
		visible := a.visible.Get()
		h := host.Size().Get().Height
		if visible && h > 0 {
			a.seen = true
		}
		probe := a.probe.Size().Get().Width
		disabled := a.disabled.Get()
		return a.hidden.Get() || (probe > 0 || disabled) && a.blocked() || !visible && (h > 0 || a.seen)
	}).Get
	return a
}

func (a *availability) blocked() bool {
	if !a.alive || !a.probe.Valid() || a.hidden.Peek() {
		return true
	}
	_, _, ok := a.probe.WindowToLocal(0, 0)
	return !ok || (!a.visible.Peek() && (a.seen || a.host.LayoutBounds().H > 0))
}

type composerFrame struct {
	rules                    dropzone.Rules
	config                   *Options
	rtl                      bool
	state                    *State
	o                        Options
	tok                      *theme.Tokens
	palette                  composerPalette
	files                    *dropzone.State
	viewer                   *imageviewer.State
	narrow, reduced, focused bool
	expanded, plan, empty    bool
	preparing, checkout      bool
	session                  completionSession
	armed                    int
	slot                     string
	clearance                float32
}

type composerBinding struct {
	state         *State
	gate          *availability
	current       func() bool
	options       *ui.Memo[*Options]
	frame         *ui.Signal[*composerFrame]
	editor        *ui.TextAreaElement
	display       *ui.Signal[string]
	nativeText    string
	syncSelection func()
	hovered       *ui.Signal[bool]
}

func (b *composerBinding) enabled() bool {
	return b.current() && !b.gate.blocked() && !b.options.Peek().Disabled
}

func (b *composerBinding) submit(text string, mode *SendMode) bool {
	if !b.enabled() {
		return false
	}
	st := b.state
	o := *b.options.Peek()
	defer st.Refresh()
	return submitComposerText(st, o, normalizeStatus(o.Status), resolveAttachmentFiles(st, o.Attachments), text, mode)
}

func validSize(v float32) bool { return v > 0 && !math.IsInf(float64(v), 0) }

// Composer mounts a native multiline composer. Retain one State per window
// and conversation. A nil state is owned by this mount. Use OptionsFunc for
// changing host inputs and StateFunc to switch drafts between conversations.
func Composer(state *State, o Options) ui.Element {
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).DimDisabled(false)
	owner := func() *State {
		if o.StateFunc != nil {
			return o.StateFunc()
		}
		return state
	}
	opts := ui.NewMemo(func() *Options {
		cfg := o
		if o.OptionsFunc != nil {
			cfg = o.OptionsFunc()
		}
		if !validSize(cfg.MaxWidth) {
			cfg.MaxWidth = 0
		}
		if !validSize(cfg.MaxHeight) {
			cfg.MaxHeight = 0
		}
		if !validSize(cfg.ExpandedHeight) {
			cfg.ExpandedHeight = composerDefaultExpanded
		}
		cfg.Status = normalizeStatus(cfg.Status)
		return &cfg
	})
	// Release the mount callback even if a retired native editor remains
	// reachable through a previous frame while its resources are collected.
	ui.OnCleanup(func() {
		o = Options{}
		if last := opts.Peek(); last != nil {
			last.OnEditor = nil
		}
	})
	root.Style(s.Dynamic(func() s.Attr {
		if w := opts.Get().MaxWidth; w > 0 {
			return s.MaxWidth(w)
		}
		return s.MaxWidth(s.Percent(100))
	}))
	root.Children(func() {
		shell := ui.Column().Key("composer-shell").Style(s.Width(s.Fill), s.MinWidth(0), s.Dynamic(func() s.Attr {
			cfg := opts.Get()
			var attrs []s.Attr
			if cfg.MaxWidth > 0 {
				attrs = append(attrs, s.MaxWidth(cfg.MaxWidth))
			}
			if cfg.MaxHeight > 0 {
				attrs = append(attrs, s.MinHeight(0), s.MaxHeight(cfg.MaxHeight))
			}
			return s.Of(attrs...)
		})).DimDisabled(false).Disabled(func() bool { return opts.Get().Disabled })
		gate := observeAvailability(shell)
		var active *ui.Signal[*composerBinding]
		var restore bool
		mount := func(st *State) {
			local := st == nil
			original := st
			if local {
				st = NewState()
			}
			alive := true
			// DynamicOn may install another composer for this state before
			// retiring the previous one. Only the current mount owns its handles.
			changes := ui.NewSignal(uint64(0))
			ui.OnCleanup(func() {
				alive = false
				if st.changes != changes {
					return
				}
				restore = st.ed.editorHandle.Valid() && st.ed.editorHandle.Focused()
				st.canInteract = nil
				st.deferAnchors = nil
				st.holdAnchors = false
				st.changes = nil
				st.queueChanges = nil
				st.retireMount()
				st.ed.editorHandle = ui.Element{}
				st.comp.chooserFilterInput = ui.Element{}
				if local {
					st.Close()
				}
			})
			st.changes = changes
			st.queueChanges = ui.NewSignal(uint64(0))
			ctx := ui.Current()
			st.deferAnchors = func() {
				if st.holdAnchors {
					return
				}
				st.holdAnchors = true
				ctx.Post(func() {
					if alive {
						st.holdAnchors = false
						st.Refresh()
					}
				})
			}
			st.ed.keyGen++
			if st.tray.dockScroll == nil {
				st.tray.dockScroll = ui.NewScrollState()
			}
			if st.orch.orchScroll == nil {
				st.orch.orchScroll = ui.NewScrollState()
			}
			if restore {
				st.ed.pendingFocusEditor = true
			}
			b := &composerBinding{state: st, options: opts, gate: gate, current: func() bool { return alive && st.changes == changes && owner() == original }, frame: ui.NewSignal[*composerFrame](nil), hovered: ui.NewSignal(false)}
			st.canInteract = b.enabled
			b.observe(shell)

			if active == nil {
				active = ui.NewSignal(b)
			} else {
				active.Set(b)
			}
		}
		if o.StateFunc != nil {
			ui.Watch(owner, func(st, _ *State) { mount(st) })
		} else {
			mount(state)
		}
		shell.Children(func() { composerContent(shell, active, opts) })
	})
	return root
}

// observe reconciles the draft and native text before publishing a frame.
// A changing owner disposes these subscriptions along with pending focus work.
func (b *composerBinding) observe(shell ui.Element) {
	st := b.state
	c := ui.Current()
	tokens := theme.TokensOf()
	reduced := motion.Reduced(func() bool { return b.options.Get().ReduceMotion })
	narrow := ui.NewMemo(func() bool {
		width := shell.Size().Get().Width
		if width <= 0 {
			width = b.options.Get().MaxWidth
			if width == 0 {
				width = c.Size().Get().Width
			}
		}
		return width > 0 && width <= composerNarrowThreshold
	})
	direction := ui.NewMemo(c.Direction)
	changes := st.changes
	ui.Watch(func() *composerFrame {
		changes.Get()
		cfg := b.options.Get()
		o := *cfg
		o.OnEditor = nil
		o.Disabled = o.Disabled || b.gate.unavailable()
		files := resolveAttachmentFiles(st, o.Attachments)
		var rules dropzone.Rules
		if files != nil {
			rules = attachmentRules(o.Attachments.Dropzone)
			files.Epoch()
		}
		c.Locale()
		return &composerFrame{
			state: st, config: cfg, o: o, armed: -1,
			files: files, viewer: resolveAttachmentViewer(st, o.Attachments), rules: rules,
			tok: tokens.Get(), rtl: direction.Get() == ui.RightToLeft, narrow: narrow.Get(),
			reduced: reduced.Get() || !c.WindowActive().Get() || o.Disabled,
		}
	}, func(f, _ *composerFrame) {
		if !b.current() {
			return
		}
		o := f.o
		if o.Disabled {
			st.retireTransientUI()
			if ctx := o.Toolbar.Context.State; ctx != nil {
				ctx.Close()
			}
		}
		if o.Status != StatusStreaming {
			st.tray.lastEscapeStopAt = time.Time{}
		}
		st.SendMode = normalizeSendMode(st.SendMode)
		b.syncAttachments(f)
		if !b.current() {
			return
		}
		// Undo and redo also change the signal, without an OnChange callback.
		if b.display != nil && b.nativeText != b.display.Peek() && st.ed.editorText == b.nativeText && st.Text == st.ed.lastText {
			b.nativeText = b.display.Peek()
			st.ed.editorText = b.nativeText
		}
		syncCanonicalFromEditor(st, f.files, o)
		st.syncDraftBox(o.DraftBox)
		if st.tray.draftBox.pendingAnnounce {
			st.tray.draftBox.pendingAnnounce = false
			if slots := resolveDraftBoxSlots(o.DraftBox); !o.DraftBox.Disabled && slots >= 2 {
				c.Announce(i18n.Text("composerDraftIndicatorLabel", map[string]any{"current": st.DraftSlotIndex() + 1, "total": slots}))
			}
		}
		f.plan = st.PlanMode
		f.expanded = st.Expanded && !o.DisableExpand
		f.palette = resolveComposerPalette(*f.tok, f.plan, o.PlanTint, o.TagTint)
		f.slot = st.editorSlotKey()
		b.readEditor(f)
		st.ed.interceptAction = false
		st.ed.keyTextPending = false
		f.empty = st.draftEmpty(st.Text, o.HasAttachments, f.files)
		f.preparing = composerAttachmentsPreparing(o, f.files)
		f.checkout = st.HasActiveCheckout()
		if b.current() {
			b.frame.Set(f)
		}
	})
}

func composerContent(shell ui.Element, active *ui.Signal[*composerBinding], opts *ui.Memo[*Options]) {
	view := func() *composerFrame { return active.Get().frame.Get() }
	rail := func(inside bool) {
		ui.DynamicOn(active.Get, func(b *composerBinding) {
			st := b.state
			queueChanges := st.queueChanges
			type railKey struct {
				opts                           *Options
				rev                            uint64
				tok                            *theme.Tokens
				narrow, disabled, reduced, rtl bool
			}
			mount.Keyed(func() railKey {
				f := view()
				return railKey{f.config, queueChanges.Get(), f.tok, f.narrow, f.o.Disabled, f.reduced, f.rtl}
			}, func(k railKey) {
				f := b.frame.Peek()
				if (f.o.Orchestration.Placement == OrchestrationInsideCardTop) == inside {
					_, x := f.padding()
					if !inside {
						x = 0
					}
					renderOrchestrationRail(st, f.o, *f.tok, inside, x, k.narrow, k.reduced)
				}
			})
		})
	}
	rail(false)
	mountSlot := func(slot func(Options) func()) {
		ui.DynamicOn(opts.Get, func(cfg *Options) {
			if fn := slot(*cfg); fn != nil {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(fn)
			}
		})
	}
	mountSlot(func(o Options) func() { return o.TopTray })
	card := ui.Column().Key("card").Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0))
	hovered := ui.NewSignal(false)
	card.OnHover(hovered.Set)
	styleCard(card, view, hovered)
	handleDrops(card, active.Peek, hovered.Peek)
	card.Children(func() {
		rail(true)
		body := ui.Column().Key("card-body").Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(composerCardGap), s.Dynamic(func() s.Attr { y, x := view().padding(); return s.Padding(y, x) }))
		body.Children(func() {
			ui.Dynamic(func() {
				f := view()
				if f.checkout {
					renderCheckoutBanner(f.state, f.o, *f.tok, f.narrow)
				}
			})
			mountSlot(func(o Options) func() { return o.Header })
			ui.Dynamic(func() { f := view(); renderAttachmentErrorRow(f.state, f.files, f.o, *f.tok) })
			ui.DynamicOn(active.Get, func(b *composerBinding) { b.editorRegion(shell) })
			ui.Dynamic(func() { f := view(); renderLeadingCommandHint(f.state, f.o, f.session, *f.tok, f.palette) })
			toolbar(active, opts)
		})
		ui.Dynamic(func() { f := view(); renderCardDropVeil(f.state, f.o, *f.tok, f.palette, f.reduced) })
	})
	ui.DynamicOn(active.Get, func(b *composerBinding) {
		st := b.state
		b.completion(shell)
		ui.Dynamic(func() { f := view(); renderDraftSlotPreview(shell, st, f.o, *f.tok, f.palette, f.reduced) })
		ui.DynamicOn(func() *imageviewer.State {
			f := view()
			if !f.o.Disabled && st.ownsViewer(f.viewer) {
				return f.viewer
			}
			return nil
		}, func(v *imageviewer.State) {
			if v != nil {
				imageviewer.Viewer(v, imageviewer.Options{ReduceMotion: b.frame.Peek().reduced})
			}
		})
	})
	ui.DynamicOn(opts.Get, func(cfg *Options) {
		if cfg.Footer != nil {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8), s.Dynamic(func() s.Attr { _, x := view().padding(); return s.Padding(6, x, 0, x) })).Children(cfg.Footer)
		}
	})
}

func (f *composerFrame) padding() (float32, float32) {
	if f.narrow {
		return 8, 10
	}
	return 10, 14
}
