These PNGs are static excerpts of the original interactive examples, rendered
by TestGenerateBrowserPreviews in both existing themes. They contain synthetic
demonstration data. The directory cards label them as static; opening a card's
separate action runs the original example. No alternate component code is used.
Regenerate explicitly after changing an original example, via
MILA_GENERATE_PREVIEWS=1 go test ./internal/gallery -run TestGenerateBrowserPreviews.
