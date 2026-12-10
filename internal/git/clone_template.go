package git

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

// commitRegex is precompiled to detect commit SHA strings.
var commitRegex = regexp.MustCompile("^[0-9a-fA-F]{7,40}$")

// enum for template reference types
type TemplateReferenceType int

const (
	TemplateReferenceTypeUnknown TemplateReferenceType = iota
	TemplateReferenceTypeSSH
	TemplateReferenceTypeHTTPS
	TemplateReferenceTypeSimpleGH
	TemplateReferenceTypeLocalPath
)

// TemplateDirResult holds the result of GetTemplateDir.
type TemplateDirResult struct {
	Path      string // Local directory path for the repository
	CommitSHA string // HEAD commit SHA (if available)
	HeadRef   string // HEAD reference (e.g., branch or tag name)
	Cleanup   func() // Function to clean up resources (e.g., remove temporary directory)
}

// GetTemplateReferenceType determines the type of the template reference.
func GetTemplateReferenceType(templateRef string) TemplateReferenceType {
	if strings.HasPrefix(templateRef, "git@") && strings.Contains(templateRef, ":") && strings.HasSuffix(templateRef, ".git") {
		return TemplateReferenceTypeSSH
	}

	if strings.HasPrefix(templateRef, "https://") && strings.HasSuffix(templateRef, ".git") {
		return TemplateReferenceTypeHTTPS
	}

	if strings.HasPrefix(templateRef, "gh:") {
		return TemplateReferenceTypeSimpleGH
	}

	if _, err := os.Stat(templateRef); err == nil {
		return TemplateReferenceTypeLocalPath
	}

	return TemplateReferenceTypeUnknown
}

// GetTemplateDir fetches a template so that a project can be created from or
// linked to it, and returns its local directory, commit and ref.
//
// Supported templateRef formats:
//   - SSH clone URL: git@github.com:<repo-owner>/<repo>.git
//   - HTTPS clone URL: https://github.com/<repo-owner>/<repo>.git
//   - Simplified syntax: gh:<repo-owner>/<repo>
//   - Path to a local directory
//
// The reference parameter specifies the branch, tag, or commit SHA to use. If
// it is empty, the default branch is used.
//
// A local directory that is a git repository with at least one commit is
// cloned like any remote, so the result reflects what is committed there and
// the directory itself is never modified. Any other local directory is used in
// place, with no commit or ref recorded.
func GetTemplateDir(templateRef string, reference string) (*TemplateDirResult, error) {
	return fetchTemplateDir(templateRef, reference, false)
}

// GetTemplateDirForSync is GetTemplateDir with the template's full history, so
// that both the previously synced commit and the latest one are available for
// a 3-way merge.
func GetTemplateDirForSync(templateRef string, reference string) (*TemplateDirResult, error) {
	return fetchTemplateDir(templateRef, reference, true)
}

// isCommittedGitRepo reports whether dir is the root of a git repository that
// has at least one commit on its current HEAD.
func isCommittedGitRepo(dir string) bool {
	repo, err := git.PlainOpen(dir)
	if err != nil {
		return false
	}
	_, err = repo.Head()
	return err == nil
}

func fetchTemplateDir(templateRef string, gitRef string, fullHistory bool) (*TemplateDirResult, error) {
	isCommit := gitRef != "" && commitRegex.MatchString(gitRef)
	isTag := false
	isLocal := false

	switch GetTemplateReferenceType(templateRef) {
	case TemplateReferenceTypeUnknown:
		return nil, fmt.Errorf("unsupported template reference format: %s", templateRef)
	case TemplateReferenceTypeSimpleGH:
		repoSpec := strings.TrimPrefix(templateRef, "gh:")
		templateRef = fmt.Sprintf("git@github.com:%s.git", repoSpec)
	case TemplateReferenceTypeLocalPath:
		if !isCommittedGitRepo(templateRef) {
			return &TemplateDirResult{
				Path:    templateRef,
				Cleanup: func() {},
			}, nil
		}
		absPath, err := filepath.Abs(templateRef)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve template path %s: %w", templateRef, err)
		}
		templateRef = absPath
		isLocal = true
	}

	tmpDir, err := os.MkdirTemp("", "sygkro-template-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temporary directory: %w", err)
	}

	cleanup := func() {
		os.RemoveAll(tmpDir)
	}

	success := false
	defer func() {
		if !success {
			cleanup()
		}
	}()

	cloneOpts := &git.CloneOptions{
		URL: templateRef,
	}

	// A commit can be anywhere in history, and a sync needs the old commit as
	// well as the new one, so both need a full clone. A local clone is cheap,
	// so it is never made shallow.
	if !fullHistory && !isCommit && !isLocal {
		cloneOpts.Depth = 1
	}

	if gitRef != "" && !isCommit {
		// Assume it's a branch by default.
		cloneOpts.ReferenceName = plumbing.NewBranchReferenceName(gitRef)
		cloneOpts.SingleBranch = true
	}

	repo, err := git.PlainClone(tmpDir, false, cloneOpts)
	if err != nil && gitRef != "" && !isCommit {
		// If branch clone fails, try assuming it's a tag.
		cloneOpts.ReferenceName = plumbing.NewTagReferenceName(gitRef)
		repo, err = git.PlainClone(tmpDir, false, cloneOpts)
		isTag = true
	}
	if err != nil {
		return nil, fmt.Errorf("failed to clone repository %s: %w", templateRef, err)
	}

	// If gitRef is a commit SHA, checkout that commit.
	if isCommit {
		wt, err := repo.Worktree()
		if err != nil {
			return nil, fmt.Errorf("failed to get worktree: %w", err)
		}
		err = wt.Checkout(&git.CheckoutOptions{
			Hash: plumbing.NewHash(gitRef),
		})
		if err != nil {
			return nil, fmt.Errorf("failed to checkout commit %s: %w", gitRef, err)
		}
	}

	head, err := repo.Head()
	if err != nil {
		return nil, fmt.Errorf("failed to get HEAD commit: %w", err)
	}
	headRef := head.Name().String()
	if isTag {
		tagHead, err := repo.Tag(gitRef)
		if err != nil {
			return nil, fmt.Errorf("failed to get tag %s: %w", gitRef, err)
		}
		headRef = tagHead.Name().String()
	}

	success = true
	return &TemplateDirResult{
		Path:      tmpDir,
		CommitSHA: head.Hash().String(),
		HeadRef:   headRef,
		Cleanup:   cleanup,
	}, nil
}
