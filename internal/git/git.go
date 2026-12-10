package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

func runCommand(execDir string, command string, args ...string) (string, error) {
	cmd := exec.Command(command, args...)
	stderr := &bytes.Buffer{}
	stdout := &bytes.Buffer{}
	cmd.Dir = execDir

	cmd.Stderr = stderr
	cmd.Stdout = stdout
	err := cmd.Run()

	if err != nil {
		return stdout.String(), fmt.Errorf("command failed: %w: %s", err, stderr.String())
	}

	return stdout.String(), nil
}

// GitCheckout checks out a specific commit, branch, or tag in the given repo.
func GitCheckout(repoPath string, commitish string) error {
	stdOut, err := runCommand(repoPath, "git", "checkout", commitish)
	if err != nil {
		return fmt.Errorf("git checkout failed: %w: %s", err, stdOut)
	}

	return nil
}

func gitDiff(current string, ideal string) (string, error) {
	// Prepare the git diff command.
	args := []string{
		"--no-pager",
		"-c",
		"diff.noprefix=",
		"diff",
		"--no-index",
		"--relative",
		"--binary",
		"--src-prefix=upstream-template-old/",
		"--dst-prefix=upstream-template-new/",
		"--no-ext-diff",
		"--no-color",
		current,
		ideal,
	}
	stdOut, _ := runCommand(current, "git", args...)

	// git names each side "<prefix><directory>/<file>". Strip the temporary
	// directories so headers read "<prefix>/<file>". An added or deleted file
	// has no counterpart, and git then puts the other side's directory after
	// this side's prefix, so every combination is stripped.
	fixedDiff := stdOut
	for _, prefix := range []string{"upstream-template-old", "upstream-template-new"} {
		for _, dir := range []string{current, ideal} {
			fixedDiff = strings.ReplaceAll(fixedDiff, prefix+dir, prefix)
		}
	}

	return fixedDiff, nil
}
