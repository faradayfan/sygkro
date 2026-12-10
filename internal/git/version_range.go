package git

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// ResolvedVersion is the outcome of matching a template's version tags
// against a version range.
type ResolvedVersion struct {
	Tag     string // The tag that was chosen, for example "aws-bootstrap/v1.2.0"
	Version string // Its version, for example "1.2.0"
	// Newer is the newest released version of the template when that version
	// is higher than Version and outside the range; otherwise it is empty.
	Newer string
}

// VersionTagPrefix returns what comes before the version in the version tags
// of a template. A template at the root of its repository is tagged "v1.2.3";
// a template in a directory is tagged "<directory>/v1.2.3", so that the
// templates of one repository are versioned independently.
func VersionTagPrefix(directory string) string {
	if directory == "" {
		return ""
	}
	return directory + "/"
}

// ValidateVersionRange reports whether versionRange can be parsed, for example
// "^1.2", "~1.2.0", ">=1.0.0 <2.0.0" or "1.x".
func ValidateVersionRange(versionRange string) error {
	if _, err := semver.NewConstraint(versionRange); err != nil {
		return fmt.Errorf("invalid version range %q: %w", versionRange, err)
	}
	return nil
}

// ResolveVersionRange finds, among the version tags of the template in
// directory of the repository at repoDir, the highest version that satisfies
// versionRange.
//
// A version tag is the template's tag prefix followed by a full semantic
// version, with or without a leading "v". Other tags are ignored, and so are
// pre-release versions unless the range itself names a pre-release.
func ResolveVersionRange(repoDir, directory, versionRange string) (*ResolvedVersion, error) {
	constraint, err := semver.NewConstraint(versionRange)
	if err != nil {
		return nil, fmt.Errorf("invalid version range %q: %w", versionRange, err)
	}

	out, err := runCommand(repoDir, "git", "tag", "--list")
	if err != nil {
		return nil, fmt.Errorf("failed to list template tags: %w", err)
	}

	prefix := VersionTagPrefix(directory)
	example := prefix + "v1.2.3"

	type tagged struct {
		tag     string
		version *semver.Version
	}
	var versions []tagged
	for _, tag := range strings.Fields(out) {
		if !strings.HasPrefix(tag, prefix) {
			continue
		}
		version, err := semver.StrictNewVersion(strings.TrimPrefix(strings.TrimPrefix(tag, prefix), "v"))
		if err != nil {
			continue
		}
		versions = append(versions, tagged{tag: tag, version: version})
	}
	if len(versions) == 0 {
		return nil, fmt.Errorf("the template has no version tags; a version range needs tags like %s", example)
	}
	sort.Slice(versions, func(i, j int) bool {
		return versions[i].version.GreaterThan(versions[j].version)
	})

	var newestRelease *semver.Version
	for _, v := range versions {
		if v.version.Prerelease() == "" {
			newestRelease = v.version
			break
		}
	}

	for _, v := range versions {
		if !constraint.Check(v.version) {
			continue
		}
		resolved := &ResolvedVersion{Tag: v.tag, Version: v.version.String()}
		if newestRelease != nil && newestRelease.GreaterThan(v.version) {
			resolved.Newer = newestRelease.String()
		}
		return resolved, nil
	}

	return nil, fmt.Errorf("no version of the template matches the range %q; the newest version is %s", versionRange, versions[0].version)
}

// CheckoutVersionRange switches a fully cloned template to the highest version
// that satisfies versionRange and updates result to describe that version.
func CheckoutVersionRange(result *TemplateDirResult, directory, versionRange string) (*ResolvedVersion, error) {
	if result.CommitSHA == "" {
		return nil, fmt.Errorf("a version range needs a template in a git repository with version tags")
	}

	resolved, err := ResolveVersionRange(result.Path, directory, versionRange)
	if err != nil {
		return nil, err
	}

	ref := "refs/tags/" + resolved.Tag
	if err := GitCheckout(result.Path, ref); err != nil {
		return nil, err
	}
	sha, err := runCommand(result.Path, "git", "rev-parse", "HEAD")
	if err != nil {
		return nil, fmt.Errorf("failed to read the commit of tag %s: %w", resolved.Tag, err)
	}

	result.CommitSHA = strings.TrimSpace(sha)
	result.HeadRef = ref
	return resolved, nil
}
