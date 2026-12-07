package markdowneditor

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uikernel/mdroundtrip"
)

func (s *State) closeOverlays() {
	s.toolbarState.Close()
	s.linkOpen = false
	s.wasLinkOpen = false
	s.linkURL = ""
	s.linkHasExisting = false
	s.slashOpen = false
	s.slashQuery = ""
	s.slashIndex = 0
	s.hasSlashDismiss = false
}

func (s *State) ensureReady() {
	if s.mode == "" {
		s.mode = ModeRich
	}
	s.modeSel = normalizeMode(s.mode)
	if s.modeSel == ModeSource {
		if !s.sourceLoaded || s.sourceState.Buffer == nil {
			s.loadSource(s.raw)
		}
	} else {
		s.ensureRichLoaded()
	}
}

func (s *State) ensureRichLoaded() {
	if s.richLoaded && s.doc != nil {
		return
	}
	fm, body := mdroundtrip.SplitFrontmatter(s.raw)
	s.frontmatter = fm
	s.hadTrailingNewline = strings.HasSuffix(s.raw, "\n")
	s.loadRichBody(body, s.raw)
}

func (s *State) nextParagraphID() string {
	s.nextParaSeq++
	return "p" + strconv.FormatUint(s.nextParaSeq, 10)
}

func (s *State) loadRichBody(body, snapshotRaw string) {
	if s.doc == nil {
		s.doc = richtext.NewDocument(richtext.Text{})
	}
	s.doc.IdentifyParagraphs(s.nextParagraphID)
	s.doc.SetText(richtext.ParseMarkdown(body))
	s.doc.SetSelection(0, 0)
	t := s.doc.Text()
	s.indexBlockLanguages(t, mdroundtrip.ExtractCodeBlocks(body))
	s.richSnapshotRaw = snapshotRaw
	s.richSnapshotText = t
	s.cachedRichVer = 0
	s.cachedRichMD = ""
	s.richLoaded = true
}

func (s *State) ensureSourcePrefs() {
	if s.sourcePrefsInited {
		return
	}
	s.sourceState.SoftWrap = true
	s.sourceState.KeepScrollbars = true
	s.sourceState.NoScrollPastEnd = true
	s.sourcePrefsInited = true
}

func (s *State) loadSource(raw string) {
	s.ensureSourcePrefs()
	buf := editor.NewBuffer(raw)
	buf.SetLanguage(editor.LanguageNamed("markdown"))
	s.sourceState.Buffer = buf
	s.sourceSnapshotRaw = raw
	s.sourceSnapshotVer = buf.Version()
	s.lastSourceVersion = s.sourceSnapshotVer
	s.cachedSourceBuf = nil
	s.cachedSourceVer = 0
	s.cachedSourceMD = ""
	s.sourceLoaded = true
}

func (s *State) sourceMarkdown() string {
	if !s.sourceLoaded || s.sourceState.Buffer == nil {
		return s.raw
	}
	buf := s.sourceState.Buffer
	ver := buf.Version()
	if ver == s.sourceSnapshotVer {
		return s.sourceSnapshotRaw
	}
	if s.cachedSourceBuf == buf && s.cachedSourceVer == ver {
		return s.cachedSourceMD
	}
	md := buf.String()
	s.cachedSourceBuf = buf
	s.cachedSourceVer = ver
	s.cachedSourceMD = md
	return md
}

func (s *State) exportRichMarkdown() string {
	if !s.richLoaded || s.doc == nil {
		return s.raw
	}
	t := s.doc.Text()
	if t.Same(s.richSnapshotText) {
		return s.richSnapshotRaw
	}
	ver := s.doc.Version()
	if s.cachedRichVer == ver && ver != 0 {
		return s.cachedRichMD
	}
	exported := t.Markdown()
	if langs := s.collectBlockLanguages(t); len(langs) > 0 {
		exported = mdroundtrip.InjectFenceLanguages(exported, langs)
	}
	out := mdroundtrip.JoinFrontmatter(s.frontmatter, exported)
	if s.hadTrailingNewline && out != "" && !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	s.cachedRichVer = ver
	s.cachedRichMD = out
	return out
}

func (s *State) flushPendingDocInSource() {
	if normalizeMode(s.mode) != ModeSource {
		return
	}
	if !s.richLoaded || s.doc == nil || s.doc.Version() == s.richSyncedFromSourceVer {
		return
	}
	cur := s.exportRichMarkdown()
	s.raw = cur
	s.loadSource(cur)
	s.richSyncedFromSourceVer = s.doc.Version()
	s.sourceDocSyncedBuf = s.sourceState.Buffer
	s.sourceDocSyncedVer = s.sourceState.Buffer.Version()
	s.reportValid = false
	s.countsValid = false
}

func (s *State) isSourceModified() bool {
	return s.sourceLoaded && s.sourceState.Buffer != nil && s.sourceState.Buffer.Version() != s.sourceSnapshotVer
}

func (s *State) indexBlockLanguages(t richtext.Text, blocks []mdroundtrip.CodeBlockDesc) {
	clear(s.blockLangs)
	hasTagged := false
	for _, b := range blocks {
		if b.Fenced && b.Language != "" {
			hasTagged = true
			break
		}
	}
	if !hasTagged {
		return
	}
	if s.blockLangs == nil {
		s.blockLangs = make(map[string]string)
	}
	blockIdx := 0
	consumed := 0
	for _, p := range t.Paragraphs() {
		if !p.Style.CodeBlock {
			if consumed > 0 {
				blockIdx++
				consumed = 0
			}
			continue
		}
		if blockIdx >= len(blocks) {
			continue
		}
		b := blocks[blockIdx]
		lang := ""
		if b.Fenced {
			lang = b.Language
		}
		if p.Style.ID != "" {
			s.blockLangs[p.Style.ID] = lang
		}
		consumed++
		if consumed >= max(1, b.LineCount) {
			blockIdx++
			consumed = 0
		}
	}
}

func (s *State) collectBlockLanguages(t richtext.Text) []string {
	if len(s.blockLangs) == 0 {
		return nil
	}
	var langs []string
	inCode := false
	resolved := false
	runLang := ""
	for _, p := range t.Paragraphs() {
		if p.Style.CodeBlock {
			if !inCode {
				inCode = true
				resolved = false
				runLang = ""
			}
			if !resolved && p.Style.ID != "" {
				if lang, ok := s.blockLangs[p.Style.ID]; ok {
					runLang = lang
					resolved = true
				}
			}
		} else if inCode {
			langs = append(langs, runLang)
			inCode = false
		}
	}
	if inCode {
		langs = append(langs, runLang)
	}
	return langs
}

func (s *State) activeVersion(mode Mode) uint64 {
	if mode == ModeSource {
		if s.sourceLoaded && s.sourceState.Buffer != nil {
			return s.sourceState.Buffer.Version()
		}
		return 0
	}
	if s.richLoaded && s.doc != nil {
		return s.doc.Version()
	}
	return 0
}

func (s *State) ensureReport() {
	mode := normalizeMode(s.mode)
	ver := s.activeVersion(mode)
	if s.reportValid && s.reportMode == mode && s.reportVersion == ver {
		return
	}
	s.report = mdroundtrip.Inspect(s.Markdown())
	s.reportValid = true
	s.reportMode = mode
	s.reportVersion = ver
}

func (s *State) ensureCounts() {
	mode := normalizeMode(s.mode)
	ver := s.activeVersion(mode)
	if s.countsValid && s.countsMode == mode && s.countsVersion == ver {
		return
	}
	var text string
	if mode == ModeSource {
		text = s.Markdown()
	} else if s.richLoaded && s.doc != nil {
		text = s.doc.Text().PlainText()
	} else {
		_, body := mdroundtrip.SplitFrontmatter(s.raw)
		text = body
	}
	s.wordCount, s.charCount = mdroundtrip.CountWordsAndRunes(text)
	s.countsValid = true
	s.countsMode = mode
	s.countsVersion = ver
}

func (s *State) syncRichState() {
	if s.doc == nil {
		return
	}
	s.cachedRichVer = 0
	s.reportValid = false
	s.countsValid = false
	s.ensureReport()
	s.ensureCounts()
}

func (s *State) syncSourceState() {
	if s.sourceState.Buffer == nil {
		return
	}
	s.lastSourceVersion = s.sourceState.Buffer.Version()
	s.reportValid = false
	s.countsValid = false
	s.ensureReport()
	s.ensureCounts()
}

func (s *State) commitRichEdit(beforeVersion uint64, onChange func(string)) {
	if s.doc == nil || s.doc.Version() == beforeVersion {
		return
	}
	s.syncRichState()
	if onChange != nil {
		onChange(s.Markdown())
	}
}
