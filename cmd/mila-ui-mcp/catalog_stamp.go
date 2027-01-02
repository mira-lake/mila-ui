package main

import (
	"io/fs"
	"os"
	"reflect"
	"slices"
	"time"
)

// A modification time can be restored after a same-size edit. Also check
// file identity and the system change time before trusting a snapshot.
type fileStamp struct {
	path                    string
	size, modified, changed int64
	mode                    fs.FileMode
	dev, ino                uint64
}

type catalogStamp struct {
	files  []fileStamp
	valid  bool
	paths  []string
	cutoff int64
}

func (s *inputScanner) join(dir, name string) string {
	if s.stamp == nil {
		return dir + "/" + name
	}
	paths := s.stamp.paths
	i := len(paths)
	if i < cap(paths) {
		path := paths[:i+1][i]
		if len(path) == len(dir)+1+len(name) && path[:len(dir)] == dir && path[len(dir)] == '/' && path[len(dir)+1:] == name {
			s.stamp.paths = paths[:i+1]
			return path
		}
	}
	path := dir + "/" + name
	s.stamp.paths = append(paths, path)
	return path
}

func (s *catalogStamp) record(source fs.FS, name string, entry fs.DirEntry) error {
	// Root directory entries already carry the confined lstat result.
	// Follow symlinks through the same FS used for content reads.
	var info fs.FileInfo
	var err error
	if entry != nil && entry.Type()&fs.ModeSymlink == 0 {
		info, err = entry.Info()
	} else {
		info, err = fs.Stat(source, name)
	}
	if err != nil {
		return err
	}
	f := fileStamp{path: name, size: info.Size(), modified: info.ModTime().UnixNano(), mode: info.Mode()}
	if !info.Mode().IsRegular() || info.ModTime().IsZero() || !f.identify(info) || f.changed >= s.cutoff {
		return fs.ErrInvalid
	}
	s.files = append(s.files, f)
	return nil
}

func (s *catalogStamp) matches(other catalogStamp) bool {
	return s.valid && other.valid && slices.Equal(s.files, other.files)
}

type catalogSnapshot struct {
	code, guides catalogStamp
}

// Only trust direct disk sources. Wrappers may override ReadFile independently
// of Stat. Leave a full timestamp tick for filesystems with coarse clocks.
func (s *catalogSnapshot) scan(source fs.FS, now time.Time) {
	s.code.valid, s.guides.valid = false, false
	if _, ok := source.(rootSource); !ok && reflect.TypeOf(source) != reflect.TypeOf(os.DirFS(".")) {
		return
	}
	cutoff := now.Add(-time.Second).UnixNano()
	for _, group := range []*catalogStamp{&s.code, &s.guides} {
		group.paths = group.paths[:0]
		group.files = group.files[:0]
		group.cutoff = cutoff
	}
	scanner := inputScanner{source: source, stamp: &s.code}
	_, _, err := scanner.scanCode()
	s.code.valid = err == nil
	scanner.stamp = &s.guides
	_, _, err = scanner.scanGuides()
	s.guides.valid = err == nil
}

// catalogCache keeps only the last successful result for one stdio session.
type catalogCache struct {
	version           catalogVersion
	catalog           *componentCatalog
	verified, scratch catalogSnapshot
}

func (c *catalogCache) read(source fs.FS) (*componentCatalog, error) {
	return c.readAt(source, time.Now())
}

func (c *catalogCache) readAt(source fs.FS, now time.Time) (*componentCatalog, error) {
	c.scratch.scan(source, now)
	codeHit := c.verified.code.matches(c.scratch.code)
	guideHit := c.verified.guides.matches(c.scratch.guides)
	if codeHit && guideHit {
		return c.catalog, nil
	}

	if err := c.refresh(source, codeHit, guideHit); err != nil {
		return nil, err
	}
	if c.catalog.assetStatus == "unreadable" {
		c.scratch.code.valid = false
	}
	// Retry transient guide read failures even when metadata is unchanged.
	if c.catalog.guides.readErr != nil {
		c.scratch.guides.valid = false
	}
	c.verified, c.scratch = c.scratch, c.verified
	return c.catalog, nil
}

func (c *catalogCache) refresh(source fs.FS, codeHit, guideHit bool) error {
	// When timestamps are unreliable, validate disk contents without
	// retaining every file. A rebuild fingerprints its own reads again.
	_, disk := source.(rootSource)
	if disk && c.catalog != nil && !c.scratch.code.valid {
		probe := newInputScanner(source, false)
		_, version, err := probe.scanCode()
		if err != nil {
			return err
		}
		codeHit = version.code == c.version.code
	}
	if codeHit {
		return c.refreshGuides(source, guideHit)
	}
	s := newInputScanner(source, true)
	in, version, err := s.scanCode()
	if err != nil {
		return err
	}
	if c.catalog != nil && version.code == c.version.code {
		return c.refreshGuides(source, guideHit)
	}
	in.guides, version.guides, err = s.scanGuides()
	if err != nil {
		return err
	}
	catalog, err := in.build()
	if err != nil {
		return err
	}
	catalog.source = source
	c.catalog, c.version = &catalog, version
	return nil
}

func (c *catalogCache) refreshGuides(source fs.FS, hit bool) error {
	if hit {
		return nil
	}
	if _, disk := source.(rootSource); disk && !c.scratch.guides.valid {
		probe := newInputScanner(source, false)
		_, digest, err := probe.scanGuides()
		if err != nil || digest == c.version.guides {
			return err
		}
	}
	s := newInputScanner(source, true)
	guides, digest, err := s.scanGuides()
	if err != nil || digest == c.version.guides {
		return err
	}
	updated := *c.catalog
	updated.guides = buildGuideCatalog(guides, updated.modules)
	c.catalog = &updated
	c.version.guides = digest
	return nil
}
