package dropzone

import (
	"compress/zlib"
	"encoding/binary"
	"hash/crc32"
	"image"
	"io"
)

// pngIDAT reads the compressed stream across consecutive, already checked
// IDAT chunks without copying their contents or allocating per chunk.
type pngIDAT struct {
	chunks []byte
	data   []byte
}

// Read advances through the payloads, skipping each chunk header and CRC.
func (r *pngIDAT) Read(p []byte) (int, error) {
	for len(r.data) == 0 {
		if len(r.chunks) == 0 {
			return 0, io.EOF
		}
		size := int(binary.BigEndian.Uint32(r.chunks))
		r.data = r.chunks[8 : 8+size]
		r.chunks = r.chunks[12+size:]
	}
	n := copy(p, r.data)
	r.data = r.data[n:]
	return n, nil
}

// png.DecodeConfig has checked the signature and IHDR. Verify the rest of
// the chunk envelope even for files too large to render a preview.
func pngImageData(data []byte) []byte {
	depth, kind := data[24], data[25]
	palette := 0
	var transparent bool
	start, end := 0, 0
	for pos := 33; len(data)-pos >= 12; {
		chunk := data[pos:]
		n := int(binary.BigEndian.Uint32(chunk))
		if n < 0 || n > len(chunk)-12 || crc32.ChecksumIEEE(chunk[4:n+8]) != binary.BigEndian.Uint32(chunk[8+n:]) {
			return nil
		}
		switch string(chunk[4:8]) {
		case "PLTE":
			if palette != 0 || transparent || start != 0 || kind == 0 || kind == 4 || n == 0 || n > 768 || n%3 != 0 || (kind == 3 && n/3 > 1<<depth) {
				return nil
			}
			palette = n / 3
		case "tRNS":
			if transparent || start != 0 {
				return nil
			}
			switch kind {
			case 0:
				if n != 2 {
					return nil
				}
			case 2:
				if n != 6 {
					return nil
				}
			case 3:
				if palette == 0 || n > palette {
					return nil
				}
			default:
				return nil
			}
			transparent = true
		case "IDAT":
			if kind == 3 && palette == 0 {
				return nil
			}
			if start == 0 {
				start = pos
			} else if end != pos {
				return nil
			}
			end = pos + n + 12
		case "IEND":
			if n != 0 || start == 0 {
				return nil
			}
			return data[start:end]
		default:
			if chunk[4]&0x20 == 0 { // Unknown critical chunk.
				return nil
			}
		}
		pos += 12 + n
	}
	return nil
}

// Validate the zlib checksum, exact row lengths and filter bytes without
// reconstructing pixels. The expansion limit bounds work, not a pixel buffer.
func validPNGScanlines(chunks []byte, cfg image.Config, header []byte, lease *preparationLease, done <-chan struct{}) bool {
	z, err := zlib.NewReader(&pngIDAT{chunks: chunks})
	if err != nil {
		return false
	}
	defer z.Close()
	channels := [...]int64{1, 0, 3, 1, 2, 0, 4}
	bits := int64(header[24]) * channels[header[25]]
	type pass struct{ x, y, dx, dy int64 }
	passes := []pass{{0, 0, 1, 1}}
	if header[28] == 1 {
		// Adam7 stores seven independently filtered subimages.
		passes = []pass{{0, 0, 8, 8}, {4, 0, 8, 8}, {0, 4, 4, 8}, {2, 0, 4, 4}, {0, 2, 2, 4}, {1, 0, 2, 2}, {0, 1, 1, 2}}
	}
	var scratch [32 << 10]byte
	budget := int64(512 << 20)
	for _, p := range passes {
		w := (int64(cfg.Width) - p.x + p.dx - 1) / p.dx
		h := (int64(cfg.Height) - p.y + p.dy - 1) / p.dy
		if w <= 0 || h <= 0 {
			continue
		}
		stride := 1 + (w*bits+7)/8
		if h > budget/stride {
			return false
		}
		left := h * stride
		budget -= left
		var filter int64
		for left > 0 {
			n := min(left, int64(len(scratch)))
			if lease.Canceled() || batchCanceled(done) {
				return false
			}
			if _, err := io.ReadFull(z, scratch[:n]); err != nil {
				return false
			}
			for filter < n {
				if scratch[filter] > 4 {
					return false
				}
				filter += stride
			}
			filter -= n
			left -= n
		}
	}
	n, err := z.Read(scratch[:1])
	return n == 0 && err == io.EOF
}
