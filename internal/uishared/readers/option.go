package readers

func cloneSlice[T any](in []T) []T {
	if in == nil {
		return nil
	}
	out := make([]T, len(in))
	copy(out, in)
	return out
}

// Fixed supplies a static value where a binding expects a getter.
func Fixed[T any](value T) func() T {
	return func() T { return value }
}

// Replacement returns only the getter for a replaceable option.
func Replacement[T any](value T, override func() T) func() T {
	if override == nil {
		return Fixed(value)
	}
	return MemoFunc(override, nil).Get
}

// slice snapshots the caller's slice once per publication.
func slice[T any](value []T, override func() []T) (func() []T, bool) {
	if override == nil {
		return Fixed(cloneSlice(value)), false
	}
	return MemoFunc(func() []T { return cloneSlice(override()) }, nil).Get, true
}

// Live returns the override itself for values sampled at event time.
func Live[T any](value T, override func() T) func() T {
	if override != nil {
		return override
	}
	return Fixed(value)
}
