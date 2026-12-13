package dropzone

import (
	"sync"
	"weak"

	"github.com/egoist/mygo/ui"
)

// Copies of a prepared candidate share its bitmap identity. Replacing the
// public Thumbnail must let the displaced bitmap go when nobody else keeps it.
type candidatePreparation struct {
	bitmap weak.Pointer[ui.Bitmap]

	mu         sync.Mutex // Copies can be delivered to independent receivers.
	png        []byte     // Private file bytes shared with the decoded PNG.
	selections int        // Selections currently managing this bitmap.
}

func newCandidatePreparation(bmp *ui.Bitmap, png []byte) *candidatePreparation {
	if bmp == nil && len(png) == 0 {
		return nil
	}
	return &candidatePreparation{bitmap: weak.Make(bmp), png: png}
}

func (c Candidate) hasPreparedThumbnail() bool {
	return c.Thumbnail != nil && c.prepared != nil && c.Thumbnail == c.prepared.bitmap.Value()
}

// handoff records only the bitmap actually offered and returns the private PNG
// encoding, if any, for comparison with the host's writable Data.
func (c Candidate) handoff(offered map[*ui.Bitmap]*candidatePreparation) []byte {
	p := c.prepared
	if p == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	png := p.png
	if c.hasPreparedThumbnail() {
		offered[c.Thumbnail] = p
	} else {
		p.png = nil
	}
	return png
}

func (c Candidate) decodeThumbnail() *ui.Bitmap {
	if c.thumbChecked || c.Size > maxThumbnailDecodeBytes || !decodableBitmapExtension(c.Name, c.MIMEType) {
		return nil
	}
	return decodeCandidateBytes(c.Path, c.Data)
}

func (p *candidatePreparation) discard(bmp *ui.Bitmap) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.png = nil
	if bmp != nil && p.selections == 0 {
		bmp.ReleasePixels()
	}
}

func releasePreparedCandidates(candidates []Candidate) {
	for i := range candidates {
		c := &candidates[i]
		if c.prepared == nil {
			continue
		}
		var bmp *ui.Bitmap
		if c.hasPreparedThumbnail() {
			bmp = c.Thumbnail
			c.Thumbnail = nil
		}
		c.prepared.discard(bmp)
		c.prepared = nil
	}
}

type thumbnailUse struct {
	rows  int
	owner *candidatePreparation
}

type thumbnailSelection struct {
	uses  map[*ui.Bitmap]thumbnailUse
	owned int
}

func (s *thumbnailSelection) retain(bmp *ui.Bitmap) {
	if bmp == nil {
		return
	}
	if s.uses == nil {
		s.uses = make(map[*ui.Bitmap]thumbnailUse)
	}
	use := s.uses[bmp]
	use.rows++
	s.uses[bmp] = use
}

// adopt attaches ownership to existing rows without adding a row. The original
// may be refused as a new file while another row still borrows that bitmap.
func (s *thumbnailSelection) adopt(bmp *ui.Bitmap, owner *candidatePreparation) bool {
	use := s.uses[bmp]
	if use.rows == 0 {
		return false
	}
	if use.owner == nil {
		owner.mu.Lock()
		owner.selections++
		owner.mu.Unlock()
		use.owner = owner
		s.uses[bmp] = use
		s.owned++
	}
	return true
}

// A snapshot can lend the same preview to live rows and multiple stashes.
func (s *State) adoptThumbnail(bmp *ui.Bitmap, owner *candidatePreparation) bool {
	kept := s.thumbs.adopt(bmp, owner)
	s.core.ForEachStashedAux(func(aux any) {
		if t, ok := aux.(*thumbnailSelection); ok && t != nil && t.adopt(bmp, owner) {
			kept = true
		}
	})
	return kept
}

func (s *State) removeThumbnail(bmp *ui.Bitmap) {
	t := &s.thumbs
	use, ok := t.uses[bmp]
	if !ok {
		return
	}
	if use.rows > 1 {
		use.rows--
		t.uses[bmp] = use
		return
	}
	delete(t.uses, bmp)
	if use.owner != nil {
		s.adoptThumbnail(bmp, use.owner)
		use.owner.release(bmp)
		t.owned--
	}
}

func (s *thumbnailSelection) retire(remaining *State) {
	for bmp, use := range s.uses {
		if use.owner != nil {
			if remaining != nil {
				remaining.adoptThumbnail(bmp, use.owner)
			}
			use.owner.release(bmp)
		}
	}
	*s = thumbnailSelection{}
}

func (p *candidatePreparation) release(bmp *ui.Bitmap) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.selections--
	if p.selections == 0 {
		p.png = nil
		bmp.ReleasePixels()
	}
}
