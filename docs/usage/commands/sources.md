---
layout: default
title: 🔌 Sources
nav_order: 9
parent: 🖥️ Commands
grand_parent: 🧭 Usage
---

# Sources command

Manage the named [source profiles](../../configuration#source-profiles) stored in
your xget config file. A source profile tells xget where to find releases: GitHub,
GitLab, or a self-hosted **Gitea** or **Forgejo** server.

```text
xget sources [list|add|update|remove|validate]
```

Profiles are written to the config file resolved by the normal search order (or the
file given with `--config`). If no config file exists, one is created at
`$XDG_CONFIG_HOME/xget/.xget.yml` (or `~/.config/xget/.xget.yml`).

## Subcommands

| Subcommand | Description |
| --- | --- |
| `xget sources list` | List the built-in and configured profiles, with type, host, API URL, and token status. |
| `xget sources add [NAME]` | Add a profile. Missing values are prompted for when interactive. |
| `xget sources update NAME` | Change fields of an existing profile. Only the flags you pass are changed. |
| `xget sources remove NAME` | Remove a profile from the config file. Alias: `rm`. |
| `xget sources validate [NAME...]` | Request each profile's API endpoint and report whether it is reachable. With no names, every configured profile is checked. |

## Flags for `add` and `update`

| Flag | Description |
| --- | --- |
| `--name NAME` | Profile name. Can also be given as the positional argument. |
| `--type TYPE` | Provider type: `github`, `gitlab`, or `gitea` (`forgejo` is accepted as an alias for `gitea`). Required for `add`. |
| `--host HOST` | Repository host, for example `git.example.com`. A full `https://` URL is accepted and reduced to the host. Required for `gitea` unless `--api-url` is given. |
| `--api-url URL` | API base URL. Optional; derived from `--host` when omitted. When prompted, it is pre-filled with the default (press Enter to accept): `https://HOST/api/v1` for Gitea/Forgejo, `/api/v4` for GitLab, `/api/v3` for GitHub. |
| `--token TOKEN` | Token, or `@/path/to/file` to read it from a file. A file reference is preferred over storing a plaintext token. |
| `--token-env VAR` | Name of an environment variable to read the token from. Repeatable; checked in order. On `update` it replaces the existing list. |
| `--force` | (`add` only) Replace the profile if it already exists. |
| `-c, --config FILE` | Use the specified configuration file. |
| `--non-interactive` | Fail instead of prompting. Implied when stdin is not a terminal. In this mode `add` requires `--name`, `--type`, and, for Gitea, `--host` or `--api-url`. |

## Examples

```bash
# Add a Gitea (or Forgejo) server, reading the token from a file.
xget sources add --name bit13 --type gitea --host git.bit13.com --token '@~/.config/xget/.bit13'

# Answer prompts for name, type, host, and token instead.
xget sources add

# Check that the server can be reached.
xget sources validate bit13

# Install from it.
xget install bit13:camalot/workflow-test

# Rotate the token file, then list the result.
xget sources update bit13 --token '@~/.config/xget/.bit13-new'
xget sources list

# Remove the profile.
xget sources remove bit13
```

Gitea and Forgejo profiles do not read any default token environment variable
(such as `GITEA_TOKEN`): a token is only valid for the instance that issued it, so
each profile must name its own `--token`, `@file`, or `--token-env`.

`xget sources list` never prints token values. The TOKEN column shows `file` for an
`@path` reference, `config` for a token stored in the config file, `env` when one of the
profile's token environment variables is set, or `none`.

`xget sources validate` exits with status `1` if any profile cannot be reached, so it
can be used in scripts.
