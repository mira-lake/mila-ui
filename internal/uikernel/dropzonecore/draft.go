package dropzonecore

// A draft owns its admitted batches across mounts. Only the current
// configuration may release the source or resume delivery.
var (
	BindDraft    func(source any, done <-chan struct{})
	ActiveDraft  func(source any) <-chan struct{}
	DiscardDraft func(source any, done <-chan struct{})
)
