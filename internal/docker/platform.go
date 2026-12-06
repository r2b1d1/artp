package docker

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"strings"
)

// Platform is an operating system and CPU architecture, such as linux/arm64.
type Platform struct {
	OS   string
	Arch string
}

func (p Platform) String() string { return p.OS + "/" + p.Arch }

// maxMetadata bounds the files read from a tarball to find its platforms; image
// configs and manifests are far smaller, layers are skipped.
const maxMetadata = 4 << 20

// maxIndexDepth bounds nested OCI indexes.
const maxIndexDepth = 3

// maxUnpacked bounds how much of a compressed tarball is read while looking for
// its platforms, so a decompression bomb can't keep the daemon busy.
const maxUnpacked = 16 << 30

type imageConfig struct {
	Architecture string `json:"architecture"`
	OS           string `json:"os"`
}

type descriptor struct {
	MediaType string `json:"mediaType"`
	Digest    string `json:"digest"`
	Platform  *struct {
		Architecture string `json:"architecture"`
		OS           string `json:"os"`
	} `json:"platform"`
}

// Platforms lists the platforms an image tarball (the output of `docker save`)
// holds. It returns none when the tarball doesn't say, and an error when it is
// not a readable tarball.
func Platforms(data []byte) ([]Platform, error) {
	files := map[string][]byte{}
	var src io.Reader = bytes.NewReader(data)
	if bytes.HasPrefix(data, []byte{0x1f, 0x8b}) { // docker load accepts gzip too
		gz, err := gzip.NewReader(src)
		if err != nil {
			return nil, fmt.Errorf("not an image tarball: %w", err)
		}
		defer gz.Close()
		src = io.LimitReader(gz, maxUnpacked)
	}
	tr := tar.NewReader(src)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("not an image tarball: %w", err)
		}
		if h.Typeflag != tar.TypeReg || h.Size > maxMetadata {
			continue
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return nil, fmt.Errorf("not an image tarball: %w", err)
		}
		files[path.Clean(h.Name)] = b
	}
	if files["manifest.json"] == nil && files["index.json"] == nil {
		return nil, fmt.Errorf("not an image tarball: no manifest.json or index.json")
	}

	var found []Platform
	add := func(os string, arch string) {
		p := Platform{OS: strings.ToLower(os), Arch: strings.ToLower(arch)}
		if p.OS == "" || p.Arch == "" || p.OS == "unknown" || p.Arch == "unknown" {
			return // attestations and other non-image entries
		}
		for _, f := range found {
			if f == p {
				return
			}
		}
		found = append(found, p)
	}

	// the classic layout: manifest.json points at one config per image
	var manifest []struct{ Config string }
	if json.Unmarshal(files["manifest.json"], &manifest) == nil {
		for _, m := range manifest {
			var c imageConfig
			if json.Unmarshal(files[path.Clean(m.Config)], &c) == nil {
				add(c.OS, c.Architecture)
			}
		}
	}

	// the OCI layout: index.json lists manifests with their platform
	var walk func(raw []byte, depth int)
	walk = func(raw []byte, depth int) {
		var idx struct{ Manifests []descriptor }
		if depth > maxIndexDepth || json.Unmarshal(raw, &idx) != nil {
			return
		}
		for _, d := range idx.Manifests {
			algo, hex, ok := strings.Cut(d.Digest, ":")
			if !ok {
				continue
			}
			blob, present := files[path.Join("blobs", algo, hex)]
			if !present {
				continue // listed in the index, but its content is not in this tarball
			}
			if d.Platform != nil {
				add(d.Platform.OS, d.Platform.Architecture)
			}
			if strings.Contains(d.MediaType, "index") || strings.Contains(d.MediaType, "manifest.list") {
				walk(blob, depth+1)
			}
		}
	}
	walk(files["index.json"], 0)

	return found, nil
}
