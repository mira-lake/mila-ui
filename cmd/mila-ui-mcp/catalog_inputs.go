package main

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io/fs"
	"path"
)

// catalogInputs holds the bytes of one request. The version and the catalog
// built on a miss describe the same reads, including the optional example asset
// and component guides.
type catalogInputs struct {
	packages []goPackageFiles
	gallery  goPackageFiles
	zh, en   []byte
	examples exampleAsset
	guides   []guideSourceFile
}

func readCatalogInputs(source fs.FS) (catalogInputs, error) {
	var in catalogInputs
	var err error
	for _, root := range publicPackageRoots {
		err = fs.WalkDir(source, root, func(file string, entry fs.DirEntry, err error) error {
			if err != nil {
				if file == root && root != "ui" && errors.Is(err, fs.ErrNotExist) {
					return nil
				}
				return err
			}
			if entry.Name() != "doc.go" || entry.IsDir() {
				return nil
			}
			dir := path.Dir(file)
			if !isPublicPackagePath(dir) {
				return nil
			}
			pkg, err := readGoPackage(source, dir)
			if err == nil {
				in.packages = append(in.packages, pkg)
			}
			return err
		})
		if err != nil {
			return in, err
		}
	}
	if in.gallery, err = readGoPackage(source, "internal/gallery"); err != nil {
		return in, err
	}
	if in.zh, err = fs.ReadFile(source, "internal/gallery/locales/zh-Hans.json"); err != nil {
		return in, err
	}
	if in.en, err = fs.ReadFile(source, "internal/gallery/locales/en.json"); err != nil {
		return in, err
	}
	in.examples = readExampleAsset(source)
	if in.guides, err = readGuideFiles(source); err != nil {
		return in, err
	}
	return in, nil
}

func (in catalogInputs) version() [sha256.Size]byte {
	h := sha256.New()
	// Lengths separate paths, contents and package boundaries in the hash.
	var prefix [binary.MaxVarintLen64]byte
	size := func(n int) { h.Write(binary.AppendUvarint(prefix[:0], uint64(n))) }
	add := func(data []byte) {
		size(len(data))
		h.Write(data)
	}
	addPackage := func(pkg goPackageFiles) {
		add([]byte(pkg.dir))
		size(len(pkg.files))
		for _, file := range pkg.files {
			add([]byte(file.name))
			add(file.data)
		}
	}
	size(len(in.packages))
	for _, pkg := range in.packages {
		addPackage(pkg)
	}
	addPackage(in.gallery)
	add(in.zh)
	add(in.en)
	add([]byte(in.examples.status))
	add(in.examples.data)
	size(len(in.guides))
	for _, file := range in.guides {
		add([]byte(file.name))
		add(file.data)
	}
	return [sha256.Size]byte(h.Sum(nil))
}

// catalogCache keeps only the last successful result for one stdio session.
type catalogCache struct {
	version [sha256.Size]byte
	catalog *componentCatalog
}

func (c *catalogCache) read(source fs.FS) (*componentCatalog, error) {
	in, err := readCatalogInputs(source)
	if err != nil {
		return nil, err
	}
	version := in.version()
	if c.catalog != nil && c.version == version {
		return c.catalog, nil
	}
	catalog, err := in.build()
	if err != nil {
		return nil, err
	}
	c.catalog, c.version = &catalog, version
	return c.catalog, nil
}
