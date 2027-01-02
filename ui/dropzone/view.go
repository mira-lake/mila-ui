package dropzone

import (
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ListPlacement controls whether selected file rows appear below or inside the drop target.
type ListPlacement uint8

const (
	// ListBelow renders the file list beneath the drop target.
	ListBelow ListPlacement = iota
	// ListInside renders the file list inside the drop target border below the prompt.
	ListInside
)

// PickerRequest describes a native file-selection dialog request initiated from the drop target.
type PickerRequest struct {
	// Title is the suggested dialog title.
	Title string
	// Accept is the raw accept string configured on the dropzone.
	Accept string
	// Filter holds parsed extensions and MIME patterns from Accept.
	Filter FilterSpec
	// Multiple reports whether selecting multiple files is allowed.
	Multiple bool
}

// PickerFunc opens a platform file picker for req.
// Return selected paths to the UI thread and call State.EnqueuePaths
// to prepare them under the shared budget while the request remains current.
type PickerFunc func(req PickerRequest)

// Options configures the visual presentation, constraints, and host hooks of a
// FileDropzone. Disable a dropzone using native Element.Disabled on the
// returned element or an enclosing container, and configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type Options struct {
	// Label overrides the primary prompt heading.
	Label prop.Text
	// Description overrides the secondary prompt guidance line.
	Description prop.Text
	// Note overrides the tertiary constraints caption shown when expanded.
	Note prop.Text
	// DropLabel overrides the primary prompt heading while a file hovers over the target.
	DropLabel prop.Text
	// Accept restricts accepted extensions and media types (for example, ".pdf,image/*").
	Accept prop.Text
	// SingleFile restricts selection to one file and replaces any prior file on a new selection.
	SingleFile prop.Bool
	// MaxFiles caps selection size in multi-file mode (nil or non-positive defaults to 5).
	MaxFiles prop.Int
	// MaxSize caps individual file size in bytes. Files above a positive limit
	// appear as StatusFailed. Nil or non-positive values disable this limit.
	MaxSize func() int64
	// ListPlacement places selected rows below or inside the drop target border.
	ListPlacement ListPlacement
	// CompactAt folds the prompt into a slim horizontal strip once at least CompactAt files are present (when > 0).
	CompactAt int
	// Accent overrides the active drag/progress emphasis color; zero uses the window action tokens.
	Accent s.Color
	// OnPickFiles opens a native file dialog when the user activates the prompt button.
	// When nil, activating the prompt surfaces PickerUnavailableMessage instead of faking selection.
	OnPickFiles PickerFunc
	// PickerUnavailableMessage overrides the boundary message shown when OnPickFiles is nil.
	PickerUnavailableMessage prop.Text
	// OnUpload starts host-owned upload execution for newly added or retried files.
	// When nil, added files remain plain local selections (StatusNone).
	OnUpload UploadHandler
	// OnChange runs when the selection list changes or an upload attempt starts, completes, or fails.
	// It receives detached metadata without file bytes. Intermediate SetProgress ticks are silent.
	OnChange func([]ItemSummary)
	// OnRemove runs for a successful State.Remove, including removal from the view.
	// Clear and Replace do not call it. The callback receives a borrowed Thumbnail
	// pointer. Removal can release its owned pixels before the callback runs.
	OnRemove func(Item)
}

var (
	viewStylesOnce            sync.Once
	dropzoneRootBase          s.Attr
	dropzoneZoneBase          s.Attr
	dropzoneErrorRowBase      s.Attr
	dropzoneErrorIconWrapBase s.Attr
	dropzoneErrorTextBase     s.Attr
)

func ensureDropzoneViewStyles() {
	viewStylesOnce.Do(func() {
		dropzoneRootBase = s.Of(
			s.Width(s.Fill),
			s.MinWidth(0),
		)
		dropzoneZoneBase = s.Of(
			s.Width(s.Fill),
			s.MinWidth(0),
		)
		dropzoneErrorRowBase = s.Of(
			s.Direction(s.Horizontal),
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Padding(10, 2, 0, 2),
			s.Gap(6),
			s.Align(s.Start),
		)
		dropzoneErrorIconWrapBase = s.Of(
			s.Padding(2, 0, 0, 0),
			s.NoShrink(true),
		)
		dropzoneErrorTextBase = s.Of(
			s.Grow(1),
			s.MinWidth(0),
			s.LineHeight(1.45),
		)
		initPromptStyles()
		initRowStyles()
		initIllustrationStyles()
	})
}

type pendingFeedback struct {
	active       bool
	verified     bool
	hasFrameTime bool
	queuedAt     time.Time
	frameTime    time.Time
	loop         *ui.FrameLoop
	seq          uint64
	epoch        uint64
	annSeq       uint64
	annText      string
	errSeq       uint64
	wantFocus    bool
	focusID      string
}

type dropzoneView struct {
	c       *ui.Context
	options Options
	state   *State
	inside  bool

	// Reactive environment & derived state.
	tokReader    ui.Reader[*theme.Tokens]
	disReader    ui.Reader[bool]
	disProbe     ui.Element
	rtlReader    ui.Reader[bool]
	gate         *overlay.AvailabilityGate
	stateClosed  *ui.Memo[bool]
	effDisabled  *ui.Memo[bool]
	available    *ui.Memo[bool]
	effReduced   *ui.Memo[bool]
	compact      *ui.Memo[bool]
	itemCount    *ui.Memo[int]
	errorMsg     *ui.Memo[string]
	errorSeq     *ui.Memo[uint64]
	promptMemo   *ui.Memo[*promptText]
	listSnapMemo *ui.Memo[*listSnap]
	errorLocale  *ui.Memo[string]

	// Interactive signals.
	dragging      *ui.Signal[bool]
	zoneHovered   *ui.Signal[bool]
	promptHovered *ui.Signal[bool]
	pointerNormX  *ui.Signal[float32]
	pointerNormY  *ui.Signal[float32]
	liveErrorSeq  *ui.Signal[uint64]

	// Elements, focus slots, and paint state.
	root        ui.Element
	inner       ui.Element
	zone        ui.Element
	triggerSlot handlepool.Slot
	retrySlots  handlepool.Slots[string]
	removeSlots handlepool.Slots[string]
	rowClicks   mount.RowClicks[rowAction]
	dashPath    ui.Path

	// Feedback & focus restoration bookkeeping (UI-thread only).
	fallback          *State
	seenAnnounceSeq   uint64
	seenErrorSeq      uint64
	pasteHeld         *ui.Signal[bool]
	unavailableSeq    uint64
	firstFrameDone    bool
	alive             bool
	userActivating    bool
	userActionRev     uint64
	paintSeq          uint64
	lastLocalX        float32
	lastLocalY        float32
	hasLastLocal      bool
	pending           pendingFeedback
	pendingSeq        uint64
	pendingFlushSeq   uint64
	doneCh            chan struct{}
	lastShownNonEmpty bool
	batchCheckReq     *ui.Signal[uint64]
	batchVerifyQueued bool
	flushProbe        *ui.Signal[uint64]
	flushSeen         uint64
	settlePending     bool
}

func resolveAccentColor(override s.Color, tok *theme.Tokens) s.Color {
	if override.A != 0 || override.Themed() {
		return override
	}
	return tok.Action.InlineText
}

func (v *dropzoneView) readMaxFiles() int {
	if v.options.MaxFiles == nil {
		return 0
	}
	return v.options.MaxFiles()
}

func (v *dropzoneView) readMaxSize() int64 {
	if v.options.MaxSize == nil {
		return 0
	}
	return v.options.MaxSize()
}

// View renders a FileDropzone bound to s with options o.
// If s is nil, the view owns a fallback State for the lifetime of the mounted
// element; a closed State returns an empty element. When both State and
// Options.OnUpload are nil, Options.OnChange delivers only []ItemSummary
// metadata. To access in-memory pasted bytes, retain a State or supply
// Options.OnUpload.
func View(s *State, o Options) ui.Element {
	if s != nil && s.core.Closed() {
		return ui.Element{}
	}
	ensureDropzoneViewStyles()
	c := ui.Current()
	v := &dropzoneView{
		c:             c,
		options:       o,
		inside:        o.ListPlacement == ListInside,
		dragging:      ui.NewSignal(false).OwnedWrite(),
		pasteHeld:     ui.NewSignal(false).OwnedWrite(),
		zoneHovered:   ui.NewSignal(false).OwnedWrite(),
		promptHovered: ui.NewSignal(false).OwnedWrite(),
		pointerNormX:  ui.NewSignal(float32(0.5)).OwnedWrite(),
		pointerNormY:  ui.NewSignal(float32(0.35)).OwnedWrite(),
		liveErrorSeq:  ui.NewSignal(uint64(0)).OwnedWrite(),
		batchCheckReq: ui.NewSignal(uint64(0)).OwnedWrite(),
		flushProbe:    ui.NewSignal(uint64(0)).OwnedWrite(),
		alive:         true,
	}
	if s == nil {
		v.fallback = NewState()
		v.state = v.fallback
	} else {
		v.state = s
	}

	ui.OnCleanup(func() {
		v.alive = false
		v.settlePending = false
		v.cancelActiveBatches()
		v.clearPendingFeedback()
		if v.state != nil {
			v.state.discardViewBatches(v)
		}
		v.triggerSlot.Release()
		v.retrySlots.Clear()
		v.removeSlots.Clear()
		if v.fallback != nil {
			v.fallback.Close()
			v.fallback = nil
		}
	})

	reduceBase := motion.Reduced()

	// Root never sets Disabled, Draw, DrawOver, OnHover, OnPointer, or
	// ObserveInput so caller-owned slots and Disabled bindings stay intact.
	root := ui.Column().BaseStyle(dropzoneRootBase).Role(ui.RoleGroup).DimDisabled(false)
	v.root = root
	v.tokReader = paintutil.ObserveTheme(root)
	v.disReader = paintutil.EffectiveDisabled(root)
	v.disProbe = paintutil.DisabledProbe(root)
	v.rtlReader = mount.WatchRTL(c, root)
	v.gate = overlay.TrackAvailability(root, nil, nil)

	// Bind post-layout batch verification strictly to this View's mount scope
	// so transient caller scopes cannot cancel pending layout verification.
	readers.WatchUint64(v.batchCheckReq.Get, func(seq, prev uint64) {
		if seq == 0 || seq == prev || !v.alive {
			return
		}
		overlay.AfterLayout(v.c, func() {
			v.completeBatchLayoutCheck()
		})
	})
	readers.WatchUint64(v.flushProbe.Get, func(seq, _ uint64) {
		v.flushSeen = seq
		v.settlePending = false
	})

	v.stateClosed = ui.NewMemo(func() bool {
		_ = v.state.version()
		return v.state.core.Closed()
	})
	v.effDisabled = ui.NewMemo(func() bool {
		return v.stateClosed.Get() || v.disReader.Get()
	})
	v.available = ui.NewMemo(func() bool {
		dis := v.effDisabled.Get()
		a := v.gate.Get()
		return !dis && !a.Hidden && a.InView
	})
	v.effReduced = ui.NewMemo(func() bool {
		red := reduceBase.Get()
		avail := v.available.Get()
		inactive := v.gate.Get().Inactive
		return red || !avail || inactive
	})

	v.itemCount = ui.NewMemo(func() int {
		_ = v.state.version()
		return v.state.core.Len()
	})
	v.compact = ui.NewMemo(func() bool {
		n := v.itemCount.Get()
		return o.CompactAt > 0 && n >= o.CompactAt
	})
	v.errorMsg = ui.NewMemo(func() string {
		_ = v.state.version()
		if v.state.core.Closed() {
			return ""
		}
		return v.state.core.Error()
	})
	v.errorSeq = ui.NewMemo(func() uint64 {
		_ = v.state.version()
		return v.state.core.ErrorSeq()
	})
	v.promptMemo = ui.NewMemoFunc(func() *promptText {
		locale := i18n.ResolveLocaleIn(c)
		label := prop.ReadText(o.Label)
		desc := prop.ReadText(o.Description)
		dropCopy := prop.ReadText(o.DropLabel)
		noteCopy := prop.ReadText(o.Note)
		accept := prop.ReadText(o.Accept)
		single := prop.ReadBool(o.SingleFile)
		maxFiles := dropzonecore.EffectiveMaxFiles(single, v.readMaxFiles())
		value := computePromptLabels(locale, label, desc, dropCopy, noteCopy, accept, single, maxFiles, o.OnUpload != nil)
		return &value
	}, func(a, b *promptText) bool { return *a == *b })

	root.Label(func() string { return v.promptMemo.Get().heading })

	// Sync State rules and locale reactively whenever options or locale change.
	v.watchRulesSync()

	// Index row positions once per structural change.
	v.initListSnap()

	root.Children(func() {
		inner := ui.Column().BaseStyle(dropzoneRootBase).Disabled(v.stateClosed.Get).DimDisabled(false)
		v.inner = inner
		inner.OnHover(func(over bool) {
			v.zoneHovered.Set(over && v.availableNow())
		})
		inner.OnKey(func(ev ui.KeyEvent) bool {
			// A row action can transfer focus to another action before key-up.
			if ev.Key == ui.KeyEnter && ev.Mods == 0 && ev.Repeat {
				return true
			}
			if ev.Mods == ui.Cmd && ev.Key == ui.KeyV {
				if !ev.Repeat {
					v.pasteHeld.Set(v.pasteFiles())
				}
				return v.pasteHeld.Peek()
			}
			return false
		})
		inner.Children(func() {
			v.mountZone()
			v.mountErrorRow()
			if !v.inside {
				ui.Show(func() bool {
					return v.itemCount.Get() > 0
				}, func() {
					v.mountList(false)
				})
			}
			v.mountPasteShortcut()
		})
	})

	// Wire focus, availability reset, and feedback/focus coordinator.
	v.watchLifecycleAndFeedback()

	return root
}

type rulesSyncKey struct {
	locale     string
	accept     string
	singleFile bool
	maxFiles   int
	maxSize    int64
}

func (v *dropzoneView) watchRulesSync() {
	var next, prev rulesSyncKey
	readers.Watch(func() bool {
		next = rulesSyncKey{
			locale:     i18n.ResolveLocaleIn(v.c),
			accept:     prop.ReadText(v.options.Accept),
			singleFile: prop.ReadBool(v.options.SingleFile),
			maxFiles:   v.readMaxFiles(),
			maxSize:    v.readMaxSize(),
		}
		return next == prev
	}, func() {
		prev = next
		if v.state == nil || v.state.core.Closed() {
			return
		}
		v.state.Configure(Rules{
			Accept:     next.accept,
			SingleFile: next.singleFile,
			MaxFiles:   next.maxFiles,
			MaxSize:    next.maxSize,
			Locale:     next.locale,
			OnUpload:   v.options.OnUpload,
			OnChange:   v.options.OnChange,
			OnRemove:   v.options.OnRemove,
		})
		v.state.drainAsyncAuto()
	})
}

func (v *dropzoneView) mountZone() {
	zone := ui.Column().BaseStyle(dropzoneZoneBase).DimDisabled(false)
	v.zone = zone

	initRadius := ui.Untrack(func() float32 {
		tok := v.tokReader.Peek()
		if v.compact.Peek() {
			return tok.Radius.Panel
		}
		return theme.OuterRadius(tok.Radius.Panel, 12)
	})
	zoneRadius := newTrackedAnimated(initRadius, smoothSpring, func() float32 {
		tok := v.tokReader.Get()
		if v.compact.Get() {
			return tok.Radius.Panel
		}
		return theme.OuterRadius(tok.Radius.Panel, 12)
	}, v.effReduced.Get)

	zoneNudge := newRefusalNudge(v.errorSeq.Get, v.effReduced.Get, v.rtlReader.Get, false)

	zone.Style(
		s.Radius(func() float32 { return zoneRadius.Get() }),
		s.Dynamic(func() s.Attr {
			tok := v.tokReader.Get()
			dis := v.effDisabled.Get()
			drag := v.dragging.Get()
			hov := v.promptHovered.Get()
			bg := tok.Surface.Base
			if dis {
				bg = tok.Disabled.Surface
			} else if drag {
				bg = tok.Selection.Surface
			} else if hov {
				bg = tok.Action.SecondaryHover
			}
			return s.Of(
				s.Background(bg),
				s.Disabled(s.Background(tok.Disabled.Surface)),
			)
		}),
		ui.LivePose(ui.AnimatedPose{X: zoneNudge}),
	)

	// Record plain local pointer coordinates on ordinary hover moves without
	// writing reactive signals (zero repaints when idle); seed glow coordinates
	// on file drag enter and update reactively only while dragging.
	zone.OnPointerMove(func(lx, ly float32) {
		v.lastLocalX = lx
		v.lastLocalY = ly
		v.hasLastLocal = true
	})
	zone.OnFileDragOver(func(over bool) {
		if !v.availableNow() {
			v.dragging.Set(false)
			return
		}
		if over && v.hasLastLocal {
			v.updatePointerNormLocal(v.lastLocalX, v.lastLocalY)
		}
		v.dragging.Set(over)
	})
	zone.OnFileDragMove(func(at ui.Point) {
		if !v.availableNow() {
			return
		}
		if lx, ly, ok := zone.WindowToLocal(at.X, at.Y); ok {
			v.lastLocalX = lx
			v.lastLocalY = ly
			v.hasLastLocal = true
			v.updatePointerNormLocal(lx, ly)
		}
	})

	// Register/unregister OnFileDrop live with availability so drops are rejected
	// across all unavailability causes (disabled, route, scroll offscreen, window
	// hidden) without marking the prompt button disabled when merely scrolled out of view.
	ui.Watch(v.available.Get, func(avail, _ bool) {
		if avail {
			zone.OnFileDrop(func(files []string) { v.handleFileDrop(files) })
		} else {
			v.unavailableSeq++
			v.cancelActiveBatches()
			zone.OnFileDrop(nil)
			v.dragging.Set(false)
			v.zoneHovered.Set(false)
			v.promptHovered.Set(false)
		}
	})

	zone.Children(func() {
		v.mountPrompt(zoneRadius)
		if v.inside {
			ui.Show(func() bool {
				return v.itemCount.Get() > 0
			}, func() {
				v.mountList(true)
			})
		}
	})

	v.attachTargetOverlay(zone, zoneRadius)
}

func (v *dropzoneView) mountErrorRow() {
	ui.Show(func() bool {
		return v.errorMsg.Get() != ""
	}, func() {
		row := ui.Row().BaseStyle(dropzoneErrorRowBase)
		ui.Watch(func() bool {
			avail := v.available.Get()
			liveSeq := v.liveErrorSeq.Get()
			errSeq := v.errorSeq.Get()
			return avail && liveSeq != 0 && liveSeq == errSeq
		}, func(isAlert, _ bool) {
			if isAlert {
				row.Role(ui.RoleAlert)
			} else {
				row.Role(ui.RoleNone)
			}
			row.AccessHidden(false)
		})
		row.Children(func() {
			ui.Box().BaseStyle(dropzoneErrorIconWrapBase).Children(func() {
				ui.Icon(icons.CircleAlert()).Style(
					s.Size(14, 14),
					paintutil.DangerText(v.tokReader),
				).AccessHidden(true)
			})
			ui.Text(v.errorMsg).Style(
				dropzoneErrorTextBase,
				paintutil.BodySize(v.tokReader),
				paintutil.DangerText(v.tokReader),
			)
		})
	})
}
