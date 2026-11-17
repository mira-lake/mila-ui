These PNGs are static excerpts of the original interactive examples, rendered
by TestGenerateBrowserPreviews in both existing themes. They contain synthetic
demonstration data. The directory cards label them as static; opening a card's
separate action runs the original example. No alternate component code is used.
Regenerate explicitly after changing an original example, via
MILA_GENERATE_PREVIEWS=1 go test ./internal/gallery -run TestGenerateBrowserPreviews.

The six Calendar-01..03 thumbnails use `TestCalendarPreviewAssets` with
`MILA_CALENDAR_PREVIEWS` set to this directory. Run Go commands through the
repository build-job wrapper as described in the contributor instructions.
