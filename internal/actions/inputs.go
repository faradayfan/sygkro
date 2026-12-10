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

// collectInputs resolves the value of every template input.
//
// In quiet mode each input takes its default. Otherwise the user is prompted
// once per input, in alphabetical order of the input name, and an empty answer
// keeps the default.
func collectInputs(defaults map[string]string, quiet bool, in io.Reader, out io.Writer) (map[string]string, error) {
	inputs := make(map[string]string, len(defaults))

	if quiet {
		for key, defaultVal := range defaults {
			inputs[key] = defaultVal
		}
		return inputs, nil
	}

	keys := make([]string, 0, len(defaults))
	for key := range defaults {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	reader := bufio.NewReader(in)
	fmt.Fprintln(out, "Please provide values for the following inputs:")
	for _, key := range keys {
		defaultVal := defaults[key]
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

// trackingRefFromHead reduces a full git reference name (for example
// "refs/heads/main") to the short name stored in the sync config.
func trackingRefFromHead(headRef string) string {
	parts := strings.Split(headRef, "/")
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}
