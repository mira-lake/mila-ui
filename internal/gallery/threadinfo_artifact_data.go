package gallery

type threadInfoArtifactRevision struct {
	ID, Path string
	Minutes  int
}

type threadInfoArtifact struct {
	ID, Title, Kind, Source string
	Revisions               []threadInfoArtifactRevision
}

var threadInfoArtifacts = []threadInfoArtifact{
	{ID: "specification", Title: "ArtifactSpecification", Kind: "document", Source: "revision", Revisions: []threadInfoArtifactRevision{
		{ID: "1", Path: "/workspace/atlas/deliverables/review-spec-v1.md", Minutes: 52},
		{ID: "2", Path: "/workspace/atlas/deliverables/review-spec-v2.md", Minutes: 12},
	}},
	{ID: "keyboard-report", Title: "ArtifactKeyboard", Kind: "document", Source: "keyboard", Revisions: []threadInfoArtifactRevision{
		{ID: "1", Path: "/workspace/atlas/deliverables/keyboard-checklist.md", Minutes: 18},
	}},
	{ID: "screenshots", Title: "ArtifactScreenshots", Kind: "image", Source: "visual", Revisions: []threadInfoArtifactRevision{
		{ID: "1", Path: "/workspace/atlas/deliverables/review-screenshots.zip", Minutes: 24},
	}},
	{ID: "preview", Title: "ArtifactPreview", Kind: "page", Revisions: []threadInfoArtifactRevision{
		{ID: "1", Path: "/workspace/atlas/deliverables/review-markers.html", Minutes: 8},
	}},
	{ID: "verification", Title: "ArtifactVerification", Kind: "data", Source: "regression", Revisions: []threadInfoArtifactRevision{
		{ID: "1", Path: "/workspace/atlas/deliverables/review-verification.json", Minutes: 3},
	}},
}
