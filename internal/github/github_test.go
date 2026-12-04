package github

import "testing"

func TestParseRepo(t *testing.T) {
	for _, ok := range []string{"octocat/Hello-World", "a/b.c_d"} {
		if _, _, err := ParseRepo(ok); err != nil {
			t.Errorf("%q rejected: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "owner", "/name", "owner/", "a/b/c", "../x", "a/..", "a b/c", "a/b?x=1", "a/b#c"} {
		if _, _, err := ParseRepo(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestHasNextPage(t *testing.T) {
	if !hasNextPage(`<https://x?page=2>; rel="next", <https://x?page=9>; rel="last"`) {
		t.Error("expected next page")
	}
	if hasNextPage(`<https://x?page=1>; rel="prev"`) {
		t.Error("unexpected next page")
	}
}
