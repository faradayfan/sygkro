package cmd_test

import (
	"strings"
	"testing"

	"github.com/faradayfan/sygkro/internal/testutil"
)

// releases commits one version of app.txt per tag, in order, and returns the
// commit of each tag.
func releases(tpl *testutil.Template, tags ...string) map[string]string {
	commits := make(map[string]string, len(tags))
	for _, tag := range tags {
		commits[tag] = tpl.Commit("release "+tag, testutil.Files{"app.txt": tag + "\n"})
		tpl.Tag(tag)
	}
	return commits
}

func TestVersionRange_CreateUsesTheHighestMatchingTag(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "untagged\n"})
	commits := releases(tpl, "v1.0.0", "v1.2.0", "v2.0.0")
	tpl.Commit("after the last tag", testutil.Files{"app.txt": "unreleased\n"})

	p := testutil.Create(t, tpl, testutil.VersionRange("^1"))

	p.AssertFile("app.txt", "v1.2.0\n")
	src := p.SyncConfig().Source
	if src.TemplateVersionRange != "^1" {
		t.Errorf("template_version_range = %q, want %q", src.TemplateVersionRange, "^1")
	}
	if src.TemplateTrackingRef != "v1.2.0" {
		t.Errorf("template_tracking_ref = %q, want the matched tag %q", src.TemplateTrackingRef, "v1.2.0")
	}
	if src.TemplateVersion != commits["v1.2.0"] {
		t.Errorf("template_version = %q, want the tagged commit %q", src.TemplateVersion, commits["v1.2.0"])
	}
}

func TestVersionRange_ProjectWithoutARangeRecordsNone(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	p := testutil.Create(t, tpl)

	if raw := p.Read(".sygkro.sync.yaml"); strings.Contains(raw, "template_version_range") {
		t.Errorf("sync file mentions template_version_range without one being asked for:\n%s", raw)
	}
}

func TestVersionRange_SyncMovesToANewMatchingTag(t *testing.T) {
	tpl := testutil.NewTemplate(t, nil)
	releases(tpl, "v1.0.0")
	p := testutil.Create(t, tpl, testutil.VersionRange("^1"))
	commits := releases(tpl, "v1.1.0")

	p.Sync().RequireOK()

	p.AssertFile("app.txt", "v1.1.0\n")
	src := p.SyncConfig().Source
	if src.TemplateTrackingRef != "v1.1.0" || src.TemplateVersion != commits["v1.1.0"] {
		t.Errorf("recorded %q at %q, want v1.1.0 at %q", src.TemplateTrackingRef, src.TemplateVersion, commits["v1.1.0"])
	}
	if src.TemplateVersionRange != "^1" {
		t.Errorf("template_version_range = %q, want it kept as %q", src.TemplateVersionRange, "^1")
	}
}

func TestVersionRange_SyncIgnoresCommitsThatAreNotTagged(t *testing.T) {
	tpl := testutil.NewTemplate(t, nil)
	releases(tpl, "v1.0.0")
	p := testutil.Create(t, tpl, testutil.VersionRange("^1"))
	tpl.Commit("not released yet", testutil.Files{"app.txt": "unreleased\n"})

	p.Sync().RequireOK().AssertStdoutContains("No differences found.")

	p.AssertFile("app.txt", "v1.0.0\n")
}

func TestVersionRange_SyncStaysInRangeAndSaysANewerVersionExists(t *testing.T) {
	tpl := testutil.NewTemplate(t, nil)
	releases(tpl, "v1.0.0")
	p := testutil.Create(t, tpl, testutil.VersionRange("^1"))
	releases(tpl, "v1.1.0", "v2.0.0")

	res := p.Sync().RequireOK()

	p.AssertFile("app.txt", "v1.1.0\n")
	res.AssertStdoutContains("2.0.0 is available but outside the range ^1")
}

func TestVersionRange_SyncWithANewRangeMovesToItAndRecordsIt(t *testing.T) {
	tpl := testutil.NewTemplate(t, nil)
	releases(tpl, "v1.0.0", "v2.0.0", "v2.1.0")
	p := testutil.Create(t, tpl, testutil.VersionRange("^1"))

	p.Sync("--version-range", "^2").RequireOK()

	p.AssertFile("app.txt", "v2.1.0\n")
	src := p.SyncConfig().Source
	if src.TemplateVersionRange != "^2" || src.TemplateTrackingRef != "v2.1.0" {
		t.Errorf("recorded range %q and ref %q, want ^2 and v2.1.0", src.TemplateVersionRange, src.TemplateTrackingRef)
	}
}

func TestVersionRange_SyncWithGitRefStopsFollowingTheRange(t *testing.T) {
	tpl := testutil.NewTemplate(t, nil)
	releases(tpl, "v1.0.0")
	p := testutil.Create(t, tpl, testutil.VersionRange("^1"))
	head := tpl.Commit("not released yet", testutil.Files{"app.txt": "unreleased\n"})

	p.Sync("--git-ref", "main").RequireOK()

	p.AssertFile("app.txt", "unreleased\n")
	src := p.SyncConfig().Source
	if src.TemplateVersionRange != "" {
		t.Errorf("template_version_range = %q, want it cleared", src.TemplateVersionRange)
	}
	if src.TemplateTrackingRef != "main" || src.TemplateVersion != head {
		t.Errorf("recorded %q at %q, want main at %q", src.TemplateTrackingRef, src.TemplateVersion, head)
	}
}

func TestVersionRange_GitRefAndVersionRangeTogetherAreRejected(t *testing.T) {
	tpl := testutil.NewTemplate(t, nil)
	releases(tpl, "v1.0.0")
	p := testutil.Create(t, tpl, testutil.VersionRange("^1"))

	p.Sync("--git-ref", "main", "--version-range", "^1").RequireError()

	target := t.TempDir()
	testutil.Run(t, target, "", "project", "create", "--template", tpl.Dir, "--target", target, "--quiet",
		"--git-ref", "main", "--version-range", "^1").RequireError()
}

func TestVersionRange_IgnoresPrereleasesAndTagsThatAreNotVersions(t *testing.T) {
	tpl := testutil.NewTemplate(t, nil)
	releases(tpl, "v1.0.0", "v1.1.0-rc.1", "v1", "latest", "v1.5", "release-1.9.0")

	p := testutil.Create(t, tpl, testutil.VersionRange("^1"))

	p.AssertFile("app.txt", "v1.0.0\n")
}

func TestVersionRange_AcceptsTagsWithoutTheVPrefix(t *testing.T) {
	tpl := testutil.NewTemplate(t, nil)
	releases(tpl, "1.0.0", "1.4.0")

	p := testutil.Create(t, tpl, testutil.VersionRange(">=1.0.0 <2.0.0"))

	p.AssertFile("app.txt", "1.4.0\n")
}

func TestVersionRange_NoMatchingTagIsAnErrorThatNamesWhatExists(t *testing.T) {
	tpl := testutil.NewTemplate(t, nil)
	releases(tpl, "v1.0.0", "v1.2.0")
	target := t.TempDir()

	res := testutil.Run(t, target, "", "project", "create", "--template", tpl.Dir, "--target", target, "--quiet",
		"--version-range", "^3").RequireError()

	for _, want := range []string{"^3", "1.2.0"} {
		if !strings.Contains(res.Err.Error(), want) {
			t.Errorf("error does not mention %q: %v", want, res.Err)
		}
	}
}

func TestVersionRange_TemplateWithNoVersionTagsIsAnError(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	target := t.TempDir()

	res := testutil.Run(t, target, "", "project", "create", "--template", tpl.Dir, "--target", target, "--quiet",
		"--version-range", "^1").RequireError()

	if !strings.Contains(res.Err.Error(), "no version tags") {
		t.Errorf("unexpected error: %v", res.Err)
	}
}

func TestVersionRange_InvalidRangeIsAnError(t *testing.T) {
	tpl := testutil.NewTemplate(t, nil)
	releases(tpl, "v1.0.0")
	target := t.TempDir()

	res := testutil.Run(t, target, "", "project", "create", "--template", tpl.Dir, "--target", target, "--quiet",
		"--version-range", "not a range").RequireError()

	if !strings.Contains(res.Err.Error(), "not a range") {
		t.Errorf("error does not quote the invalid range: %v", res.Err)
	}
}

func TestVersionRange_TemplateInADirectoryUsesTagsPrefixedWithTheDirectory(t *testing.T) {
	tpl := testutil.NewTemplateIn(t, "aws-bootstrap", nil)
	tpl.AddTemplate("web-app", testutil.Files{"web.txt": "web\n"})
	commits := releases(tpl, "aws-bootstrap/v1.0.0", "aws-bootstrap/v1.1.0")
	// Tags of another template and of the repository as a whole must not count.
	releases(tpl, "web-app/v1.9.0", "v1.8.0")

	p := testutil.Create(t, tpl, testutil.VersionRange("^1"))

	p.AssertFile("app.txt", "aws-bootstrap/v1.1.0\n")
	src := p.SyncConfig().Source
	if src.TemplateTrackingRef != "aws-bootstrap/v1.1.0" || src.TemplateVersion != commits["aws-bootstrap/v1.1.0"] {
		t.Errorf("recorded %q at %q, want aws-bootstrap/v1.1.0 at %q", src.TemplateTrackingRef, src.TemplateVersion, commits["aws-bootstrap/v1.1.0"])
	}
}

func TestVersionRange_DiffComparesAgainstTheHighestMatchingTag(t *testing.T) {
	tpl := testutil.NewTemplate(t, nil)
	releases(tpl, "v1.0.0")
	p := testutil.Create(t, tpl, testutil.VersionRange("^1"))
	releases(tpl, "v1.1.0", "v2.0.0")

	res := p.Diff().RequireOK()

	res.AssertStdoutContains("+v1.1.0")
	res.AssertStdoutNotContains("v2.0.0")
}

func TestVersionRange_LinkRecordsTheRangeAndTheMatchedTag(t *testing.T) {
	tpl := testutil.NewTemplate(t, nil)
	releases(tpl, "v1.0.0", "v1.1.0")
	p := testutil.NewProject(t, testutil.Files{"app.txt": "v1.1.0\n"})

	p.Link(tpl, testutil.VersionRange("~1.1")).RequireOK()

	src := p.SyncConfig().Source
	if src.TemplateVersionRange != "~1.1" || src.TemplateTrackingRef != "v1.1.0" {
		t.Errorf("recorded range %q and ref %q, want ~1.1 and v1.1.0", src.TemplateVersionRange, src.TemplateTrackingRef)
	}
}

func TestVersionRange_LocalTemplateThatIsNotARepositoryIsRejected(t *testing.T) {
	dir := t.TempDir()
	testutil.Run(t, dir, "", "template", "new", "plain").RequireOK()
	target := t.TempDir()

	testutil.Run(t, target, "", "project", "create", "--template", dir+"/plain", "--target", target, "--quiet",
		"--version-range", "^1").RequireError()
}
