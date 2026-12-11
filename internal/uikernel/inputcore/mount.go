package inputcore

// MountGuard tracks caller value-pointer ownership and availability transitions
// for interactive input controls whose mounted frames must rotate when the
// bound pointer or availability changes.
type MountGuard struct {
	owner       *string
	unavailable bool
	generation  uint64
	seenInView  bool
}

// Sync updates visibility, availability, and pointer ownership for the current
// build pass, rotating Generation whenever the bound owner pointer or combined
// availability changes.
func (g *MountGuard) Sync(owner *string, disabled, lateDisabled, readOnly, windowHidden, inView bool) (unavailable bool, generation uint64) {
	g.seenInView = g.seenInView || inView
	unavailable = disabled || lateDisabled || readOnly || windowHidden || (g.seenInView && !inView)
	if g.owner != owner || g.unavailable != unavailable {
		// A binding can leave and return across build passes in one frame,
		// before the UI runtime releases the old control's pointer capture.
		g.owner = owner
		g.unavailable = unavailable
		g.generation++
	}
	return unavailable, g.generation
}

// Active reports whether a deferred callback belonging to generation is still
// permitted to mutate the bound value given live lateDisabled state.
func (g *MountGuard) Active(generation uint64, lateDisabled bool) bool {
	return !g.unavailable && !lateDisabled && g.generation == generation
}

// BindingGuard rotates a monotonic generation counter whenever a caller swaps
// the bound *string value pointer at the same widget key.
type BindingGuard struct {
	initialized bool
	owner       *string
	generation  uint64
}

// Sync updates the tracked owner pointer and reports whether the binding
// switched from an earlier owner, returning the current monotonic generation.
func (g *BindingGuard) Sync(owner *string) (changed bool, generation uint64) {
	if !g.initialized {
		g.initialized = true
		g.owner = owner
		g.generation = 1
		return false, g.generation
	}
	if g.owner != owner {
		g.owner = owner
		g.generation++
		return true, g.generation
	}
	return false, g.generation
}

// SecretIntent classifies a write-only secret edit without inspecting any
// stored credential.
type SecretIntent uint8

const (
	// SecretKeep leaves any stored secret untouched (empty input is unchanged, not removal).
	SecretKeep SecretIntent = iota
	// SecretReplace replaces the stored secret with the caller's new local value.
	SecretReplace
	// SecretRemove explicitly clears the stored secret.
	SecretRemove
)

// ClassifySecretEdit determines the semantic intent of a local secret edit.
// Explicit clear takes precedence over any retained draft value.
func ClassifySecretEdit(newValue string, clear bool) SecretIntent {
	if clear {
		return SecretRemove
	}
	if newValue != "" {
		return SecretReplace
	}
	return SecretKeep
}
