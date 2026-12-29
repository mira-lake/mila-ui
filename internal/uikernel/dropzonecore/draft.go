package dropzonecore

// A draft owns its admitted batches across mounts. Only the current
// configuration may release the source or resume delivery.
var (
	BindDraft      func(source, rules any, done <-chan struct{}, actor func() (any, bool), releaseEmpty bool)
	DraftPending   func(source any, done <-chan struct{}) bool
	ActionRevision func(source any) uint64
	ActiveDraft    func(source any) <-chan struct{}
	DiscardDraft   func(source any, done <-chan struct{})
)
