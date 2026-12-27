package dropzone

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	_ "golang.org/x/image/webp"
)

const maxThumbnailDecodeBytes = dropzonecore.MaxThumbnailDecodeBytes

// PreparePaths reads local file metadata and decodes bounded image preview bitmaps
// without touching UI state, making it safe to run on a background worker goroutine
// before publishing the resulting slice to State.AddCandidates on the UI thread.
// Pass a BCP 47 locale tag, such as "en" or "zh-Hans", for read errors. An
// empty locale defaults to "zh-Hans". If discarding the candidates before
// handoff, call ReleasePixels on each non-nil prepared Thumbnail.
func PreparePaths(paths []string, locale string) []Candidate {
	cands, _ := preparePathsWithStats(paths, locale, Rules{}, pathPreparation{})
	return cands
}

type pathPreparation struct {
	lease    *preparationLease
	done     <-chan struct{}
	admitter *dropzonecore.BatchAdmitter
}

func (p pathPreparation) canceled() bool {
	return p.lease.Canceled() || batchCanceled(p.done)
}

func preparePathsWithStats(paths []string, locale string, rules Rules, plan pathPreparation) ([]Candidate, int) {
	if len(paths) == 0 {
		return nil, 0
	}
	locale = i18n.NormalizeLocale(locale)
	unreadableMsg := i18n.Catalog.Format(locale, "dropzoneUnreadable", nil)
	candidates := make([]Candidate, 0, len(paths))
	skippedDirs := 0
	for _, path := range paths {
		if plan.canceled() {
			break
		}
		if path == "" {
			continue
		}
		cand := Candidate{Path: path, Source: SourcePath, thumbChecked: true}
		info, err := os.Stat(path)
		if err != nil {
			cand.Name = filepath.Base(path)
			cand.ReadError = unreadableMsg
			cand.readFailure = unreadableMsg
		} else if info.IsDir() {
			skippedDirs++
			continue
		} else {
			cand.Name = info.Name()
			cand.Size = info.Size()
			cand.modNano = info.ModTime().UnixNano()
		}
		cand.MIMEType = InferMIMEType(cand.Name)
		// Keep even rejected metadata for live validation and error feedback.
		// Only spend the preview budget on files that can take a slot.
		var preview bool
		if plan.admitter != nil {
			admitted, decision := plan.admitter.Evaluate(cand.validationInput())
			preview = decision == dropzonecore.AdmitOK && !admitted.TooLarge && !admitted.Unreadable
		} else {
			preview = MatchesAccept(rules.Accept, cand.Name, cand.MIMEType) && (rules.MaxSize <= 0 || cand.Size <= rules.MaxSize)
		}
		if preview && cand.Size > 0 && cand.Size <= maxThumbnailDecodeBytes && decodableBitmapExtension(cand.Name, cand.MIMEType) {
			cand.Thumbnail = plan.decodeFile(path)
			cand.prepared = newCandidatePreparation(cand.Thumbnail, nil)
		}
		candidates = append(candidates, cand)
	}
	return candidates, skippedDirs
}

// PreparePNGBytes clones pngData, validates that it is a decodable PNG image,
// and decodes an optional preview. Validation accepts up to 64 MiB encoded
// and up to 512 MiB of filtered scanlines. Images exceeding the preview
// limits can still be attached without a bitmap. It is safe
// to run on a background worker goroutine. The returned Data is independent
// of the bytes the bitmap retains for redraws. Pass a BCP 47 locale tag for
// the fallback filename when name is blank. An empty locale defaults to
// "zh-Hans". If discarding the candidate before passing it to
// State.AddCandidates, call ReleasePixels on its non-nil prepared Thumbnail.
func PreparePNGBytes(name string, pngData []byte, locale string) (Candidate, bool) {
	if len(pngData) > maxPreparationBytes {
		return Candidate{}, false
	}
	cand, ok, _ := preparePNGBytes(name, bytes.Clone(pngData), locale, Rules{}, nil, nil)
	if cand.Thumbnail != nil {
		// DecodeBitmap keeps its input for redraws after ReleasePixels.
		// Give the host separate writable bytes for the public candidate.
		cand.Data = bytes.Clone(cand.Data)
	} else {
		// Without a bitmap, the host can take the preparation buffer itself.
		cand.prepared = nil
	}
	return cand, ok
}

// preparePNGBytes takes ownership of pngData for the file and its optional bitmap.
func preparePNGBytes(name string, pngData []byte, locale string, rules Rules, lease *preparationLease, done <-chan struct{}) (Candidate, bool, bool) {
	if len(pngData) == 0 || lease.Canceled() || batchCanceled(done) {
		return Candidate{}, false, false
	}
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		trimmed = i18n.Catalog.Format(i18n.NormalizeLocale(locale), "dropzoneClipboardImage", nil)
	}
	preview := MatchesAccept(rules.Accept, trimmed, "image/png") &&
		(rules.MaxSize <= 0 || int64(len(pngData)) <= rules.MaxSize)
	// Admission can change while a queued item is waiting for delivery.
	// Check integrity even when the current rules preclude a preview.
	cfg, err := png.DecodeConfig(bytes.NewReader(pngData))
	if err != nil {
		return Candidate{}, false, true
	}
	chunks := pngImageData(pngData)
	if chunks == nil {
		return Candidate{}, false, true
	}
	var bmp *ui.Bitmap
	if preview && len(pngData) <= maxThumbnailDecodeBytes {
		bmp, err = previewBitmap(pngData, cfg, lease, done)
		if err != nil {
			return Candidate{}, false, true
		}
	}
	if bmp == nil && !validPNGScanlines(chunks, cfg, pngData, lease, done) {
		return Candidate{}, false, !lease.Canceled() && !batchCanceled(done)
	}
	return Candidate{
		Name:         trimmed,
		Size:         int64(len(pngData)),
		MIMEType:     "image/png",
		Data:         pngData,
		prepared:     newCandidatePreparation(bmp, pngData),
		Source:       SourceClipboardImage,
		Thumbnail:    bmp,
		thumbChecked: true,
	}, true, false
}

func decodeCandidateBytes(path string, clonedData []byte) *ui.Bitmap {
	if len(clonedData) > 0 {
		return decodeBoundedBitmap(clonedData)
	}
	if path != "" {
		return decodeFileBitmap(path)
	}
	return nil
}

func decodeFileBitmap(path string) *ui.Bitmap {
	return pathPreparation{}.decodeFile(path)
}

func (p pathPreparation) decodeFile(path string) *ui.Bitmap {
	if p.canceled() {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.IsDir() || info.Size() <= 0 || info.Size() > maxThumbnailDecodeBytes {
		return nil
	}
	if p.canceled() || !p.lease.Reserve(info.Size()) {
		return nil
	}
	// Do not let a file growing after Stat exceed its encoded-byte reservation.
	raw, err := io.ReadAll(io.LimitReader(f, info.Size()+1))
	if err != nil || len(raw) == 0 || int64(len(raw)) > info.Size() || p.canceled() {
		return nil
	}
	return p.decodeBytes(raw)
}

func decodeBoundedBitmap(clonedData []byte) *ui.Bitmap {
	return pathPreparation{}.decodeBytes(clonedData)
}

func (p pathPreparation) decodeBytes(clonedData []byte) *ui.Bitmap {
	if len(clonedData) == 0 || len(clonedData) > maxThumbnailDecodeBytes {
		return nil
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(clonedData))
	if err != nil || p.canceled() {
		return nil
	}
	bmp, _ := previewBitmap(clonedData, cfg, p.lease, p.done)
	return bmp
}

// A skipped preview is not a decoding failure. Reserve both the decoded
// pixels and their RGBA conversion before entering the bitmap decoder.
func previewBitmap(data []byte, cfg image.Config, lease *preparationLease, done <-chan struct{}) (*ui.Bitmap, error) {
	if !dropzonecore.ValidBitmapDimensions(cfg.Width, cfg.Height) || lease.Canceled() || batchCanceled(done) {
		return nil, nil
	}
	if lease == nil {
		lease = admitPreparation(int64(len(data)))
		if lease == nil {
			return nil, nil
		}
		defer lease.Release()
	}
	decoded := int64(4)
	if len(data) >= 29 && bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) {
		if data[24] == 16 {
			decoded = 8
		}
		if data[28] == 1 {
			decoded *= 2
		} // Adam7 also decodes the individual passes.
	}
	if !lease.Reserve(int64(cfg.Width) * int64(cfg.Height) * (decoded + 4)) {
		return nil, nil
	}
	return ui.DecodeBitmap(data)
}
