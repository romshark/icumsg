package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/romshark/icumsg/internal/test"
)

const changelog = `# Changelog

Intro.

## [Unreleased]

## [0.2.0] - 2026-12-20

### Added

- Newer entry.

## [0.1.0] - 2026-12-10

### Security

- Older entry.

[Unreleased]: https://github.com/romshark/icumsg/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/romshark/icumsg/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/romshark/icumsg/commits/v0.1.0
`

// TestSection ensures that section cuts a version's notes.
func TestSection(t *testing.T) {
	for name, tc := range map[string]struct {
		version string
		want    string
		ok      bool
	}{
		"ends at next heading": {
			version: "0.2.0", want: "### Added\n\n- Newer entry.\n", ok: true,
		},
		"ends at link definition": {
			version: "0.1.0", want: "### Security\n\n- Older entry.\n", ok: true,
		},
		"missing":             {version: "0.0.1"},
		"prefix of a version": {version: "0.1"},
		"empty":               {version: "Unreleased"},
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := section(changelog, tc.version)
			test.RequireEqual(t, tc.ok, ok)
			test.RequireEqual(t, tc.want, got)
		})
	}
}

// TestLink ensures that link finds a version's link definition.
func TestLink(t *testing.T) {
	for name, tc := range map[string]struct {
		version string
		want    string
		ok      bool
	}{
		"compare": {
			version: "0.2.0",
			want:    "https://github.com/romshark/icumsg/compare/v0.1.0...v0.2.0",
			ok:      true,
		},
		"first release": {
			version: "0.1.0",
			want:    "https://github.com/romshark/icumsg/commits/v0.1.0",
			ok:      true,
		},
		"missing":             {version: "0.0.1"},
		"prefix of a version": {version: "0.1"},
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := link(changelog, tc.version)
			test.RequireEqual(t, tc.ok, ok)
			test.RequireEqual(t, tc.want, got)
		})
	}
}

// TestChangelogReleases ensures that every release in CHANGELOG.md
// has a semver heading, notes and a link definition.
func TestChangelogReleases(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "CHANGELOG.md"))
	test.RequireNoErr(t, err)

	semver := regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
	for line := range strings.Lines(string(b)) {
		rest, ok := strings.CutPrefix(line, "## [")
		if !ok {
			continue
		}
		version, _, ok := strings.Cut(rest, "]")
		test.RequireTrue(t, ok, "unterminated heading %q", line)
		if version == "Unreleased" {
			continue
		}
		test.RequireTrue(t, semver.MatchString(version),
			"heading %q", strings.TrimSpace(line))
		_, ok = section(string(b), version)
		test.RequireTrue(t, ok, "the section of %s has no notes", version)
		_, ok = link(string(b), version)
		test.RequireTrue(t, ok, "%s has no link definition", version)
	}
}
