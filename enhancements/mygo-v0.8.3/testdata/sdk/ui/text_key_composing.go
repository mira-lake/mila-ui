package ui

// Composing reports the input method state while this text-key callback runs.
// Enter during composition belongs to candidate confirmation, not navigation.
func (k TextKey) Composing() bool { return k.valid().compose != "" }
