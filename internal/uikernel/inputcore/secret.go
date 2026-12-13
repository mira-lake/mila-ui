package inputcore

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
