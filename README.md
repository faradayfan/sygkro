# sygkro

> This project is in early development. Until 1.0, commands and file formats can change between minor versions.

**sygkro** is a project templating and synchronization tool written in Go, inspired by [Cookiecutter](https://github.com/cookiecutter/cookiecutter) and [Cruft](https://github.com/cruft/cruft). It creates projects from templates and keeps them in sync as the template changes, merging template updates with your own edits.

- [Features](#features)
- [Installation](#installation)
- [Usage](#usage)
- [Writing a template](#writing-a-template)
- [The sync file](#the-sync-file)
- [Contributing](#contributing)
- [Security](#security)
- [License](#license)

## Features

- **Create projects from templates.** A template is a git repository, local or remote, with inputs you fill in when you create a project.
- **Keep projects in sync.** When the template changes, `sygkro project sync` merges the changes into your project three ways, so your own edits are kept.
- **See what changed first.** `sygkro project diff` shows what the template changed since your last sync.
- **Adopt a template later.** `sygkro project link` connects an existing project to a template.

## Installation

sygkro needs [Git](https://git-scm.com/) on your `PATH`, configured for the template repositories you use (SSH or HTTPS).

### Download a release

Each [release](https://github.com/faradayfan/sygkro/releases) has binaries for Linux (amd64, arm64), macOS (amd64, arm64) and Windows (amd64), and a `checksums.txt`. For example, on Linux amd64:

```bash
curl -LO https://github.com/faradayfan/sygkro/releases/latest/download/sygkro_linux_amd64
curl -LO https://github.com/faradayfan/sygkro/releases/latest/download/checksums.txt
sha256sum --check --ignore-missing checksums.txt
install -m 0755 sygkro_linux_amd64 /usr/local/bin/sygkro
```

Release binaries carry signed build provenance. With the [GitHub CLI](https://cli.github.com/) you can check that a binary was built by this repository's release workflow:

```bash
gh attestation verify sygkro_linux_amd64 --repo faradayfan/sygkro
```

### Install with Go

With [Go](https://go.dev/) 1.27 or later:

```bash
go install github.com/faradayfan/sygkro@latest
```

### Build from source

```bash
git clone https://github.com/faradayfan/sygkro.git
cd sygkro
go build -o sygkro .
```

## Usage

```text
sygkro template new <name>     Create a new template
sygkro project create          Create a project from a template
sygkro project link            Link an existing project to a template
sygkro project diff            Show what the template changed since the last sync
sygkro project sync            Merge the template's changes into the project
sygkro version                 Print the version
```

Run any command with `--help` for its flags.

### Creating a New Project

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

If the repository holds several templates, each in its own directory, name the one to use with `--directory`:

```bash
sygkro project create --template gh:owner/templates --directory aws-bootstrap
```

The directory is recorded in the project, so `project diff` and `project sync` keep using it. `project link` takes the same flag.

Use `--git-ref` to create the project from a branch, tag or commit of the template. To follow the template's released versions instead of a branch, see [Following template versions](#following-template-versions). A project created from a tag or a commit stays pinned to it; pass `--git-ref` to `project sync` to move it.

### Linking an Existing Project to a Template

To link an existing project directory to a template:

```bash
sygkro project link --template <template-ref> --target <project-directory>
```

Similar to project creation, `<template-ref>` can be a local path or remote Git repository reference. `<project-directory>` is the path to the existing project you want to link. This command will create a `.sygkro.sync.yaml` file in the project directory to track the template source and inputs used. Once linked, you can use the `sygkro project diff` to view differences and the `sygkro project sync` command to synchronize the project with the template.

### Viewing Differences

To see what the template has changed since your project was last synced with it:

```bash
sygkro project diff
```

This command:

1. Loads the sync metadata from `.sygkro.sync.yaml`.
2. Fetches the template and renders it twice with your stored inputs: at the version your project was last synced with, and at the latest version of the ref it tracks.
3. Prints a unified diff between the two.

Only the template's changes are shown, not your own edits, and nothing in your project is changed. Use `--git-ref` to compare against another branch, tag or commit.

### Syncing Projects with Template Changes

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
- **A binary file changed in both:** reported as a conflict. Your version is kept, and the template's version is written next to it as `<file>.sygkro-template`. Keep the one you want under the original name and delete the `.sygkro-template` file. Sync will not run again while that file exists.
- **New in the template:** added to your project, with its file mode.
- **Deleted in the template:** reported, and kept in your project.

If the template has gained an input since your project was created, sync gives it the template's default, records it in `.sygkro.sync.yaml` and tells you. Use `--git-ref` to sync to another branch, tag or commit, and `--config` to sync a project other than the one in the current directory.

To change the value of an input after the project was created, pass it to sync:

```bash
sygkro project sync --input name="New Name"
```

Sync re-renders the template with the new value, merges the result into your project like any other template change, and records the new value in `.sygkro.sync.yaml`. Editing the value in `.sygkro.sync.yaml` by hand does not re-render anything. If the input is used in a file or directory name, the files are added under the new name and the ones under the old name are kept for you to remove.

### Following template versions

By default a project follows a branch of its template: every sync moves it to the latest commit. A project can follow the template's version tags instead, so it only moves when the template author releases a version, and only within a range you choose:

```bash
sygkro project create --template <template-ref> --version-range "^1.2"
```

`project create` and `project link` use the highest version that satisfies the range. Every later `project sync` does the same, so the project moves from 1.2.0 to 1.3.0 when that is tagged but never to 2.0.0. When a newer version exists outside the range, sync says so. To move to it, change the range:

```bash
sygkro project sync --version-range "^2"
```

Ranges use the common semantic-version syntax:

| Range | Matches |
| --- | --- |
| `^1.2` | 1.2.0 and later, below 2.0.0 |
| `~1.2` | 1.2.0 and later, below 1.3.0 |
| `>=1.0.0 <1.5.0` | exactly that span |
| `1.x` | any 1.something |
| `1.4.2` | that version only |

Pre-release versions such as `1.3.0-rc.1` are ignored unless the range names a pre-release. `project sync --git-ref <ref>` stops following versions and follows that ref instead. `project diff --version-range` previews a range without changing anything.

## Writing a template

Create a starting point with:

```bash
sygkro template new <template-name>
```

This creates a directory with this layout:

```text
<template-name>/
├── sygkro.template.yaml    the template's inputs and options
└── {{ .slug }}/            the files of the project
    └── README.md
```

Everything inside the `{{ .slug }}` directory becomes the project. File contents, file names and directory names are rendered with Go's [text/template](https://pkg.go.dev/text/template) syntax, with the inputs as values: `{{ .name }}` is replaced with the value of the `name` input.

Commit the template to a git repository before creating projects from it. Sync works from the template's commit history.

The template repository must use git's default SHA-1 object format. Repositories created with the SHA-256 object format are not supported yet.

A repository can hold one template at its root, as above, or several templates, each in its own directory with its own `sygkro.template.yaml`:

```text
templates/
├── aws-bootstrap/
│   ├── sygkro.template.yaml
│   └── {{ .slug }}/
└── web-app/
    ├── sygkro.template.yaml
    └── {{ .slug }}/
```

Projects name their template with `--directory`. All templates in a repository share its commit history, so a project's recorded template version can move forward on a sync that brings no changes, when the new commits only touched other templates.

### Releasing versions of a template

Projects can follow a template's version tags (see [Following template versions](#following-template-versions)). To release a version, tag a commit with a full semantic version: `v1.2.0` (or `1.2.0`) for a template at the root of its repository. For a template in a directory, put the directory first, as in `aws-bootstrap/v1.2.0`, so each template in the repository has its own versions. Tags that are not full versions, such as `v1` or `latest`, are ignored. Projects that follow a branch are unaffected by tags.

### sygkro.template.yaml

Defines the template's inputs with their defaults, and options:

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

### Keeping part of a file unrendered

To keep `{{ }}` in part of a file as it is, wrap that part in `no_render` markers. The markers are removed and the text between them is copied unchanged:

```text
{{/* no_render:start */}}
run: echo ${{ github.sha }}
{{/* no_render:end */}}
```

To leave a whole file unrendered, list it under `skip_render`.

## The sync file

Every project has a `.sygkro.sync.yaml`. Commit it with your project:

```yaml
source:
  template_path: git@github.com:owner/repo.git
  template_directory: aws-bootstrap   # only when the repository holds several templates
  template_name: my-template
  template_version: 3f2a9c1d...   # the template commit the project was last synced with
  template_tracking_ref: main     # the branch, tag or commit that sync follows
  template_version_range: ^1.2    # only when following versions; template_tracking_ref then holds the matched tag
inputs:
  name: My App
  slug: my-app
```

`sygkro project sync` updates `template_version`. The inputs are the values the project is rendered with; change one with `sygkro project sync --input name=value`, not by editing this file.

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Security

To report a vulnerability, see [SECURITY.md](SECURITY.md).

## License

This project is licensed under the MIT License. See [LICENSE.md](LICENSE.md) for details.
