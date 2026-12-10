# sygkro

> This project is in early development

**sygkro** is a project templating and synchronization tool written in Go inspired by [Cookiecutter](https://github.com/cookiecutter/cookiecutter) and [Cruft](https://github.com/cruft/cruft). It helps you create, manage, and update projects based on customizable templates, keeping your projects in sync with evolving boilerplate over time.

## Table of Contents

- [sygkro](#sygkro)
  - [Table of Contents](#table-of-contents)
  - [Features](#features)
  - [Installation](#installation)
    - [Prerequisites](#prerequisites)
    - [Building from Source](#building-from-source)
    - [Usage](#usage)
      - [Creating a New Template](#creating-a-new-template)
      - [Creating a New Project](#creating-a-new-project)
      - [Linking an Existing Project to a Template](#linking-an-existing-project-to-a-template)
      - [Viewing Differences](#viewing-differences)
      - [Syncing Projects with Template Changes](#syncing-projects-with-template-changes)
    - [Configuration Files](#configuration-files)
    - [Git \& Diff Integration](#git--diff-integration)
    - [Contributing](#contributing)
    - [License](#license)

## Features

- **Project Templating:**  
  Create new project templates with default configurations and sample files.
- **Project Generation:**  
  Generate new projects from templates (local or Git-based) using customizable inputs.
- **Diff & Sync:**  
  Compare your project against its originating template with a Git-style diff.
- **Git Integration:**  
  Clone template repositories via SSH or HTTPS, using simplified syntax (e.g. `gh:owner/repo`), and track template versions using commit SHAs.

## Installation

### Prerequisites

- [Go](https://golang.org/) 1.27+
- Git (configured for SSH and/or HTTPS)

### Building from Source

Clone the repository:

```bash
git clone https://github.com/faraday/sygkro.git
cd sygkro
```

Build the binary:

```bash
go build -o sygkro ./main.go
```

Optionally, move the sygkro binary into your PATH.

### Usage

sygkro is organized into several subcommands for managing templates and projects.

#### Creating a New Template

Generate a new project template directory with default configuration:

sygkro template new `<template-name>`

This command creates a directory named `<template-name>` containing:

- A default `.sygkro.template.yaml` configuration file.
- A `README` with templating examples.

#### Creating a New Project

Generate a new project from an existing template:

```bash
sygkro project create --template <template-ref> --target <target-directory>
```

- `<template-ref>`:
  A local path or remote Git repository reference. Supported formats:

  > A template should be a git repository. A local template is read at its last commit, so uncommitted changes are not used. A local directory that is not a git repository can be used to create a project, but that project cannot be synced.

  - Path: `/path/to/local/template`
  - Simplified syntax: `gh:owner/repo`
  - HTTPS URL: `https://github.com/owner/repo.git`
  - SSH URL: `git@github.com:owner/repo.git`

- `<target-directory>`:
  The directory where the project will be created (defaults to the current directory).

You are prompted for each template input. To set inputs without a prompt, pass `--input name=value` (repeat it for more inputs). Add `--quiet` to accept the default for every input you did not set:

```bash
sygkro project create --template <template-ref> --input name="My App" --input slug=my-app --quiet
```

Use `--git-ref` to create the project from a branch, tag or commit of the template. A project created from a tag or a commit stays pinned to it; pass `--git-ref` to `project sync` to move it.

#### Linking an Existing Project to a Template

To link an existing project directory to a template:

```bash
sygkro project link --template <template-ref> --target <project-directory>
```

Similar to project creation, `<template-ref>` can be a local path or remote Git repository reference. `<project-directory>` is the path to the existing project you want to link. This command will create a `.sygkro.sync.yaml` file in the project directory to track the template source and inputs used. Once linked, you can use the `sygkro project diff` to view differences and the `sygkro project sync` command to synchronize the project with the template.

#### Viewing Differences

To see what the template has changed since your project was last synced with it:

```bash
sygkro project diff
```

This command:

1. Loads the sync metadata from `.sygkro.sync.yaml`.
2. Fetches the template and renders it twice with your stored inputs: at the version your project was last synced with, and at the latest version of the ref it tracks.
3. Prints a unified diff between the two.

Only the template's changes are shown, not your own edits, and nothing in your project is changed. Use `--git-ref` to compare against another branch, tag or commit.

#### Syncing Projects with Template Changes

To update your project with changes from the template:

```bash
sygkro project sync
```

This command:

1. Loads the sync metadata from `.sygkro.sync.yaml`.
2. Fetches the template and renders it at the version your project was last synced with (the base) and at the latest version of the ref it tracks.
3. Merges each file three ways: the base, your project's file and the template's new file. Your edits are kept wherever the template did not change the same lines.
4. Updates `.sygkro.sync.yaml` with the new template commit SHA.

What sync does with each file:

- **Changed only in the template:** your file is updated.
- **Changed only in your project:** your file is left alone.
- **Changed in both, in different places:** the changes are merged.
- **Changed in both, in the same place:** the file is left with conflict markers around that place, and sync exits with an error naming the file:

  ```text
  <<<<<<< project
  your lines
  ||||||| base
  the lines as they were at the last sync
  =======
  the template's lines
  >>>>>>> template
  ```

  Edit the file to resolve the conflict, as you would after a `git merge`. The new template version is already recorded, so resolving the markers completes the sync. Sync will not run again while a file still holds these markers.
- **A binary file changed in both:** reported as a conflict, and your version is kept.
- **New in the template:** added to your project, with its file mode.
- **Deleted in the template:** reported, and kept in your project.

If the template has gained an input since your project was created, sync gives it the template's default, records it in `.sygkro.sync.yaml` and tells you. Use `--git-ref` to sync to another branch, tag or commit, and `--config` to sync a project other than the one in the current directory.

### Configuration Files

- Template Configuration:
  Stored as `sygkro.template.yaml` in a template directory. Defines the template's inputs with their defaults, and options:

  ```yaml
  name: my-template
  templating:
    inputs:
      name: My App
      slug: my-app
  options:
    skip_render:
      - "**/*.png"
      - ".github/workflows/**"
  ```

  Every input a template file uses must be defined here; an undefined input is an error. Files matching a `skip_render` pattern are copied as they are, which is what you want for files whose own syntax uses `{{ }}`, such as GitHub Actions workflows. Patterns are matched against the path inside the template's `{{ .slug }}` directory; `*` matches within one path segment and `**` matches any number of segments.

- Sync Metadata:
  Generated projects include a `.sygkro.sync.yaml` file that stores:
  - Source: The original template reference and tracking commit SHA.
  - Inputs: The values used when generating the project.
  - Options: Additional options affecting diff/sync behavior.

### Git & Diff Integration

sygkro leverages Git to:

- Clone template repositories:
  Supports SSH and HTTPS URLs, as well as a simplified gh: syntax.

- Version Tracking:
  Uses the HEAD commit SHA from the cloned template as the template version in the sync metadata.

- Computing Diffs:
  Re-renders the template into a temporary “ideal” state and computes a unified diff between that state and your current project directory.

### Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines on contributing to sygkro.

### License

This project is licensed under the MIT License. See [LICENSE.md](LICENSE.md) for details.
