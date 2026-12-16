package filetree

// FileRef is a literal server path in one original session/root/window/source.
// Do not normalize paths or reuse a window incarnation after destruction.
type FileRef struct {
	// Server identifies the originating remote or local server host.
	Server string
	// Session identifies the originating workspace session.
	Session string
	// Root identifies the workspace root container.
	Root string
	// Source identifies the logical file source within the workspace.
	Source string
	// Window identifies the originating window incarnation.
	Window string
	// Path is the literal, unnormalized file or directory path from the host.
	Path string
}
