---
layout: default
title: 📝 List
nav_order: 4
parent: 🖥️ Commands
grand_parent: 🧭 Usage
---

# List command

List recent releases for a target, or show metadata for packages recorded in
the installed package store.

```text
xget list [TARGET] [flags]
```

Without `--installed`, provide a repository or other target to list its
available releases. The target can be prefixed with a source profile name
(`PROFILE:owner/repo`) or paired with `--provider` to list releases from GitLab,
Gitea, or Forgejo as well as GitHub. With `--installed`, the command lists tracked packages;
combine it with `--check` to look up their latest versions.

## Flags

| Flag | Description |
| --- | --- |
| `--check` | Check installed packages for updates. |
| `-c, --config FILE` | Use the specified configuration file. |
| `-h, --help` | Show list help. |
| `--installed` | Show installed package metadata. |
| `--no-color` | Disable colored output. |
| `--parallel N`, `--batch N` | With `--installed --check`, check up to `N` packages at once. Defaults to `global.parallel`, otherwise `1`. |
| `--pre-release` | Include prereleases when listing available releases. |
| `--provider PROFILE` | Release source profile to use. Defaults to `github`. |
| `--non-interactive` | Fail instead of prompting when input is required. Implied when stdin is not a terminal. |

## Examples

```bash
# List recent releases for a repository.
xget list camalot/xget

# List all tracked installations.
xget list --installed

# Check tracked packages for newer releases.
xget list --installed --check --no-color

# Check three packages at a time.
xget list --installed --check --parallel 3

# List a repository's releases including prereleases.
xget list camalot/xget --pre-release

# List releases from a GitLab project, including nested namespaces.
xget list gitlab:gitlab-org/cli

# List releases from a Gitea/Forgejo source profile.
xget list bit13:camalot/workflow-test
xget list camalot/workflow-test --provider bit13
```