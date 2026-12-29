package main

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"slices"
	"strings"
)

// catalogInputs holds the bytes of one request. The version and the catalog
// built on a miss describe the same reads, including the optional example asset
// and component guides.
type catalogInputs struct {
	packages []goPackageFiles
	gallery  goPackageFiles
	zh, en   []byte
	snapshot []byte
	examples exampleAsset
	guides   []guideSourceFile
}

// catalogVersion tracks independent SHA-256 fingerprints for code/data inputs
// and component Markdown guides.
type catalogVersion struct {
	code   [sha256.Size]byte
	guides [sha256.Size]byte
}

func readCatalogInputs(source fs.FS) (catalogInputs, error) {
	in, _, err := scanCatalogInputs(source, true)
	return in, err
}

// inputScanner uses the same file order and length-delimited fingerprint
// for streaming validation and for the bytes retained to build a catalog.
type inputScanner struct {
	source fs.FS
	stamp  *catalogStamp
	keep   bool
	buf    []byte
	h, fh  hash.Hash
	num    [8]byte
	sum    [sha256.Size]byte
	strBuf [256]byte
}

func newInputScanner(source fs.FS, keep bool) inputScanner {
	s := inputScanner{source: source, keep: keep, h: sha256.New()}
	if _, custom := source.(fs.ReadFileFS); !keep && !custom {
		s.buf = make([]byte, 64<<10)
		s.fh = sha256.New()
	}
	return s
}

func (s *inputScanner) addByte(b byte) {
	if s.stamp != nil {
		return
	}
	s.num[0] = b
	_, _ = s.h.Write(s.num[:1])
}

func (s *inputScanner) addUint64(v uint64) {
	binary.LittleEndian.PutUint64(s.num[:], v)
	_, _ = s.h.Write(s.num[:])
}

func (s *inputScanner) addString(str string) {
	if s.stamp != nil {
		return
	}
	s.addUint64(uint64(len(str)))
	for len(str) > 0 {
		n := copy(s.strBuf[:], str)
		_, _ = s.h.Write(s.strBuf[:n])
		str = str[n:]
	}
}

func (s *inputScanner) digestFile(name string) ([]byte, uint64, error) {
	if s.buf == nil {
		data, err := fs.ReadFile(s.source, name)
		if err != nil {
			return nil, 0, err
		}
		s.sum = sha256.Sum256(data)
		n := uint64(len(data))
		if !s.keep {
			data = nil
		}
		return data, n, nil
	}
	file, err := s.source.Open(name)
	if err != nil {
		return nil, 0, err
	}
	defer file.Close()
	s.fh.Reset()
	var total uint64
	for {
		n, readErr := file.Read(s.buf)
		if n > 0 {
			_, _ = s.fh.Write(s.buf[:n])
			total += uint64(n)
		}
		if readErr == io.EOF {
			s.fh.Sum(s.sum[:0])
			return nil, total, nil
		}
		if readErr != nil {
			return nil, 0, readErr
		}
	}
}

func (s *inputScanner) addFile(name string, entry fs.DirEntry) ([]byte, error) {
	if s.stamp != nil {
		return nil, s.stamp.record(s.source, name, entry)
	}
	data, total, err := s.digestFile(name)
	if err != nil {
		return nil, err
	}
	s.addUint64(total)
	_, _ = s.h.Write(s.sum[:])
	return data, nil
}

// walkPublicPackageDirs visits each public package directory under ui/ and x/
// in lexical order with one fs.ReadDir per directory.
func (s *inputScanner) walkPublicPackageDirs(visit func(dir string, entries []fs.DirEntry) error) error {
	for _, root := range publicPackageRoots {
		info, err := fs.Stat(s.source, root)
		if err != nil {
			if root != "ui" && errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return err
		}
		if !info.IsDir() {
			continue
		}
		if err := s.walkPublicPackageDir(root, true, visit); err != nil {
			return err
		}
	}
	return nil
}

func skipPublicPackageSubdir(name string, isRoot bool) bool {
	if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata" || name == "internal" {
		return true
	}
	return !isRoot && name == "svg"
}

func (s *inputScanner) walkPublicPackageDir(dir string, isRoot bool, visit func(dir string, entries []fs.DirEntry) error) error {
	entries, err := fs.ReadDir(s.source, dir)
	if err != nil {
		if isRoot && dir != "ui" && errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			if skipPublicPackageSubdir(name, isRoot) {
				continue
			}
			if err := s.walkPublicPackageDir(s.join(dir, name), false, visit); err != nil {
				return err
			}
			continue
		}
		if name == "doc.go" && isPublicPackagePath(dir) {
			if err := visit(dir, entries); err != nil {
				return err
			}
		}
	}
	return nil
}

func scanCatalogInputs(source fs.FS, keep bool) (catalogInputs, catalogVersion, error) {
	s := newInputScanner(source, keep)
	in, version, err := s.scanCode()
	if err == nil {
		in.guides, version.guides, err = s.scanGuides()
	}
	return in, version, err
}

func (s *inputScanner) scanCode() (catalogInputs, catalogVersion, error) {
	var in catalogInputs
	var version catalogVersion
	keep := s.keep

	scanPackage := func(dir string, entries []fs.DirEntry) (goPackageFiles, error) {
		var pkg goPackageFiles
		if keep {
			pkg.dir = dir
		}
		s.addString(dir)
		for _, entry := range entries {
			if !isProductionGo(entry) {
				continue
			}
			name := s.join(dir, entry.Name())
			s.addByte(1)
			s.addString(name)
			data, err := s.addFile(name, entry)
			if err != nil {
				return pkg, err
			}
			if keep {
				pkg.files = append(pkg.files, goSourceFile{name: name, data: data})
			}
		}
		s.addByte(0)
		return pkg, nil
	}

	err := s.walkPublicPackageDirs(func(dir string, entries []fs.DirEntry) error {
		s.addByte(1)
		pkg, err := scanPackage(dir, entries)
		if err == nil && keep {
			in.packages = append(in.packages, pkg)
		}
		return err
	})
	if err != nil {
		return in, version, err
	}
	s.addByte(0)

	galleryEntries, err := fs.ReadDir(s.source, "internal/gallery")
	if errors.Is(err, fs.ErrNotExist) {
		// The Gallery is a nested module and is omitted from module zips.
		s.addString(gallerySnapshotPath)
		in.snapshot, err = s.addFile(gallerySnapshotPath, nil)
		if err != nil {
			return in, version, fmt.Errorf("read %s: %w; use --root with a full checkout", gallerySnapshotPath, err)
		}
	} else {
		if err != nil {
			return in, version, err
		}
		if in.gallery, err = scanPackage("internal/gallery", galleryEntries); err != nil {
			return in, version, err
		}
		if in.zh, err = s.addFile("internal/gallery/locales/zh-Hans.json", nil); err != nil {
			return in, version, err
		}
		if in.en, err = s.addFile("internal/gallery/locales/en.json", nil); err != nil {
			return in, version, err
		}
	}
	if s.stamp != nil {
		err := s.stamp.record(s.source, galleryExamplesPath, nil)
		if errors.Is(err, fs.ErrNotExist) {
			err = nil
		}
		return in, version, err
	}
	data, total, assetErr := s.digestFile(galleryExamplesPath)
	status := exampleAssetStatus(assetErr)
	s.addString(status)
	if status == "" {
		s.addUint64(total)
		_, _ = s.h.Write(s.sum[:])
		if keep {
			in.examples = exampleAsset{data: data}
		}
	} else if keep {
		in.examples = exampleAsset{status: status}
	}
	s.h.Sum(s.sum[:0])
	version.code = s.sum

	return in, version, nil
}

func (s *inputScanner) scanGuides() ([]guideSourceFile, [sha256.Size]byte, error) {
	if s.stamp == nil {
		s.h.Reset()
	}
	entries, err := fs.ReadDir(s.source, componentGuidesDir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, [sha256.Size]byte{}, err
	}
	var files []guideSourceFile
	if err == nil {
		compareEntry := func(a, b fs.DirEntry) int {
			return strings.Compare(a.Name(), b.Name())
		}
		if !slices.IsSortedFunc(entries, compareEntry) {
			entries = slices.Clone(entries)
			slices.SortFunc(entries, compareEntry)
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
				continue
			}
			name := entry.Name()
			s.addByte(1)
			s.addString(name)
			data, err := s.addFile(s.join(componentGuidesDir, name), entry)
			if err != nil {
				if s.stamp != nil {
					return nil, [sha256.Size]byte{}, err
				}
				err = fmt.Errorf("read guide %s: %w", name, err)
				s.addByte(1)
				s.addString(err.Error())
			} else {
				s.addByte(0)
			}
			if s.keep {
				files = append(files, guideSourceFile{name: name, data: data, err: err})
			}
		}
	}
	if s.stamp != nil {
		return nil, s.sum, nil
	}
	s.addByte(0)
	s.h.Sum(s.sum[:0])
	return files, s.sum, nil
}
