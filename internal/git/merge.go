package git

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
)

// MergeStatus represents the outcome of merging a single file.
type MergeStatus int

const (
	MergeClean       MergeStatus = iota // Clean merge applied
	MergeConflict                       // Conflict detected, markers written into the project file
	MergeNewFile                        // New file from template added to project
	MergeDeletedFile                    // File deleted in template, not auto-deleted
	MergeUnchanged                      // No changes needed
)

// MergeFileResult represents the outcome of merging a single file.
type MergeFileResult struct {
	RelPath string      // Relative path within the project
	Status  MergeStatus // Outcome of the merge
	// Binary is set on a conflict in a file that is not text. Such a file
	// cannot hold conflict markers, so the project's version is kept as is
	// and the template's version is written next to it, with
	// BinaryConflictSuffix added to its name.
	Binary bool
}

// MergeResult represents the outcome of merging all template files.
type MergeResult struct {
	Files       []MergeFileResult
	HasConflict bool
}

// ThreeWayMerge performs a 3-way merge of template changes into the project.
//
// baseDir:   rendered old template (at the previously synced commit)
// oursDir:   current project directory (with user customizations)
// theirsDir: rendered new template (at the latest commit)
//
// For each file, it determines the appropriate action based on which
// directories contain the file and whether contents have changed.
func ThreeWayMerge(baseDir, oursDir, theirsDir string) (*MergeResult, error) {
	baseFiles, err := collectFiles(baseDir)
	if err != nil {
		return nil, fmt.Errorf("failed to collect base files: %w", err)
	}

	theirsFiles, err := collectFiles(theirsDir)
	if err != nil {
		return nil, fmt.Errorf("failed to collect theirs files: %w", err)
	}

	// Build union of all file paths
	allFiles := make(map[string]bool)
	for f := range baseFiles {
		allFiles[f] = true
	}
	for f := range theirsFiles {
		allFiles[f] = true
	}

	result := &MergeResult{}

	for relPath := range allFiles {
		_, inBase := baseFiles[relPath]
		_, inTheirs := theirsFiles[relPath]

		oursPath := filepath.Join(oursDir, relPath)
		oursExists := fileExists(oursPath)

		fileResult, err := mergeOneFile(baseDir, oursDir, theirsDir, relPath, inBase, oursExists, inTheirs)
		if err != nil {
			return nil, fmt.Errorf("failed to merge %s: %w", relPath, err)
		}

		if fileResult.Status != MergeUnchanged {
			result.Files = append(result.Files, *fileResult)
		}
		if fileResult.Status == MergeConflict {
			result.HasConflict = true
		}
	}

	return result, nil
}

// mergeOneFile determines and executes the merge strategy for a single file.
func mergeOneFile(baseDir, oursDir, theirsDir, relPath string, inBase, oursExists, inTheirs bool) (*MergeFileResult, error) {
	basePath := filepath.Join(baseDir, relPath)
	oursPath := filepath.Join(oursDir, relPath)
	theirsPath := filepath.Join(theirsDir, relPath)

	switch {
	case inBase && oursExists && inTheirs:
		// Normal case: file exists in all three — 3-way merge
		baseContent, _ := os.ReadFile(basePath)
		theirsContent, _ := os.ReadFile(theirsPath)

		// If template didn't change, nothing to do
		if bytes.Equal(baseContent, theirsContent) {
			return &MergeFileResult{RelPath: relPath, Status: MergeUnchanged}, nil
		}

		oursContent, _ := os.ReadFile(oursPath)

		// If user hasn't modified, just take theirs
		if bytes.Equal(baseContent, oursContent) {
			return &MergeFileResult{
				RelPath: relPath,
				Status:  MergeClean,
			}, nil
		}

		// Both sides ended up with the same content
		if bytes.Equal(oursContent, theirsContent) {
			return &MergeFileResult{RelPath: relPath, Status: MergeUnchanged}, nil
		}

		// Both changed. A file that is not text cannot be merged line by line.
		if isBinary(baseContent) || isBinary(oursContent) || isBinary(theirsContent) {
			return &MergeFileResult{RelPath: relPath, Status: MergeConflict, Binary: true}, nil
		}

		_, hasConflict, err := mergeFile(basePath, oursPath, theirsPath)
		if err != nil {
			return nil, err
		}

		if hasConflict {
			return &MergeFileResult{RelPath: relPath, Status: MergeConflict}, nil
		}

		return &MergeFileResult{
			RelPath: relPath,
			Status:  MergeClean,
		}, nil

	case inBase && oursExists && !inTheirs:
		// Template deleted the file — report but don't auto-delete
		return &MergeFileResult{RelPath: relPath, Status: MergeDeletedFile}, nil

	case inBase && !oursExists && inTheirs:
		// User deleted the file
		baseContent, _ := os.ReadFile(basePath)
		theirsContent, _ := os.ReadFile(theirsPath)
		if bytes.Equal(baseContent, theirsContent) {
			// Template didn't change — respect user's deletion
			return &MergeFileResult{RelPath: relPath, Status: MergeUnchanged}, nil
		}
		// Template changed — treat as new file
		return &MergeFileResult{RelPath: relPath, Status: MergeNewFile}, nil

	case inBase && !oursExists && !inTheirs:
		// Both deleted — nothing to do
		return &MergeFileResult{RelPath: relPath, Status: MergeUnchanged}, nil

	case !inBase && oursExists && inTheirs:
		// File exists in project and new template but not in old template
		oursContent, _ := os.ReadFile(oursPath)
		theirsContent, _ := os.ReadFile(theirsPath)
		if bytes.Equal(oursContent, theirsContent) {
			return &MergeFileResult{RelPath: relPath, Status: MergeUnchanged}, nil
		}
		// Different contents, no common ancestor
		if isBinary(oursContent) || isBinary(theirsContent) {
			return &MergeFileResult{RelPath: relPath, Status: MergeConflict, Binary: true}, nil
		}
		_, hasConflict, err := mergeFileWithEmptyBase(oursPath, theirsPath)
		if err != nil {
			return nil, err
		}
		if hasConflict {
			return &MergeFileResult{RelPath: relPath, Status: MergeConflict}, nil
		}
		return &MergeFileResult{RelPath: relPath, Status: MergeClean}, nil

	case !inBase && !oursExists && inTheirs:
		// New file from template — add to project
		return &MergeFileResult{RelPath: relPath, Status: MergeNewFile}, nil

	default:
		return &MergeFileResult{RelPath: relPath, Status: MergeUnchanged}, nil
	}
}

// mergeFile runs git merge-file on three files and returns the merged content.
// Returns (mergedContent, hasConflict, error).
func mergeFile(basePath, oursPath, theirsPath string) ([]byte, bool, error) {
	// git merge-file modifies the first file in-place, so we work with temp copies
	tmpDir, err := os.MkdirTemp("", "sygkro-merge-*")
	if err != nil {
		return nil, false, fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	oursCopy := filepath.Join(tmpDir, "ours")
	baseCopy := filepath.Join(tmpDir, "base")
	theirsCopy := filepath.Join(tmpDir, "theirs")

	oursContent, err := os.ReadFile(oursPath)
	if err != nil {
		return nil, false, fmt.Errorf("failed to read ours: %w", err)
	}
	baseContent, err := os.ReadFile(basePath)
	if err != nil {
		return nil, false, fmt.Errorf("failed to read base: %w", err)
	}
	theirsContent, err := os.ReadFile(theirsPath)
	if err != nil {
		return nil, false, fmt.Errorf("failed to read theirs: %w", err)
	}

	if err := os.WriteFile(oursCopy, oursContent, 0644); err != nil {
		return nil, false, err
	}
	if err := os.WriteFile(baseCopy, baseContent, 0644); err != nil {
		return nil, false, err
	}
	if err := os.WriteFile(theirsCopy, theirsContent, 0644); err != nil {
		return nil, false, err
	}

	cmd := exec.Command("git", "merge-file", "-p", "--diff3",
		"-L", "project",
		"-L", "base",
		"-L", "template",
		oursCopy, baseCopy, theirsCopy,
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()

	return mergeFileOutcome(err, stdout.Bytes(), stderr.String())
}

// maxMergeConflicts is the largest conflict count git merge-file reports
// through its exit status. Anything above it is a failure, not a count.
const maxMergeConflicts = 127

// mergeFileOutcome interprets the result of running git merge-file, which
// exits 0 for a clean merge, with the number of conflicts (at most 127) when
// there are conflicts, and with a higher status when the merge itself failed.
func mergeFileOutcome(runErr error, merged []byte, stderr string) ([]byte, bool, error) {
	if runErr == nil {
		return merged, false, nil
	}
	if exitErr, ok := runErr.(*exec.ExitError); ok {
		if code := exitErr.ExitCode(); code > 0 && code <= maxMergeConflicts {
			return merged, true, nil
		}
	}
	return nil, false, fmt.Errorf("git merge-file failed: %v: %s", runErr, stderr)
}

// isBinary reports whether content looks like something other than text, the
// same way git decides: a NUL byte near the start.
func isBinary(content []byte) bool {
	const sniffLen = 8000
	if len(content) > sniffLen {
		content = content[:sniffLen]
	}
	return bytes.IndexByte(content, 0) >= 0
}

// mergeFileWithEmptyBase runs a merge with an empty base (no common ancestor).
func mergeFileWithEmptyBase(oursPath, theirsPath string) ([]byte, bool, error) {
	tmpDir, err := os.MkdirTemp("", "sygkro-merge-*")
	if err != nil {
		return nil, false, fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	emptyBase := filepath.Join(tmpDir, "base")
	if err := os.WriteFile(emptyBase, []byte{}, 0644); err != nil {
		return nil, false, err
	}

	oursCopy := filepath.Join(tmpDir, "ours")
	theirsCopy := filepath.Join(tmpDir, "theirs")

	oursContent, err := os.ReadFile(oursPath)
	if err != nil {
		return nil, false, fmt.Errorf("failed to read ours: %w", err)
	}
	theirsContent, err := os.ReadFile(theirsPath)
	if err != nil {
		return nil, false, fmt.Errorf("failed to read theirs: %w", err)
	}

	if err := os.WriteFile(oursCopy, oursContent, 0644); err != nil {
		return nil, false, err
	}
	if err := os.WriteFile(theirsCopy, theirsContent, 0644); err != nil {
		return nil, false, err
	}

	cmd := exec.Command("git", "merge-file", "-p", "--diff3",
		"-L", "project",
		"-L", "base",
		"-L", "template",
		oursCopy, emptyBase, theirsCopy,
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()

	return mergeFileOutcome(err, stdout.Bytes(), stderr.String())
}

// ApplyMerge applies the merge result to the project directory.
// For clean merges, the project file is overwritten with the merged content.
// For conflicts, the project file is overwritten with the merged content,
// which holds conflict markers around each region that could not be merged.
// A conflicting binary file is left as the project has it, and the template's
// version is written next to it with BinaryConflictSuffix added to its name.
// For new files, the file is created from the template, with its mode.
// For deleted files, no action is taken (only reported).
func ApplyMerge(projectDir, baseDir, theirsDir string, result *MergeResult) error {
	for _, f := range result.Files {
		projectPath := filepath.Join(projectDir, f.RelPath)
		basePath := filepath.Join(baseDir, f.RelPath)
		theirsPath := filepath.Join(theirsDir, f.RelPath)

		switch f.Status {
		case MergeClean, MergeConflict:
			if f.Binary {
				// The project's file is kept as it is. The template's
				// version goes next to it so the conflict stays visible
				// until someone resolves it.
				content, err := os.ReadFile(theirsPath)
				if err != nil {
					return fmt.Errorf("failed to read template file %s: %w", f.RelPath, err)
				}
				if err := os.WriteFile(projectPath+BinaryConflictSuffix, content, 0644); err != nil {
					return fmt.Errorf("failed to write %s: %w", f.RelPath+BinaryConflictSuffix, err)
				}
				continue
			}

			merged, err := mergedContent(basePath, projectPath, theirsPath)
			if err != nil {
				return fmt.Errorf("failed to merge %s: %w", f.RelPath, err)
			}

			// Preserve original file permissions
			mode := os.FileMode(0644)
			if info, err := os.Stat(projectPath); err == nil {
				mode = info.Mode()
			}

			if err := os.WriteFile(projectPath, merged, mode); err != nil {
				return fmt.Errorf("failed to write merged file %s: %w", f.RelPath, err)
			}

		case MergeNewFile:
			content, err := os.ReadFile(theirsPath)
			if err != nil {
				return fmt.Errorf("failed to read new template file %s: %w", f.RelPath, err)
			}

			mode := os.FileMode(0644)
			if info, err := os.Stat(theirsPath); err == nil {
				mode = info.Mode().Perm()
			}

			if err := os.MkdirAll(filepath.Dir(projectPath), 0755); err != nil {
				return fmt.Errorf("failed to create directory for new file: %w", err)
			}
			if err := os.WriteFile(projectPath, content, mode); err != nil {
				return fmt.Errorf("failed to write new file %s: %w", f.RelPath, err)
			}
			// WriteFile only applies mode when it creates the file.
			if err := os.Chmod(projectPath, mode); err != nil {
				return fmt.Errorf("failed to set mode of new file %s: %w", f.RelPath, err)
			}

		case MergeDeletedFile:
			// Don't delete — just reported in the result

		case MergeUnchanged:
			// Nothing to do
		}
	}

	return nil
}

// mergedContent returns what a project file should hold after merging the
// template's change into it. When the project has not changed the file the
// template's version is taken whole, without a line-based merge, so the
// result is right for any kind of file.
func mergedContent(basePath, oursPath, theirsPath string) ([]byte, error) {
	if !fileExists(basePath) {
		merged, _, err := mergeFileWithEmptyBase(oursPath, theirsPath)
		return merged, err
	}

	baseContent, err := os.ReadFile(basePath)
	if err != nil {
		return nil, err
	}
	oursContent, err := os.ReadFile(oursPath)
	if err != nil {
		return nil, err
	}
	if bytes.Equal(baseContent, oursContent) {
		return os.ReadFile(theirsPath)
	}

	merged, _, err := mergeFile(basePath, oursPath, theirsPath)
	return merged, err
}

// conflictStartMarker and conflictEndMarker are the first and last line that
// sync writes around a region it could not merge.
const (
	conflictStartMarker = "<<<<<<< project"
	conflictEndMarker   = ">>>>>>> template"
)

// BinaryConflictSuffix is added to the name of a binary file to name the copy
// of the template's version that sync leaves next to it on a conflict.
const BinaryConflictSuffix = ".sygkro-template"

// UnresolvedConflicts returns what an earlier sync left unresolved among the
// files the template manages at either version: project files that still hold
// conflict markers, and the template's copies of binary files that conflicted.
// Paths are relative to oursDir and sorted.
func UnresolvedConflicts(baseDir, oursDir, theirsDir string) ([]string, error) {
	managed := make(map[string]bool)
	for _, dir := range []string{baseDir, theirsDir} {
		files, err := collectFiles(dir)
		if err != nil {
			return nil, err
		}
		for f := range files {
			managed[f] = true
		}
	}

	var unresolved []string
	for relPath := range managed {
		if fileExists(filepath.Join(oursDir, relPath+BinaryConflictSuffix)) {
			unresolved = append(unresolved, relPath+BinaryConflictSuffix)
		}

		content, err := os.ReadFile(filepath.Join(oursDir, relPath))
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		if isBinary(content) {
			continue
		}
		if hasLine(content, conflictStartMarker) && hasLine(content, conflictEndMarker) {
			unresolved = append(unresolved, relPath)
		}
	}
	sort.Strings(unresolved)

	return unresolved, nil
}

// hasLine reports whether content has a line that is exactly line.
func hasLine(content []byte, line string) bool {
	for _, l := range bytes.Split(content, []byte("\n")) {
		if string(bytes.TrimRight(l, "\r")) == line {
			return true
		}
	}
	return false
}

// collectFiles walks a directory and returns a set of relative file paths.
func collectFiles(dir string) (map[string]bool, error) {
	files := make(map[string]bool)
	if dir == "" {
		return files, nil
	}

	// Check if directory exists
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return files, nil
	}

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		relPath, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		files[relPath] = true
		return nil
	})

	return files, err
}

// fileExists checks if a file exists at the given path.
func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
