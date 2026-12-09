---
name: changelog
description: Write CHANGELOG.md entries, including Security entries, and release a version. Use when adding a changelog entry or releasing.
---

`CHANGELOG.md` follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The release workflow publishes each tag's section and fails when it's missing. `TestChangelogReleases` validates version headings.

- Add user-visible changes under `## [Unreleased]` in the same commit. Omit `docs`, `test`, `style`, `chore` and `ci`.
- Sort entries into `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed` and `Security`. A `perf` entry goes under `Changed` and quotes the gain as a number, as `Speed up icumsg.Tokenizer.Tokenize by up to 30%`.
- Use imperative entries like commit titles. Name the API with its package, as `icustyle.Errors`, so users can tell whether they are affected.
- An upgrade of github.com/romshark/cldr that changes the plural rules goes under `Changed` and names the new CLDR version.
- A breaking change gives the migration steps: `old -> new` for every removed or renamed symbol and what the caller has to do.
- A `Security` entry follows [Security entries](#security-entries).
- To release:
  1. Rename `## [Unreleased]` to `## [X.Y.Z] - YYYY-MM-DD`, open it with a one-line summary and insert an empty `## [Unreleased]` above it.
  2. Point `[Unreleased]` at `https://github.com/romshark/icumsg/compare/vX.Y.Z...HEAD` and add `[X.Y.Z]: https://github.com/romshark/icumsg/compare/vPREVIOUS...vX.Y.Z` below it.
  3. Commit as `chore: Release vX.Y.Z`, then tag `vX.Y.Z` and push the tag.

# Security entries

A security entry lets users determine exposure and remediation:

- State what an attacker can do with which input: "a deeply nested message makes `icumsg.Tokenizer.Tokenize` overflow the stack", not "a DoS issue".
- Describe affected applications with terms users can find in their code.
- Give exact affected versions, verified against the release history.
- Give the version to upgrade to. Include a workaround or say there is none.
- Link the GHSA or CVE when one exists.

Leave severity labels, CVSS scores and exploit steps to the advisory.
