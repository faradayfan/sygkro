package actions

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/faradayfan/sygkro/internal/config"
	"github.com/faradayfan/sygkro/internal/git"
)

// SyncOptions configures Sync.
type SyncOptions struct {
	ConfigPath   string    // Path to the project's sync config file
	GitRef       string    // Template ref to sync to; overrides the tracked ref and stops following a version range
	VersionRange string    // Version range to follow from now on, for example "^1.2"
	Inputs       []string  // Input values to change, each as "name=value"
	Out          io.Writer // Destination for messages; defaults to os.Stdout
}

// Sync brings template changes into a project with a 3-way merge per file:
// base is the template as last synced, ours is the project, theirs is the
// template at the latest version of the tracked ref. The project is the
// directory that holds the sync config file.
//
// Inputs changes the value of template inputs. The base is rendered with the
// values the project had and theirs with the new values, so the change
// reaches every place the template uses the input and merges with the
// project's own edits like any other template change.
//
// A file that both the project and the template changed in the same place is
// left with conflict markers around that place. Sync then records the new
// template version and returns an error naming the conflicted files; resolving
// the markers completes the sync. Sync refuses to run again while markers from
// an earlier sync remain.
func Sync(opts SyncOptions) error {
	out := outOrStdout(opts.Out)

	syncConfig, err := config.ReadSyncConfig(opts.ConfigPath)
	if err != nil {
		return err
	}
	projectDir := filepath.Dir(opts.ConfigPath)

	recordedSource := syncConfig.Source
	if err := trackRefOrRange(&syncConfig.Source, opts.GitRef, opts.VersionRange); err != nil {
		return err
	}

	oldVersion := syncConfig.Source.TemplateVersion

	// Clone with full history so we can access both old and new commits
	templateDir, resolved, err := fetchTrackedTemplate(&syncConfig.Source)
	if err != nil {
		return err
	}
	defer templateDir.Cleanup()

	if resolved != nil {
		fmt.Fprintf(out, "  template version %s matches the range %s\n", resolved.Version, syncConfig.Source.TemplateVersionRange)
		if resolved.Newer != "" {
			fmt.Fprintf(out, "  note: template version %s is available but outside the range %s\n", resolved.Newer, syncConfig.Source.TemplateVersionRange)
		}
	}

	// Without a commit there is no way to tell what the template changed
	// since the last sync, which is what a sync merges.
	if templateDir.CommitSHA == "" {
		return fmt.Errorf("cannot sync with template %s: it is not a git repository with at least one commit", syncConfig.Source.TemplatePath)
	}

	// The repository may hold the template in a directory.
	templateRoot, err := git.TemplateRoot(templateDir.Path, syncConfig.Source.TemplateDirectory)
	if err != nil {
		return err
	}

	tmplConfig, err := config.ReadTemplateConfig(filepath.Join(templateRoot, config.TemplateConfigFileName))
	if err != nil {
		return fmt.Errorf("failed to read template config: %w", err)
	}

	configChanged := addNewInputs(tmplConfig, syncConfig, opts.ConfigPath, out)

	// The base is rendered with the inputs as they were, the new template
	// with the inputs as they will be.
	baseInputs := make(map[string]string, len(syncConfig.Inputs))
	for name, value := range syncConfig.Inputs {
		baseInputs[name] = value
	}
	inputsChanged, err := changeInputs(tmplConfig, syncConfig, opts.Inputs, out)
	if err != nil {
		return err
	}
	configChanged = configChanged || inputsChanged

	// Render the NEW template (at HEAD)
	theirsTmpDir, err := os.MkdirTemp("", "sygkro-theirs-*")
	if err != nil {
		return fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(theirsTmpDir)

	if err := git.RenderTemplateAtPath(templateRoot, theirsTmpDir, syncConfig.Inputs); err != nil {
		return fmt.Errorf("failed to render new template: %w", err)
	}

	// Render the OLD template (at previously synced version)
	baseTmpDir, err := os.MkdirTemp("", "sygkro-base-*")
	if err != nil {
		return fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(baseTmpDir)

	if oldVersion != "" {
		if err := git.GitCheckout(templateDir.Path, oldVersion); err != nil {
			return fmt.Errorf("failed to checkout old template version %s: %w", oldVersion, err)
		}
		oldTemplateRoot, err := git.TemplateRoot(templateDir.Path, syncConfig.Source.TemplateDirectory)
		if err != nil {
			return fmt.Errorf("at the synced version %s: %w", oldVersion, err)
		}
		if err := git.RenderTemplateAtPath(oldTemplateRoot, baseTmpDir, baseInputs); err != nil {
			return fmt.Errorf("failed to render old template: %w", err)
		}
	}

	unresolved, err := git.UnresolvedConflicts(baseTmpDir, projectDir, theirsTmpDir)
	if err != nil {
		return fmt.Errorf("failed to check for unresolved conflicts: %w", err)
	}
	if len(unresolved) > 0 {
		return fmt.Errorf("cannot sync: an earlier sync left conflicts in %s: resolve the conflict markers, and delete each %s file once you have dealt with it", strings.Join(unresolved, ", "), git.BinaryConflictSuffix)
	}

	// 3-way merge: base (old template) vs ours (project) vs theirs (new template)
	mergeResult, err := git.ThreeWayMerge(baseTmpDir, projectDir, theirsTmpDir)
	if err != nil {
		return fmt.Errorf("failed to merge: %w", err)
	}

	if err := git.ApplyMerge(projectDir, baseTmpDir, theirsTmpDir, mergeResult); err != nil {
		return fmt.Errorf("failed to apply merge: %w", err)
	}

	sort.Slice(mergeResult.Files, func(i, j int) bool {
		return mergeResult.Files[i].RelPath < mergeResult.Files[j].RelPath
	})

	var conflicted []string
	for _, f := range mergeResult.Files {
		switch f.Status {
		case git.MergeClean:
			fmt.Fprintf(out, "  updated: %s\n", f.RelPath)
		case git.MergeConflict:
			conflicted = append(conflicted, f.RelPath)
			if f.Binary {
				fmt.Fprintf(out, "  conflict (binary file, kept the project's version; the template's version is in %s): %s\n", f.RelPath+git.BinaryConflictSuffix, f.RelPath)
			} else {
				fmt.Fprintf(out, "  conflict: %s\n", f.RelPath)
			}
		case git.MergeNewFile:
			fmt.Fprintf(out, "  added: %s\n", f.RelPath)
		case git.MergeDeletedFile:
			fmt.Fprintf(out, "  deleted in template (kept): %s\n", f.RelPath)
		}
	}

	syncConfig.Source.TemplateVersion = templateDir.CommitSHA
	if syncConfig.Source != recordedSource {
		configChanged = true
	}
	if configChanged {
		if err := syncConfig.Write(opts.ConfigPath); err != nil {
			return fmt.Errorf("failed to write sync config: %w", err)
		}
	}

	if len(conflicted) > 0 {
		return fmt.Errorf("sync left conflicts in %s: resolve them, then the sync is complete", strings.Join(conflicted, ", "))
	}

	if len(mergeResult.Files) == 0 {
		fmt.Fprintln(out, "No differences found.")
	} else {
		fmt.Fprintln(out, "Sync completed successfully.")
	}

	return nil
}

// addNewInputs gives the project a value for every input the template defines
// that the project does not have yet, which happens when a template gains an
// input after the project was created. Each takes the template's default. It
// reports whether syncConfig was changed.
func addNewInputs(tmplConfig *config.TemplateConfig, syncConfig *config.SyncConfig, configPath string, out io.Writer) bool {
	var added []string
	for name := range tmplConfig.Templating.Inputs {
		if _, ok := syncConfig.Inputs[name]; !ok {
			added = append(added, name)
		}
	}
	if len(added) == 0 {
		return false
	}
	sort.Strings(added)

	if syncConfig.Inputs == nil {
		syncConfig.Inputs = make(map[string]string, len(added))
	}
	for _, name := range added {
		value := tmplConfig.Templating.Inputs[name]
		syncConfig.Inputs[name] = value
		fmt.Fprintf(out, "  new template input %s set to its default %q (recorded in %s)\n", name, value, configPath)
	}

	return true
}

// changeInputs sets the inputs named in flags ("name=value") to their new
// values in syncConfig. It is an error to name an input the template does not
// define. It reports whether any value changed.
func changeInputs(tmplConfig *config.TemplateConfig, syncConfig *config.SyncConfig, flags []string, out io.Writer) (bool, error) {
	provided, err := parseInputFlags(flags)
	if err != nil {
		return false, err
	}

	names := make([]string, 0, len(provided))
	var unknown []string
	for name := range provided {
		if _, ok := tmplConfig.Templating.Inputs[name]; !ok {
			unknown = append(unknown, name)
		}
		names = append(names, name)
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return false, fmt.Errorf("the template does not define the input %s", strings.Join(unknown, ", "))
	}
	sort.Strings(names)

	changed := false
	for _, name := range names {
		old, value := syncConfig.Inputs[name], provided[name]
		if old == value {
			continue
		}
		syncConfig.Inputs[name] = value
		changed = true
		fmt.Fprintf(out, "  input %s changed from %q to %q\n", name, old, value)
	}

	return changed, nil
}
