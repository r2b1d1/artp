package version

import "testing"

func TestPick(t *testing.T) {
	for _, c := range []struct{ linked, recorded, want string }{
		{"v1.2.3", "v9.9.9", "v1.2.3"},
		{"", "v1.2.3", "v1.2.3"},
		{"", "(devel)", "devel"},
		{"", "", "devel"},
	} {
		if got := pick(c.linked, c.recorded); got != c.want {
			t.Errorf("pick(%q, %q) = %q, want %q", c.linked, c.recorded, got, c.want)
		}
	}
}
