package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/r2b1d1/artp/internal/config"
	"github.com/r2b1d1/artp/internal/docker"
	"github.com/r2b1d1/artp/internal/github"
)

// releasesToScan is how many of the newest releases are searched when a repo
// has a tag filter (GitHub's largest page).
const releasesToScan = 100

// policy is what artpd may load for one allowed repository.
type policy struct {
	tag         *regexp.Regexp   // nil: any tag
	assets      []*regexp.Regexp // empty: every asset
	prereleases bool
	platform    *docker.Platform // nil: load whatever the asset holds
}

// newPolicy compiles a config entry for a host with the given platform.
func newPolicy(r config.Repo, host docker.Platform) (*policy, error) {
	p := &policy{prereleases: r.Prereleases}

	if r.Tag != "" {
		re, err := config.CompileGlob(r.Tag, host.Arch)
		if err != nil {
			return nil, err
		}
		p.tag = re
	}
	for _, a := range r.Assets {
		re, err := config.CompileGlob(a, host.Arch)
		if err != nil {
			return nil, err
		}
		p.assets = append(p.assets, re)
	}

	switch r.Platform {
	case "", "host":
		p.platform = &host
	case "any":
	default:
		os, arch, _ := strings.Cut(r.Platform, "/")
		p.platform = &docker.Platform{OS: os, Arch: arch}
	}

	return p, nil
}

// needsList reports whether the latest-release shortcut is not enough: GitHub's
// "latest" is a single release that skips prereleases, whatever its tag.
func (p *policy) needsList() bool {
	return p.tag != nil || p.prereleases
}

// pick returns the newest release the policy accepts, or nil.
func (p *policy) pick(releases []github.Release) *github.Release {
	var best *github.Release
	for i := range releases {
		r := &releases[i]
		if r.Draft || (r.Prerelease && !p.prereleases) {
			continue
		}
		if p.tag != nil && !p.tag.MatchString(r.TagName) {
			continue
		}
		if best == nil || r.PublishedAt > best.PublishedAt { // RFC 3339 sorts as text
			best = r
		}
	}
	return best
}

// selectAssets keeps the assets whose name matches one of the patterns.
func (p *policy) selectAssets(all []github.Asset) []github.Asset {
	if len(p.assets) == 0 {
		return all
	}
	var kept []github.Asset
	for _, a := range all {
		for _, re := range p.assets {
			if re.MatchString(a.Name) {
				kept = append(kept, a)
				break
			}
		}
	}
	return kept
}

func (p *policy) String() string {
	if p.platform == nil {
		return "any platform"
	}
	return fmt.Sprint(*p.platform)
}
