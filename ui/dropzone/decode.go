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
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

const (
	maxThumbnailDecodeBytes = 16 * 1024 * 1024
	maxThumbnailDimension   = 4096
	maxThumbnailPixels      = 16_777_216 // 4096 * 4096
)

// PreparePaths reads local file metadata and decodes bounded image preview bitmaps
// without touching UI state, making it safe to run on a background worker goroutine
// before publishing the resulting slice to State.AddCandidates on the UI thread.
// Pass a BCP 47 locale tag, such as "en" or "zh-Hans", for read errors. An
// empty locale defaults to "zh-Hans". If discarding the candidates before
// handoff, call ReleasePixels on each non-nil prepared Thumbnail.
func PreparePaths(paths []string, locale string) []Candidate {
	cands, _ := preparePathsWithStats(paths, locale, Rules{}, nil)
	return cands
}

func preparePathsWithStats(paths []string, locale string, rules Rules, lease *preparationLease) ([]Candidate, int) {
	if len(paths) == 0 {
		return nil, 0
	}
	if locale == "" {
		locale = "zh-Hans"
	}
	unreadableMsg := i18n.Catalog.Format(locale, "dropzoneUnreadable", nil)
	candidates := make([]Candidate, 0, len(paths))
	skippedDirs := 0
	for _, path := range paths {
		if lease.canceled() {
			break
		}
		if path == "" {
			continue
		}
		base := filepath.Base(path)
		info, err := os.Stat(path)
		if err != nil {
			candidates = append(candidates, Candidate{
				Name:         base,
				Path:         path,
				MIMEType:     InferMIMEType(base),
				Source:       SourcePath,
				ReadError:    unreadableMsg,
				thumbChecked: true,
			})
			continue
		}
		if info.IsDir() {
			skippedDirs++
			continue
		}
		mime := InferMIMEType(info.Name())
		var bmp *ui.Bitmap
		if !lease.canceled() && MatchesAccept(rules.Accept, info.Name(), mime) &&
			(rules.MaxSize <= 0 || info.Size() <= rules.MaxSize) &&
			decodableBitmapExtension(info.Name(), mime) && info.Size() > 0 && info.Size() <= maxThumbnailDecodeBytes {
			bmp = decodeFileBitmapReserved(path, lease)
		}
		candidates = append(candidates, Candidate{
			Name:         info.Name(),
			Size:         info.Size(),
			MIMEType:     mime,
			Path:         path,
			Source:       SourcePath,
			Thumbnail:    bmp,
			prepared:     newCandidatePreparation(bmp, nil),
			thumbChecked: true,
			modNano:      info.ModTime().UnixNano(),
		})
	}
	return candidates, skippedDirs
}

// PreparePNGBytes clones pngData, validates that it is a decodable PNG image,
// and decodes a bounded preview bitmap without touching UI state, making it safe
// to run on a background worker goroutine. The returned Data is independent
// of the bytes the bitmap retains for redraws. Pass a BCP 47 locale tag for
// the fallback filename when name is blank. An empty locale defaults to
// "zh-Hans". If discarding the candidate before passing it to
// State.AddCandidates, call ReleasePixels on its non-nil prepared Thumbnail.
func PreparePNGBytes(name string, pngData []byte, locale string) (Candidate, bool) {
	cand, ok, _ := preparePNGBytes(name, bytes.Clone(pngData), locale, Rules{}, nil)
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
func preparePNGBytes(name string, pngData []byte, locale string, rules Rules, lease *preparationLease) (Candidate, bool, bool) {
	if len(pngData) == 0 || lease.canceled() {
		return Candidate{}, false, false
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(pngData))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return Candidate{}, false, true
	}
	if locale == "" {
		locale = "zh-Hans"
	}
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		trimmed = i18n.Catalog.Format(locale, "dropzoneClipboardImage", nil)
	}
	var bmp *ui.Bitmap
	if MatchesAccept(rules.Accept, trimmed, "image/png") && (rules.MaxSize <= 0 || int64(len(pngData)) <= rules.MaxSize) {
		if len(pngData) <= maxThumbnailDecodeBytes && validBitmapDimensions(cfg.Width, cfg.Height) {
			if lease.canceled() {
				return Candidate{}, false, false
			}
			if lease.reserve(int64(cfg.Width) * int64(cfg.Height) * 4) {
				decoded, decErr := ui.DecodeBitmap(pngData)
				if decErr != nil {
					return Candidate{}, false, true
				}
				bmp = decoded
			}
		}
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
	return decodeFileBitmapReserved(path, nil)
}

func decodeFileBitmapReserved(path string, lease *preparationLease) *ui.Bitmap {
	if lease.canceled() {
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
	if lease.canceled() || !lease.reserve(info.Size()) {
		return nil
	}
	// Do not let a file growing after Stat exceed its encoded-byte reservation.
	raw, err := io.ReadAll(io.LimitReader(f, info.Size()+1))
	if err != nil || len(raw) == 0 || int64(len(raw)) > info.Size() || lease.canceled() {
		return nil
	}
	return decodeBoundedBitmapReserved(raw, lease)
}

func decodeBoundedBitmap(clonedData []byte) *ui.Bitmap {
	return decodeBoundedBitmapReserved(clonedData, nil)
}

func decodeBoundedBitmapReserved(clonedData []byte, lease *preparationLease) *ui.Bitmap {
	if len(clonedData) == 0 || len(clonedData) > maxThumbnailDecodeBytes {
		return nil
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(clonedData))
	if err != nil || !validBitmapDimensions(cfg.Width, cfg.Height) {
		return nil
	}
	if lease.canceled() || !lease.reserve(int64(cfg.Width)*int64(cfg.Height)*4) {
		return nil
	}
	bmp, err := ui.DecodeBitmap(clonedData)
	if err != nil {
		return nil
	}
	return bmp
}

func validBitmapDimensions(w, h int) bool {
	if w <= 0 || h <= 0 || w > maxThumbnailDimension || h > maxThumbnailDimension {
		return false
	}
	return int64(w)*int64(h) <= maxThumbnailPixels
}
