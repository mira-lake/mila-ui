package messagenav

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

// The core uses "" for no hover, while the list also accepts an empty ID.
const previewIDPrefix = ":"

func encodePreviewID(id string) string {
	return previewIDPrefix + id
}

type railPreviewRequest struct {
	key                               entryRowKey
	keyboard, unavailable, suppressed bool
}

type railPreviewTarget struct {
	entry  Entry
	top    float32
	height float32
}

func (v *railViewport) target(key entryRowKey) (railPreviewTarget, bool) {
	if !key.valid {
		return railPreviewTarget{}, false
	}
	d := v.peekDims()
	if d.height <= 0 {
		return railPreviewTarget{}, false
	}
	rows := v.rows.Peek()
	idx, entry := rows.lookup(key.id)
	if idx < 0 {
		return railPreviewTarget{}, false
	}
	h := d.height
	if v.measuredH > 0 {
		h = v.measuredH
	}
	top := float32(idx)*d.pitch - ui.Untrack(v.scroll.Y)
	if top+d.pitch <= 0 || top >= h {
		return railPreviewTarget{}, false
	}
	return railPreviewTarget{entry: entry, top: top, height: d.pitch}, true
}

func toCorePreviewEntry(e Entry) messagenavcore.Entry {
	ce := toCoreEntry(e)
	ce.ID = encodePreviewID(e.ID)
	return ce
}

// Keyboard inspection excludes both pointer candidates, even if the
// inspected row has scrolled out of view. Grace follows the previous ID
// through source changes, using fresh geometry and preview text.
func (v *railViewport) selectPreview(core *messagenavcore.State, req railPreviewRequest, now time.Time) (railPreviewTarget, messagenavcore.PreviewDecision) {
	in := messagenavcore.PreviewInput{
		Now:            now,
		OpenDelay:      overlay.HoverDelay(previewOpenDelay, overlay.HoverPreviewFloor),
		CloseDelay:     overlay.HoverPreviewCloseDelay,
		WarmWindow:     overlay.HoverWarmWindow,
		KeyboardActive: req.keyboard,
	}
	target, ok := v.target(req.key)
	if ok {
		if req.keyboard {
			in.HasKB, in.KBEntry = true, toCorePreviewEntry(target.entry)
		} else {
			in.HasHover, in.HoverEntry = true, toCorePreviewEntry(target.entry)
		}
	}
	var grace railPreviewTarget
	if !req.keyboard && core.PreviewShowing {
		if id, valid := strings.CutPrefix(core.PreviewEntry.ID, previewIDPrefix); valid {
			grace, in.HasGrace = v.target(makeRowKey(id))
			if in.HasGrace {
				in.GraceEntry = toCorePreviewEntry(grace.entry)
			}
		}
	}
	decision := core.StepPreview(in)
	if decision.Mode == messagenavcore.PreviewGrace {
		return grace, decision
	}
	return target, decision
}

type previewPhase uint8

const (
	previewHidden previewPhase = iota
	previewOpen
	previewFading
)

// One clock and one card per mount. A fading card still paints the last
// entry but no longer owns Escape or exposes a tooltip to accessibility.
type railPreview struct {
	c            *ui.Context
	phase        *ui.Signal[previewPhase]
	entry        *ui.Signal[*Entry]
	anchorTop    *ui.Signal[float32]
	anchorHeight *ui.Signal[float32]
	fade         *ui.Animated
	reduced      ui.Reader[bool]
	cancel       func()
	retired      bool
}

var emptyEntry Entry

func newRailPreview(reduced ui.Reader[bool]) *railPreview {
	p := &railPreview{
		c:            ui.Current(),
		phase:        ui.NewSignal(previewHidden).OwnedWrite(),
		entry:        ui.NewSignal(&emptyEntry).OwnedWrite(),
		anchorTop:    ui.NewSignal[float32](0).OwnedWrite(),
		anchorHeight: ui.NewSignal[float32](12).OwnedWrite(),
		fade:         ui.NewAnimated(1, previewExitAnim),
		reduced:      reduced,
	}
	ui.Watch(p.fade.Settled, func(settled, _ bool) {
		if settled && p.phase.Peek() == previewFading && p.fade.Peek() <= 0.01 {
			p.phase.Set(previewHidden)
			p.entry.Set(&emptyEntry)
		}
	})
	ui.Watch(reduced.Get, func(red, _ bool) {
		if red && p.phase.Peek() == previewFading {
			p.hide()
		}
	})
	return p
}

func (p *railPreview) isOpen() bool {
	return p.phase.Peek() == previewOpen
}

func (p *railPreview) stopTimer() {
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
}

func (p *railPreview) hide() {
	p.phase.Set(previewHidden)
	p.entry.Set(&emptyEntry)
	p.fade.Jump(1)
}

func (p *railPreview) retire() {
	p.retired = true
	p.stopTimer()
	p.hide()
}

func (p *railPreview) close() {
	if !p.isOpen() {
		return
	}
	if p.reduced.Peek() || (p.c != nil && p.c.Instant()) {
		p.hide()
		return
	}
	p.phase.Set(previewFading)
	p.fade.Jump(1)
	p.fade.Animate(0, previewExitAnim)
	if ui.Untrack(p.fade.Settled) && p.fade.Peek() <= 0.01 {
		p.hide()
	}
}

func (p *railPreview) bind(core *messagenavcore.State, view *railViewport, read func() railPreviewRequest) func() {
	c := ui.Current()
	var step func()
	step = func() {
		if p.retired {
			return
		}
		p.stopTimer()
		req := read()
		switch {
		case req.unavailable:
			core.ResetPreview()
			p.hide()
			return
		case req.suppressed:
			// Opening the directory preserves the core's warm handoff window.
			core.StepPreview(messagenavcore.PreviewInput{Now: c.Now(), Suppress: true})
			p.hide()
			return
		}
		target, decision := view.selectPreview(core, req, c.Now())
		if decision.Wait > 0 {
			p.cancel = c.After(decision.Wait, func() {
				p.cancel = nil
				step()
			})
		}
		if decision.Mode == messagenavcore.PreviewNone {
			p.close()
			return
		}
		p.anchorTop.Set(target.top)
		p.anchorHeight.Set(target.height)
		// A host can index the full prompt as both title and searchable
		// detail. Present it once without changing the directory's source.
		if e := &target.entry; e.Label == e.Detail {
			e.Label, e.Detail, _ = strings.Cut(e.Label, "\n")
		}
		if cur := p.entry.Peek(); cur == nil || *cur != target.entry {
			next := target.entry
			p.entry.Set(&next)
		}
		p.fade.Jump(1)
		p.phase.Set(previewOpen)
	}
	return step
}
