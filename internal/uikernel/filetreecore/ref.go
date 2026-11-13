package filetreecore

// FileRef is a literal server path in one original session/root/window/source.
// Do not normalize paths or reuse a window incarnation after destruction.
type FileRef struct{ Server, Session, Root, Source, Window, Path string }
