package docker

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"strings"
	"testing"
)

// buildTar makes a tarball from name -> content.
func buildTar(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for name, content := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0644, Size: int64(len(content)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func names(p []Platform) string {
	s := make([]string, len(p))
	for i, x := range p {
		s[i] = x.String()
	}
	return strings.Join(s, ",")
}

func TestPlatformsFromManifestJSON(t *testing.T) {
	data := buildTar(t, map[string]string{
		"manifest.json":      `[{"Config":"blobs/sha256/c1"},{"Config":"./blobs/sha256/c2"}]`,
		"blobs/sha256/c1":    `{"architecture":"arm64","os":"linux"}`,
		"blobs/sha256/c2":    `{"architecture":"amd64","os":"linux"}`,
		"blobs/sha256/layer": strings.Repeat("x", 100),
	})
	got, err := Platforms(data)
	if err != nil || names(got) != "linux/arm64,linux/amd64" {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestPlatformsFromAnOCIIndexIncludingNestedOnesAndAttestations(t *testing.T) {
	data := buildTar(t, map[string]string{
		"index.json": `{"manifests":[
			{"mediaType":"application/vnd.oci.image.index.v1+json","digest":"sha256:aa"},
			{"mediaType":"application/vnd.oci.image.manifest.v1+json","digest":"sha256:bb","platform":{"architecture":"unknown","os":"unknown"}}]}`,
		"blobs/sha256/aa": `{"manifests":[
			{"mediaType":"application/vnd.oci.image.manifest.v1+json","digest":"sha256:cc","platform":{"architecture":"AMD64","os":"Linux"}},
			{"mediaType":"application/vnd.oci.image.manifest.v1+json","digest":"sha256:dd","platform":{"architecture":"arm64","os":"linux"}},
			{"mediaType":"application/vnd.oci.image.manifest.v1+json","digest":"sha256:ee","platform":{"architecture":"amd64","os":"linux"}},
			{"mediaType":"application/vnd.oci.image.manifest.v1+json","digest":"sha256:ff","platform":{"architecture":"s390x","os":"linux"}}]}`,
		"blobs/sha256/bb": `{}`, "blobs/sha256/cc": `{}`, "blobs/sha256/dd": `{}`, "blobs/sha256/ee": `{}`, // ff is not in the tarball
	})
	got, err := Platforms(data)
	if err != nil || names(got) != "linux/amd64,linux/arm64" {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestPlatformsWhenTheTarballDoesNotSay(t *testing.T) {
	data := buildTar(t, map[string]string{"manifest.json": `[{"Config":"missing"}]`})
	got, err := Platforms(data)
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestPlatformsRejectsWhatIsNotAnImageTarball(t *testing.T) {
	for name, data := range map[string][]byte{
		"text":         []byte("0123456789abcdef  checksums.txt\n"),
		"empty":        nil,
		"tar no image": buildTar(t, map[string]string{"readme": "hi"}),
	} {
		if _, err := Platforms(data); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestPlatformsEndlessIndexNestingStops(t *testing.T) {
	data := buildTar(t, map[string]string{
		"index.json":      `{"manifests":[{"mediaType":"index","digest":"sha256:aa"}]}`,
		"blobs/sha256/aa": `{"manifests":[{"mediaType":"index","digest":"sha256:aa"}]}`,
	})
	if got, err := Platforms(data); err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestPlatformsReadsGzipCompressedTarballs(t *testing.T) {
	plain := buildTar(t, map[string]string{
		"manifest.json": `[{"Config":"c"}]`,
		"c":             `{"architecture":"arm64","os":"linux"}`,
	})
	var gz bytes.Buffer
	w := gzip.NewWriter(&gz)
	w.Write(plain)
	w.Close()

	got, err := Platforms(gz.Bytes())
	if err != nil || names(got) != "linux/arm64" {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := Platforms(gz.Bytes()[:gz.Len()/2]); err == nil {
		t.Fatal("accepted a truncated archive")
	}
}
