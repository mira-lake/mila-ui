package gallery

import "fmt"

func compiledExample(code string) string {
	snippet, _, ok := compiledGalleryExample(code)
	if !ok {
		panic(fmt.Sprintf("missing compiled gallery example for %s", code))
	}
	return snippet
}

// FormCodeInspection reports how a registered Gallery form supplies its
// page-level Go usage snippet and source link.
type FormCodeInspection struct {
	Code              string
	SourcePath        string
	IsReading         bool
	HasStatic         bool
	HasDynamic        bool
	ReadingSectionIDs []string
}

// InspectAllFormCodes evaluates every registered Gallery catalog form using
// one temporary Gallery state.
func InspectAllFormCodes() map[string]FormCodeInspection {
	catalog := Catalog()
	s := New()
	defer s.Close()
	s.locale = "en"
	out := make(map[string]FormCodeInspection, len(catalog))
	for _, entry := range catalog {
		out[entry.Code] = inspectCatalogEntry(s, entry)
	}
	return out
}

func inspectCatalogEntry(s *State, entry CatalogEntry) FormCodeInspection {
	if entry.readingSections != nil {
		sections := entry.readingSections(s)
		ids := make([]string, len(sections))
		for i, sec := range sections {
			ids[i] = sec.ID
		}
		return FormCodeInspection{IsReading: true, ReadingSectionIDs: ids}
	}
	if entry.sections == nil {
		return FormCodeInspection{}
	}
	detail := entry.sections(s)
	_, srcPath, _ := compiledGalleryExample(entry.Code)
	return FormCodeInspection{
		Code:       detail.Code,
		SourcePath: srcPath,
		HasStatic:  detail.Code != "",
		HasDynamic: detail.BuildCode != nil,
	}
}
