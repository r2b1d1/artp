package github

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newServer(t *testing.T, h http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)

	old := apiBase
	apiBase = srv.URL
	t.Cleanup(func() { apiBase = old })

	return srv
}

func TestListReleasesPage(t *testing.T) {
	newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/octocat/hello/releases" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if r.URL.Query().Get("page") != "2" || r.URL.Query().Get("per_page") != "5" {
			t.Errorf("unexpected query %s", r.URL.RawQuery)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer tok" {
			t.Errorf("Authorization = %q", got)
		}
		if r.Header.Get("User-Agent") == "" {
			t.Error("missing User-Agent")
		}
		w.Header().Set("Link", `<https://x?page=3>; rel="next"`)
		w.Write([]byte(`[{"tag_name":"v1","assets":[{"name":"a.tar","url":"u","size":3}]}]`))
	})

	releases, next, err := ListReleasesPage("octocat", "hello", "tok", 2, 5)
	if err != nil {
		t.Fatal(err)
	}
	if !next || len(releases) != 1 || releases[0].TagName != "v1" || releases[0].Assets[0].Size != 3 {
		t.Fatalf("got %+v next=%v", releases, next)
	}
}

func TestListReleasesPageErrors(t *testing.T) {
	newServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusNotFound)
	})
	if _, _, err := ListReleasesPage("octocat", "hello", "", 1, 10); err == nil {
		t.Fatal("expected an error for a 404")
	}
	if _, _, err := ListReleasesPage("../evil", "hello", "", 1, 10); err == nil {
		t.Fatal("expected an error for an invalid owner")
	}
}

func TestListReleasesPageRejectsOversizedBody(t *testing.T) {
	newServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`["` + strings.Repeat("a", maxAPIBody) + `"]`))
	})
	if _, _, err := ListReleasesPage("octocat", "hello", "", 1, 10); err == nil {
		t.Fatal("expected an error for an oversized response")
	}
}

func TestLatestRelease(t *testing.T) {
	newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/octocat/hello/releases/latest" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		w.Write([]byte(`{"name":"R","assets":[{"name":"a"},{"name":"b"}]}`))
	})

	rel, err := LatestRelease("octocat", "hello", "")
	if err != nil {
		t.Fatal(err)
	}
	if rel.Name != "R" || len(rel.Assets) != 2 {
		t.Fatalf("got %+v", rel)
	}
}

func TestDownload(t *testing.T) {
	srv := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "application/octet-stream" {
			t.Errorf("Accept = %q", r.Header.Get("Accept"))
		}
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		w.Write([]byte("hello"))
	})

	var last int64
	data, err := Download(Asset{Url: srv.URL + "/a", Size: 5}, "tok", func(read int64, total int64) {
		last = read
		if total != 5 {
			t.Errorf("total = %d", total)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hello" || last != 5 {
		t.Fatalf("got %q, progress %d", data, last)
	}
}

func TestDownloadRefusesMoreThanTheReportedSize(t *testing.T) {
	srv := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("far more than three bytes"))
	})
	if _, err := Download(Asset{Url: srv.URL, Size: 3}, "", nil); err == nil {
		t.Fatal("expected an error when the body outgrows the reported size")
	}
}

func TestDownloadFailsOnBadStatus(t *testing.T) {
	srv := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "gone", http.StatusGone)
	})
	if _, err := Download(Asset{Url: srv.URL}, "", nil); err == nil {
		t.Fatal("expected an error for a 410")
	}
}
