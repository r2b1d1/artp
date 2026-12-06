package config

import (
	"fmt"
	"regexp"
	"strings"
)

// archAliases are the spellings of an architecture that release assets use.
var archAliases = map[string][]string{
	"amd64": {"amd64", "x86_64", "x64"},
	"arm64": {"arm64", "aarch64"},
}

// CompileGlob turns a simple glob into an anchored regular expression: * matches
// any characters (also "/"), ? matches one, and {arch} matches the given
// architecture under its common names, for example amd64, x86_64 and x64.
func CompileGlob(pattern string, arch string) (*regexp.Regexp, error) {
	if pattern == "" {
		return nil, fmt.Errorf("an empty pattern would match nothing")
	}

	names := archAliases[arch]
	if names == nil {
		names = []string{arch}
	}

	var b strings.Builder
	b.WriteString("^")
	for rest := pattern; rest != ""; {
		switch {
		case strings.HasPrefix(rest, "{arch}"):
			quoted := make([]string, len(names))
			for i, n := range names {
				quoted[i] = regexp.QuoteMeta(n)
			}
			b.WriteString("(?:" + strings.Join(quoted, "|") + ")")
			rest = rest[len("{arch}"):]
		case rest[0] == '{' || rest[0] == '}':
			return nil, fmt.Errorf("pattern %q: only {arch} may be used in braces", pattern)
		case rest[0] == '*':
			b.WriteString(".*")
			rest = rest[1:]
		case rest[0] == '?':
			b.WriteString(".")
			rest = rest[1:]
		default:
			b.WriteString(regexp.QuoteMeta(rest[:1]))
			rest = rest[1:]
		}
	}
	b.WriteString("$")

	return regexp.Compile(b.String())
}
