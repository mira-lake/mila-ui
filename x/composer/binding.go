package composer

import (
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Refresh publishes direct writes to the exported fields. Draft and queue
// operations already publish changes. Call it on the window thread.
func (st *State) Refresh() {
	if st != nil && st.changes != nil {
		// A single UI callback can add and remove draft content before
		// observers run. Check state-owned content at each publication.
		if !st.tray.lastEscapeStopAt.IsZero() && !st.draftEmpty(st.Text, false, nil) {
			st.tray.lastEscapeStopAt = time.Time{}
		}
		st.changes.Set(st.changes.Peek() + 1)
	}
}

func (st *State) queueChanged() {
	if st != nil && st.queueChanges != nil {
		st.queueChanges.Set(st.queueChanges.Peek() + 1)
	}
	st.Refresh()
}

type hostGate struct {
	host            ui.Element
	probe           ui.Element
	syncProbe       ui.Element
	tokens          ui.Reader[*theme.Tokens]
	dir             ui.Reader[ui.Direction]
	rtl             ui.Reader[bool]
	reduced         ui.Reader[bool]
	visible, hidden ui.Reader[bool]
	disabled        ui.Reader[bool]
	unavailable     ui.Reader[bool]
	seen, alive     bool
}

// observeHostGate tracks native theme overrides, scoped reduced motion,
// visibility, and passive disabled state on host without touching host's own
// Disabled binding. A newly mounted host can receive focus before the first
// layout; once visible, collapsing it retires transient controls.
func observeHostGate(host ui.Element) *hostGate {
	g := observeElementGate(host, true)
	g.reduced = motion.Reduced()
	return g
}

func observeElementGate(host ui.Element, withEnv bool) *hostGate {
	c := ui.Current()
	g := &hostGate{
		host:    host,
		hidden:  c.WindowHidden(),
		visible: host.InView(ui.InViewOptions{}),
		alive:   true,
	}
	if withEnv {
		dir := mount.WatchDirection(c, host)
		g.dir = dir
		g.rtl = ui.NewMemo(func() bool { return dir.Get() == ui.RightToLeft })
		g.tokens = paintutil.ObserveTheme(host)
	}
	probe, ok := paintutil.PassiveLeaf(host, paintutil.WatchDisabledStyle)
	g.probe = probe
	g.syncProbe = paintutil.DisabledProbe(host)
	if ok {
		size := probe.Size()
		g.disabled = ui.NewMemo(func() bool {
			return size.Get().Width > 0
		})
	} else {
		g.disabled = readers.FlagOf(prop.False)
	}
	ui.OnCleanup(func() {
		g.alive = false
		g.host = ui.Element{}
		g.probe = ui.Element{}
		g.syncProbe = ui.Element{}
	})
	g.unavailable = ui.NewMemo(func() bool {
		vis := g.visible.Get()
		h := host.Size().Get().Height
		if vis && h > 0 {
			g.seen = true
		}
		dis := g.disabled.Get()
		// checkSizes can fire before checkInView in the same afterFrame pass;
		// confirm host is actually clipped out before marking an unseen mount
		// unavailable, so visible mounts do not rebuild toolbar/dock after layout.
		return g.hidden.Get() || dis || (!vis && (g.seen || (h > 0 && host.Shown().Empty())))
	})
	return g
}

func (g *hostGate) disabledSync() bool {
	if !g.alive || !g.host.Valid() {
		return true
	}
	if !g.syncProbe.Valid() {
		return g.disabled.Peek()
	}
	if _, _, ok := g.host.WindowToLocal(0, 0); ok {
		return paintutil.DisabledNow(g.host, g.syncProbe)
	}
	return g.disabled.Peek()
}

func (g *hostGate) blocked() bool {
	if !g.alive || !g.host.Valid() || g.hidden.Peek() || g.disabledSync() {
		return true
	}
	return !g.visible.Peek() && (g.seen || g.host.LayoutBounds().H > 0)
}

func (g *hostGate) inputBlocked() bool {
	ui.Flush()
	return g.blocked()
}

type resolvedOptions struct {
	Options
	disabled            bool
	readOnly            bool
	status              Status
	hasAttachments      bool
	allowEmptySubmit    bool
	submitDisabled      bool
	stopDisabled        bool
	planTint            theme.Tint
	maxHeight           float32
	expandedHeight      float32
	reduced             bool
	disableShortRefs    bool
	attEnabled          bool
	attDisableLongPaste bool
	attInlineAnchors    bool
	dockShowReferences  bool
	verbatimWrap        bool
	compItems           []CompletionItem
	compCategories      []CompletionCategory
	compLoading         bool
}

func readPlanTint(fn func() theme.Tint) theme.Tint {
	if fn == nil {
		return theme.Tint{}
	}
	return fn()
}

func readMaxHeight(fn func() float32) float32 {
	if fn == nil {
		return 0
	}
	v := fn()
	if !validSize(v) {
		return 0
	}
	return v
}

func readExpandedHeight(fn func() float32) float32 {
	if fn == nil {
		return composerDefaultExpanded
	}
	v := fn()
	if !validSize(v) {
		return composerDefaultExpanded
	}
	return v
}

func readStatus(fn func() Status) Status {
	if fn == nil {
		return StatusIdle
	}
	return normalizeStatus(fn())
}

func readVoicePhase(v VoiceOptions) recorder.Phase {
	if v.Phase == nil {
		return recorder.Idle
	}
	return v.Phase()
}

func readToolbarActions(t ToolbarOptions) []ToolbarAction {
	if t.Actions == nil {
		return nil
	}
	return t.Actions()
}

func readCompletionItems(c CompletionOptions) []CompletionItem {
	if c.Items == nil {
		return nil
	}
	return c.Items()
}

func readCompletionCategories(c CompletionOptions) []CompletionCategory {
	if c.Categories == nil {
		return nil
	}
	return c.Categories()
}

type composerFrame struct {
	rules                    dropzone.Rules
	rtl                      bool
	state                    *State
	o                        resolvedOptions
	tok                      *theme.Tokens
	palette                  composerPalette
	files                    *dropzone.State
	viewer                   *imageviewer.State
	narrow, reduced, focused bool
	expanded, plan, empty    bool
	preparing, checkout      bool
	session                  completionSession
	armed                    int
	armedSpan                int
	slot                     string
	clearance                float32
}

type composerBinding struct {
	ctx           *ui.Context
	state         *State
	gate          *hostGate
	narrow        *ui.Memo[bool]
	current       func() bool
	o             Options
	frame         *ui.Signal[*composerFrame]
	editor        *ui.TextAreaElement
	display       *ui.Signal[string]
	nativeText    string
	syncSelection func()
	hovered       *ui.Signal[bool]
	sendRevision  *ui.Signal[uint64]
	holdAnchors   bool
}

func (b *composerBinding) liveLineBounds() (int, int) {
	if b.state != nil && b.state.ed.hasLineBounds {
		return b.state.ed.minLines, b.state.ed.maxLines
	}
	return normalizeLineBounds(b.o.MinLines, b.o.MaxLines)
}

func (b *composerBinding) enabled() bool {
	return b.current() && !b.gate.blocked()
}

func (b *composerBinding) inputEnabled() bool {
	return b.current() && !b.gate.inputBlocked()
}

func (b *composerBinding) peekOptions() resolvedOptions {
	o := b.o
	o.OnEditor = nil
	dis := b.gate.blocked()
	return resolvedOptions{
		Options:             o,
		disabled:            dis,
		readOnly:            readers.PeekBool(o.ReadOnly),
		status:              readers.UntrackValue(func() Status { return readStatus(o.Status) }),
		hasAttachments:      readers.PeekBool(o.HasAttachments),
		allowEmptySubmit:    readers.PeekBool(o.AllowEmptySubmit),
		submitDisabled:      readers.PeekBool(o.SubmitDisabled),
		stopDisabled:        readers.PeekBool(o.StopDisabled),
		planTint:            readers.UntrackValue(func() theme.Tint { return readPlanTint(o.PlanTint) }),
		maxHeight:           readers.UntrackValue(func() float32 { return readMaxHeight(o.MaxHeight) }),
		expandedHeight:      readers.UntrackValue(func() float32 { return readExpandedHeight(o.ExpandedHeight) }),
		reduced:             b.gate.reduced.Peek() || !b.ctx.WindowActive().Peek() || dis,
		disableShortRefs:    readers.PeekBool(o.Completion.DisableShortRefs),
		attEnabled:          readers.PeekBool(o.Attachments.Enabled),
		attDisableLongPaste: readers.PeekBool(o.Attachments.DisableLongPasteCollapse),
		attInlineAnchors:    readers.PeekBool(o.Attachments.InlineAnchors),
		dockShowReferences:  readers.PeekBool(o.Dock.ShowReferences),
		verbatimWrap:        readers.PeekBool(o.VerbatimWrap),
		compItems:           readers.UntrackValue(func() []CompletionItem { return readCompletionItems(o.Completion) }),
		compCategories:      readers.UntrackValue(func() []CompletionCategory { return readCompletionCategories(o.Completion) }),
		compLoading:         readers.PeekBool(o.Completion.Loading),
	}
}

func (b *composerBinding) submit(text string, mode *SendMode) bool {
	if !b.enabled() {
		return false
	}
	st := b.state
	o := b.peekOptions()
	defer st.Refresh()
	return b.submitComposerText(o, o.status, resolveAttachmentFiles(st, o.Attachments, o.attEnabled), text, mode)
}

func validSize(v float32) bool { return v > 0 && !math.IsInf(float64(v), 0) }

// Composer mounts a native multiline composer. Retain one State per window
// and conversation. A nil state is owned by this mount; a closed state returns
// an empty element. To switch between conversations, mount Composer inside
// ui.DynamicOn keyed by the active State.
func Composer(state *State, o Options) ui.Element {
	if state != nil && state.closed {
		return ui.Element{}
	}
	o.SubmitShortcut = normalizeSubmitShortcut(o.SubmitShortcut)
	if !validSize(o.MaxWidth) {
		o.MaxWidth = 0
	}
	rootMaxW := s.MaxWidth(s.Percent(100))
	if o.MaxWidth > 0 {
		rootMaxW = s.MaxWidth(o.MaxWidth)
	}
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), rootMaxW).DimDisabled(false)
	root.Children(func() {
		shellAttrs := []s.Attr{s.Width(s.Fill), s.MinWidth(0)}
		if o.MaxWidth > 0 {
			shellAttrs = append(shellAttrs, s.MaxWidth(o.MaxWidth))
		}
		if o.MaxHeight != nil {
			readMaxH := o.MaxHeight
			shellAttrs = append(shellAttrs, s.Dynamic(func() s.Attr {
				if h := readMaxHeight(readMaxH); h > 0 {
					return s.Of(s.MinHeight(0), s.MaxHeight(h))
				}
				return s.Of()
			}))
		}
		shell := ui.Column().Key("composer-shell").Style(shellAttrs...).DimDisabled(false)
		gate := observeHostGate(shell)

		local := state == nil
		st := state
		if local {
			st = NewState()
		}
		alive := true
		changes := ui.NewSignal(uint64(0))
		ctx := ui.Current()
		narrow := ui.NewMemo(func() bool {
			width := shell.Size().Get().Width
			if width <= 0 {
				width = o.MaxWidth
				if width == 0 {
					width = ctx.Size().Get().Width
				}
			}
			return width > 0 && width <= composerNarrowThreshold
		})

		b := &composerBinding{
			ctx:          ctx,
			state:        st,
			gate:         gate,
			narrow:       narrow,
			o:            o,
			current:      func() bool { return alive && !st.closed && st.changes == changes },
			frame:        ui.NewSignal[*composerFrame](nil),
			hovered:      ui.NewSignal(false).OwnedWrite(),
			sendRevision: ui.NewSignal(uint64(0)),
		}

		// DynamicOn may install another composer for this state before retiring
		// the previous one. Only the current mount owns its handles. Release
		// callbacks even if a retired native editor remains reachable briefly.
		ui.OnCleanup(func() {
			alive = false
			b.holdAnchors = false
			o = Options{}
			b.o = Options{}
			if st.changes != changes {
				return
			}
			st.canInteract = nil
			st.deferAnchors = nil
			st.changes = nil
			st.queueChanges = nil
			st.detachMount()
			st.ed.editorHandle = ui.Element{}
			st.comp.chooserFilterInput = ui.Element{}
			if local {
				st.Close()
			}
		})

		st.changes = changes
		st.mountedOptions = &b.o
		st.queueChanges = ui.NewSignal(uint64(0))
		st.deferAnchors = func() {
			if !b.current() || b.holdAnchors {
				return
			}
			b.holdAnchors = true
			ctx.Post(func() {
				if b.current() {
					b.holdAnchors = false
					st.Refresh()
				}
			})
		}
		if len(st.att.pendingTextAnchors) > 0 {
			st.deferAnchors()
		}
		st.ed.keyGen++
		if st.tray.dockScroll == nil {
			st.tray.dockScroll = ui.NewScrollState()
		}
		if st.orch.orchScroll == nil {
			st.orch.orchScroll = ui.NewScrollState()
		}
		st.canInteract = func() bool { return b.enabled() }
		b.observe(shell)

		shell.Children(func() { composerContent(shell, b) })
	})
	return root
}

// observe reconciles the draft and native text before publishing a frame.
func (b *composerBinding) observe(shell ui.Element) {
	st := b.state
	c := b.ctx
	tokens := b.gate.tokens
	reduced := b.gate.reduced
	// A popup invalidates window direction while moving focus. Only an
	// actual direction change should re-evaluate the editor selection.
	rtl := b.gate.rtl
	changes := st.changes
	readers.WatchSnapshot(func() *composerFrame {
		changes.Get()
		o := b.o
		o.OnEditor = nil
		if o.Completion.OnMentionQuery != nil && prop.ReadBool(o.Completion.DisableMentionQuery) {
			o.Completion.OnMentionQuery = nil
		}
		dis := b.gate.unavailable.Get() || st.closed
		ro := prop.ReadBool(o.ReadOnly)
		status := readStatus(o.Status)
		hasAtt := prop.ReadBool(o.HasAttachments)
		allowEmpty := prop.ReadBool(o.AllowEmptySubmit)
		planTint := readPlanTint(o.PlanTint)
		maxH := readMaxHeight(o.MaxHeight)
		expH := readExpandedHeight(o.ExpandedHeight)
		red := !c.WindowActive().Get() || reduced.Get() || dis
		disableShort := prop.ReadBool(o.Completion.DisableShortRefs)
		attEnabled := prop.ReadBool(o.Attachments.Enabled)
		attDisableLongPaste := prop.ReadBool(o.Attachments.DisableLongPasteCollapse)
		attInlineAnchors := prop.ReadBool(o.Attachments.InlineAnchors)
		dockShowRefs := prop.ReadBool(o.Dock.ShowReferences)
		var compItems []CompletionItem
		var compCategories []CompletionCategory
		var compLoading bool
		if o.Completion.Items != nil {
			compItems = o.Completion.Items()
		}
		if o.Completion.Categories != nil {
			compCategories = o.Completion.Categories()
		}
		if o.Completion.Loading != nil {
			compLoading = o.Completion.Loading()
		}
		ropts := resolvedOptions{
			Options:             o,
			disabled:            dis,
			readOnly:            ro,
			status:              status,
			hasAttachments:      hasAtt,
			allowEmptySubmit:    allowEmpty,
			submitDisabled:      prop.ReadBool(o.SubmitDisabled),
			stopDisabled:        prop.ReadBool(o.StopDisabled),
			planTint:            planTint,
			maxHeight:           maxH,
			expandedHeight:      expH,
			reduced:             red,
			disableShortRefs:    disableShort,
			attEnabled:          attEnabled,
			attDisableLongPaste: attDisableLongPaste,
			attInlineAnchors:    attInlineAnchors,
			dockShowReferences:  dockShowRefs,
			verbatimWrap:        prop.ReadBool(o.VerbatimWrap),
			compItems:           compItems,
			compCategories:      compCategories,
			compLoading:         compLoading,
		}
		files := resolveAttachmentFiles(st, o.Attachments, attEnabled)
		var rules dropzone.Rules
		if files != nil {
			rules = attachmentRules(o.Attachments.Dropzone)
			files.Epoch()
		}
		c.Locale()
		return &composerFrame{
			state: st, o: ropts, armed: -1, armedSpan: -1,
			files: files, viewer: resolveAttachmentViewer(st, o.Attachments, attEnabled), rules: rules,
			tok: tokens.Get(), rtl: rtl.Get(), narrow: b.narrow.Get(),
			reduced: red,
		}
	}, func(f, _ *composerFrame) {
		if !b.current() {
			return
		}
		o := f.o
		if o.disabled {
			st.retireTransientUI()
			if ctx := o.Toolbar.Context.State; ctx != nil {
				ctx.Dismiss()
			}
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
		if st.ed.selectedCommand != nil {
			if _, ok := composercore.DetectLeadingCommand(st.Text); !ok {
				st.ed.selectedCommand = nil
			}
		}
		st.syncDraftBox(o.DraftBox)
		if st.tray.draftBox.pendingAnnounce {
			st.tray.draftBox.pendingAnnounce = false
			if slots := resolveDraftBoxSlots(o.DraftBox); slots >= 2 {
				c.Announce(i18n.Text("composerDraftIndicatorLabel", map[string]any{"current": st.DraftSlotIndex() + 1, "total": slots}))
			}
		}
		f.plan = st.PlanMode && !o.DisablePlanMode
		f.expanded = st.Expanded && !o.DisableExpand
		f.palette = resolveComposerPalette(*f.tok, f.plan, o.planTint, o.TagTint)
		f.slot = st.editorSlotKey()
		b.readEditor(f)
		st.ed.interceptAction = false
		st.ed.keyTextPending = false
		f.empty = st.draftEmpty(st.Text, o.hasAttachments, f.files)
		f.preparing = composerAttachmentsPreparing(o, f.files)
		if o.status != StatusStreaming || o.stopDisabled || !f.empty || f.preparing {
			st.tray.lastEscapeStopAt = time.Time{}
		}
		f.checkout = st.HasActiveCheckout()
		if b.current() {
			b.frame.Set(f)
			st.comp.syncMentionQuery(f.session, o.Completion.OnMentionQuery)
		}
	})
}

func visualTokenStamp(tok *theme.Tokens) uint64 {
	if tok == nil {
		return 0
	}
	cp := *tok
	cp.ReduceMotion = false
	return paintutil.TokenStamp(&cp)
}

type railSnap struct {
	rev                        uint64
	tokStamp                   uint64
	status                     Status
	narrow, disabled, readOnly bool
	rtl, paused, inFlight      bool
	locale                     string
}

type checkoutBannerSnap struct {
	checkout   bool
	blockID    string
	turnPos    int
	hasStashed bool
	narrow     bool
	disabled   bool
	readOnly   bool
	preparing  bool
	shortcut   SubmitShortcut
	tokStamp   uint64
	locale     string
}

type attachmentErrorSnap struct {
	files    *dropzone.State
	errMsg   string
	disabled bool
	tokStamp uint64
	locale   string
}

type commandHintSnap struct {
	token       string
	argHint     string
	description string
	tokStamp    uint64
	cmdInk      s.Color
}

type dropVeilSnap struct {
	fileDrop  bool
	refDrop   bool
	dropLabel string
	tokStamp  uint64
	plan      bool
	planTint  theme.Tint
	tagTint   theme.Tint
	reduced   bool
	locale    string
}

type draftPreviewSnap struct {
	visible      bool
	holding      bool
	previewUntil time.Time
	slots        int
	active       int
	draftRev     uint64
	reduced      bool
	tokStamp     uint64
	locale       string
}

func composerContent(shell ui.Element, b *composerBinding) {
	st := b.state
	o := b.o
	view := func() *composerFrame { return b.frame.Get() }
	mountRail := func(inside bool) {
		if (o.Orchestration.Placement == OrchestrationInsideCardTop) != inside {
			return
		}
		queueChanges := st.queueChanges
		railMemo := readers.MemoFunc(func() *railSnap {
			f := view()
			snap := railSnap{
				rev:      queueChanges.Get(),
				tokStamp: visualTokenStamp(f.tok),
				status:   f.o.status,
				narrow:   f.narrow,
				disabled: f.o.disabled,
				readOnly: f.o.readOnly,
				rtl:      f.rtl,
				paused:   prop.ReadBool(o.Orchestration.Paused),
				inFlight: prop.ReadBool(o.Orchestration.HasInFlightWork),
				locale:   b.ctx.Locale(),
			}
			return &snap
		}, func(a, b *railSnap) bool { return *a == *b })
		mount.Keyed(railMemo.Get, func(r *railSnap) {
			f := b.frame.Peek()
			_, x := f.padding()
			if !inside {
				x = 0
			}
			renderOrchestrationRail(st, f.o, b.gate.tokens, b.gate.dir, b.gate.rtl, *f.tok, inside, x, r.narrow, b.gate.reduced, r.paused, r.inFlight)
		})
	}
	mountRail(false)
	if o.TopTray != nil {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(o.TopTray)
	}
	card := ui.Column().Key("card").Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0))
	hovered := ui.NewSignal(false).OwnedWrite()
	card.OnHover(hovered.Set)
	styleCard(card, view, hovered)
	handleDrops(card, b, hovered.Peek)
	checkoutBannerMemo := readers.MemoFunc(func() checkoutBannerSnap {
		f := view()
		if !f.checkout {
			return checkoutBannerSnap{}
		}
		return checkoutBannerSnap{
			checkout:   true,
			blockID:    st.CheckedOutBlockID(),
			turnPos:    st.checkoutTurnPosition(),
			hasStashed: st.HasStashedDraft(),
			narrow:     f.narrow,
			disabled:   f.o.disabled,
			readOnly:   f.o.readOnly,
			preparing:  composerAttachmentsPreparing(f.o, st.orch.activeFiles),
			shortcut:   f.o.SubmitShortcut,
			tokStamp:   visualTokenStamp(f.tok),
			locale:     b.ctx.Locale(),
		}
	}, func(a, b checkoutBannerSnap) bool { return a == b })
	attachmentErrorMemo := readers.MemoFunc(func() attachmentErrorSnap {
		f := view()
		if !f.o.attEnabled || f.files == nil {
			return attachmentErrorSnap{}
		}
		errMsg := f.files.Error()
		if errMsg == "" {
			return attachmentErrorSnap{}
		}
		return attachmentErrorSnap{
			files:    f.files,
			errMsg:   errMsg,
			disabled: f.o.disabled,
			tokStamp: visualTokenStamp(f.tok),
			locale:   b.ctx.Locale(),
		}
	}, func(a, b attachmentErrorSnap) bool { return a == b })
	commandHintMemo := readers.MemoFunc(func() commandHintSnap {
		f := view()
		if f.session.open || st.Text == "" || !completionConfigured(f.o) {
			return commandHintSnap{}
		}
		cmd, ok := composercore.DetectLeadingCommand(st.Text)
		if !ok {
			return commandHintSnap{}
		}
		if !cmd.HasSpaceAfterCommand {
			return commandHintSnap{}
		}
		matches := func(name string) bool { return strings.EqualFold(name, cmd.Command) }
		matched := matchCommandItem(st.ed.selectedCommand, f.o.compItems, false, matches)
		if matched == nil && f.o.Completion.Query != nil {
			items := f.o.Completion.Query(TriggerCommand, cmd.Command)
			matched = matchCommandItem(nil, items, true, matches)
		}
		if matched == nil || (matched.ArgHint == "" && matched.Description == "") {
			return commandHintSnap{}
		}
		return commandHintSnap{
			token:       cmd.Token,
			argHint:     matched.ArgHint,
			description: matched.Description,
			tokStamp:    visualTokenStamp(f.tok),
			cmdInk:      f.palette.command.Text,
		}
	}, func(a, b commandHintSnap) bool { return a == b })
	dropVeilMemo := readers.MemoFunc(func() dropVeilSnap {
		f := view()
		fileDrop := f.o.attEnabled && st.att.dragActive
		refDrop := st.att.fileRefDragActive
		if !fileDrop && !refDrop {
			return dropVeilSnap{}
		}
		return dropVeilSnap{
			fileDrop:  fileDrop,
			refDrop:   refDrop,
			dropLabel: prop.ReadText(f.o.Attachments.DropLabel),
			tokStamp:  visualTokenStamp(f.tok),
			plan:      f.plan,
			planTint:  f.o.planTint,
			tagTint:   f.o.TagTint,
			reduced:   f.reduced,
			locale:    b.ctx.Locale(),
		}
	}, func(a, b dropVeilSnap) bool { return a == b })
	hideDraftPreview := ui.NewMemo(func() bool {
		f := view()
		slots := resolveDraftBoxSlots(f.o.DraftBox)
		return f.o.disabled || f.o.DraftBox.HidePreview || slots < 2 || f.checkout || b.gate.hidden.Get() || !b.gate.visible.Get()
	})
	ui.Watch(hideDraftPreview.Get, func(hide, _ bool) {
		if hide {
			st.clearDraftPreviewImmediate()
		}
	})
	draftPreviewMemo := readers.MemoFunc(func() draftPreviewSnap {
		f := view()
		slots := resolveDraftBoxSlots(f.o.DraftBox)
		if hideDraftPreview.Get() {
			return draftPreviewSnap{}
		}
		now := b.ctx.Now()
		holding := !st.tray.draftBox.previewUntil.IsZero() && now.Before(st.tray.draftBox.previewUntil)
		if !holding && !st.tray.draftBox.previewVisible {
			return draftPreviewSnap{}
		}
		return draftPreviewSnap{
			visible:      true,
			holding:      holding,
			previewUntil: st.tray.draftBox.previewUntil,
			slots:        slots,
			active:       st.DraftSlotIndex(),
			draftRev:     st.ed.draftRevision,
			reduced:      f.reduced,
			tokStamp:     visualTokenStamp(f.tok),
			locale:       b.ctx.Locale(),
		}
	}, func(a, b draftPreviewSnap) bool {
		return a.visible == b.visible &&
			a.holding == b.holding &&
			a.previewUntil.Equal(b.previewUntil) &&
			a.slots == b.slots &&
			a.active == b.active &&
			a.draftRev == b.draftRev &&
			a.reduced == b.reduced &&
			a.tokStamp == b.tokStamp &&
			a.locale == b.locale
	})
	card.Children(func() {
		mountRail(true)
		body := ui.Column().Key("card-body").Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(composerCardGap), s.Dynamic(func() s.Attr { y, x := view().padding(); return s.Padding(y, x) }))
		body.Children(func() {
			ui.Dynamic(func() {
				if !checkoutBannerMemo.Get().checkout {
					return
				}
				f := b.frame.Peek()
				renderCheckoutBanner(f.state, f.o, *f.tok, f.narrow)
			})
			if o.Header != nil {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(o.Header)
			}
			ui.Dynamic(func() {
				if attachmentErrorMemo.Get().errMsg == "" {
					return
				}
				f := b.frame.Peek()
				renderAttachmentErrorRow(f.state, f.files, f.o, *f.tok)
			})
			b.editorRegion(shell)
			ui.Dynamic(func() {
				hint := commandHintMemo.Get()
				if hint.token == "" {
					return
				}
				renderLeadingCommandHint(hint, *b.frame.Peek().tok)
			})
			toolbar(b)
		})
		ui.Dynamic(func() {
			snap := dropVeilMemo.Get()
			if !snap.fileDrop && !snap.refDrop {
				return
			}
			f := b.frame.Peek()
			renderCardDropVeil(f.state, f.o, *f.tok, f.palette, f.reduced)
		})
	})
	b.escapeStopHint(shell)
	b.completion(shell)
	ui.Dynamic(func() {
		if !draftPreviewMemo.Get().visible {
			return
		}
		f := b.frame.Peek()
		renderDraftSlotPreview(shell, st, f.o, *f.tok, f.palette, f.reduced)
	})
	mount.Keyed(func() *imageviewer.State {
		f := view()
		if !f.o.disabled && st.ownsViewer(f.viewer) {
			return f.viewer
		}
		return nil
	}, func(v *imageviewer.State) {
		if v != nil {
			theme.WithReducedMotion(readers.Func[bool](func() bool { return b.frame.Get().reduced }), func() {
				imageviewer.Viewer(v, imageviewer.Options{})
			}).Style(paintutil.AnchorStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)
		}
	})
	if o.Footer != nil {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8), s.Dynamic(func() s.Attr { _, x := view().padding(); return s.Padding(6, x, 0, x) })).Children(o.Footer)
	}
}

func (f *composerFrame) padding() (float32, float32) {
	if f.narrow {
		return 8, 10
	}
	return 10, 14
}
