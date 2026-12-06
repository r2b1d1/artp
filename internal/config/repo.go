package config

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Repo is one entry of the repos allow list. It is written either as a plain
// "owner/name", which means the latest release with every asset, or as a map
// that narrows what is loaded.
type Repo struct {
	Name        string   `yaml:"name"`        // owner/name
	Tag         string   `yaml:"tag"`         // only releases whose tag matches this glob
	Assets      []string `yaml:"assets"`      // only assets whose name matches one of these globs
	Prereleases bool     `yaml:"prereleases"` // also consider prereleases (never drafts)
	Platform    string   `yaml:"platform"`    // "host" (default), "any", or "os/arch"
}

var platformRe = regexp.MustCompile(`^[a-z0-9]+/[a-z0-9]+$`)

// UnmarshalYAML accepts the plain string form and the strict map form.
func (r *Repo) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		var name string
		if err := node.Decode(&name); err != nil {
			return err
		}
		*r = Repo{Name: name}
		return nil
	}

	// Node.Decode ignores unknown keys, so decode again strictly: a typo in a
	// filter must be an error, not a silently wider allow list.
	buf, err := yaml.Marshal(node)
	if err != nil {
		return err
	}
	type plain Repo
	var p plain
	dec := yaml.NewDecoder(bytes.NewReader(buf))
	dec.KnownFields(true)
	if err := dec.Decode(&p); err != nil {
		return fmt.Errorf("line %d: %w", node.Line, err)
	}
	*r = Repo(p)
	return nil
}

// Validate checks the entry for mistakes.
func (r Repo) Validate() error {
	if r.Name == "" {
		return fmt.Errorf("a repos entry has no name")
	}
	if r.Tag != "" {
		if _, err := CompileGlob(r.Tag, "amd64"); err != nil {
			return fmt.Errorf("%s: tag: %w", r.Name, err)
		}
	}
	for _, a := range r.Assets {
		if _, err := CompileGlob(a, "amd64"); err != nil {
			return fmt.Errorf("%s: assets: %w", r.Name, err)
		}
	}
	switch r.Platform {
	case "", "host", "any":
	default:
		if !platformRe.MatchString(r.Platform) {
			return fmt.Errorf("%s: platform %q must be \"host\", \"any\" or like \"linux/arm64\"", r.Name, r.Platform)
		}
	}
	return nil
}

// validateRepos checks every entry and refuses duplicates, which would make the
// rules for a repository ambiguous.
func validateRepos(repos []Repo) error {
	seen := map[string]bool{}
	for _, r := range repos {
		if err := r.Validate(); err != nil {
			return err
		}
		key := strings.ToLower(r.Name)
		if seen[key] {
			return fmt.Errorf("%s is listed twice in repos", r.Name)
		}
		seen[key] = true
	}
	return nil
}
