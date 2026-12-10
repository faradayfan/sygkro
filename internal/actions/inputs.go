package actions

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// outOrStdout returns w, or os.Stdout when w is nil.
func outOrStdout(w io.Writer) io.Writer {
	if w == nil {
		return os.Stdout
	}
	return w
}

// inOrStdin returns r, or os.Stdin when r is nil.
func inOrStdin(r io.Reader) io.Reader {
	if r == nil {
		return os.Stdin
	}
	return r
}

// parseInputFlags turns "name=value" strings into a map. The value is
// everything after the first "=", so it may itself contain "=".
func parseInputFlags(flags []string) (map[string]string, error) {
	provided := make(map[string]string, len(flags))
	for _, flag := range flags {
		name, value, found := strings.Cut(flag, "=")
		if !found || name == "" {
			return nil, fmt.Errorf("invalid input %q: want name=value", flag)
		}
		provided[name] = value
	}
	return provided, nil
}

// collectInputs resolves the value of every template input.
//
// An input named in provided takes that value. Of the rest, in quiet mode
// each takes its default; otherwise the user is prompted once per input, in
// alphabetical order of the input name, and an empty answer keeps the default.
// It is an error for provided to name an input the template does not define.
func collectInputs(defaults, provided map[string]string, quiet bool, in io.Reader, out io.Writer) (map[string]string, error) {
	keys := make([]string, 0, len(defaults))
	for key := range defaults {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	unknown := make([]string, 0)
	for name := range provided {
		if _, ok := defaults[name]; !ok {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return nil, fmt.Errorf("the template has no input named %s (it defines: %s)",
			strings.Join(unknown, ", "), strings.Join(keys, ", "))
	}

	inputs := make(map[string]string, len(defaults))
	reader := bufio.NewReader(in)
	prompted := false
	for _, key := range keys {
		defaultVal := defaults[key]

		if value, ok := provided[key]; ok {
			inputs[key] = value
			continue
		}
		if quiet {
			inputs[key] = defaultVal
			continue
		}

		if !prompted {
			fmt.Fprintln(out, "Please provide values for the following inputs:")
			prompted = true
		}
		fmt.Fprintf(out, "%s (default: %s): ", key, defaultVal)
		userInput, err := reader.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("error reading input for %s: %w", key, err)
		}
		userInput = strings.TrimSpace(userInput)
		if userInput == "" {
			userInput = defaultVal
		}
		inputs[key] = userInput
	}

	return inputs, nil
}

// trackingRef returns the ref a project should follow on later syncs, given
// the full name of the ref the template was fetched at (for example
// "refs/heads/feature/x") and the commit that ref pointed to.
//
// A branch or tag is tracked by its short name. A template fetched at a bare
// commit has no ref to follow, so the project is pinned to that commit.
func trackingRef(headRef, commitSHA string) string {
	for _, prefix := range []string{"refs/heads/", "refs/tags/"} {
		if strings.HasPrefix(headRef, prefix) {
			return strings.TrimPrefix(headRef, prefix)
		}
	}
	if headRef == "HEAD" {
		return commitSHA
	}
	return headRef
}
