package colorpicker

import (
	"fmt"
	"hash/maphash"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
)

var swatchPairSeed = maphash.MakeSeed()

type swatchIdentity struct {
	themed bool
	raw    s.Color
	rgba   colorcore.RGBA8
}

func swatchIDFor(color s.Color) swatchIdentity {
	if color.Themed() {
		return swatchIdentity{themed: true, raw: color}
	}
	return swatchIdentity{rgba: toCoreRGBA(color)}
}

func (id swatchIdentity) paintColor() s.Color {
	if id.themed {
		return id.raw
	}
	return fromCoreRGBA(id.rgba)
}

type swatchItemKey struct {
	id  swatchIdentity
	ord int
}

// String returns the compact key shown in the automation tree.
func (k swatchItemKey) String() string {
	c := k.id.rgba
	token := 0
	if k.id.themed {
		raw := k.id.raw
		token = raw.Token()
		if token == 0 {
			// LightDark pairs have opaque, process-local identities.
			return fmt.Sprintf("swatch-pair-%016x-%d", maphash.Comparable(swatchPairSeed, raw), k.ord)
		}
		c = toCoreRGBA(raw)
	}
	return keyutil.HashKey("swatch-", string([]byte{byte(token), c.R, c.G, c.B, c.A})) + "-" + strconv.Itoa(k.ord)
}

func swatchKeyAt(swatches []s.Color, index int) swatchItemKey {
	id := swatchIDFor(swatches[index])
	ord := 0
	for _, col := range swatches[:index] {
		if swatchIDFor(col) == id {
			ord++
		}
	}
	return swatchItemKey{id: id, ord: ord}
}

func (key swatchItemKey) index(swatches []s.Color) int {
	rem := key.ord
	for i, col := range swatches {
		if swatchIDFor(col) == key.id {
			if rem == 0 {
				return i
			}
			rem--
		}
	}
	return -1
}

type swatchFocus struct {
	origin ui.Element
	order  []s.Color // snapshot of proposed caller-owned list
	index  int       // -1 focuses the add button
	drag   bool
}

type swatchActionKind uint8

const (
	swatchIdle swatchActionKind = iota
	swatchSelect
	swatchAdd
	swatchRemove
	swatchMove
	swatchDrop
)

type swatchAction struct {
	kind           swatchActionKind
	source, target swatchItemKey
	step           int
}

func (a swatchAction) apply(
	st *State,
	colorSig *ui.Signal[s.Color],
	swatches []s.Color,
	limit int,
	native *ui.Theme,
	onChange func(s.Color),
	onSwatchesChange func([]s.Color),
) *swatchFocus {
	if a.kind == swatchAdd {
		if onSwatchesChange == nil || len(swatches) >= limit || colorSig == nil {
			return nil
		}
		next := append(slices.Clone(swatches), colorSig.Peek())
		var focus *swatchFocus
		if len(next) >= limit {
			focus = &swatchFocus{order: slices.Clone(next), index: len(next) - 1}
		}
		onSwatchesChange(next)
		return focus
	}
	src := a.source.index(swatches)
	if src < 0 {
		return nil
	}
	if a.kind == swatchSelect {
		rgba := toCoreRGBAResolved(native, swatches[src])
		hsv := hsvFromRGBAWithWorkingFallback(rgba, st.hsv.H, st.hsv.S)
		st.applyHSVResolved(hsv, colorSig, native, onChange)
		return nil
	}
	if onSwatchesChange == nil {
		return nil
	}

	var next []s.Color
	var dst int
	switch a.kind {
	case swatchRemove:
		next = slices.Delete(slices.Clone(swatches), src, src+1)
		dst = min(src, len(next)-1)
	case swatchMove, swatchDrop:
		dst = src + a.step
		if a.kind == swatchDrop {
			dst = a.target.index(swatches)
		}
		if dst < 0 || dst >= len(swatches) || dst == src {
			return nil
		}
		next = slices.Delete(slices.Clone(swatches), src, src+1)
		next = slices.Insert(next, dst, swatches[src])
	default:
		return nil
	}
	focus := &swatchFocus{order: slices.Clone(next), index: dst, drag: a.kind == swatchDrop}
	onSwatchesChange(next)
	return focus
}
