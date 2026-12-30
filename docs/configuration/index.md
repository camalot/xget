---
title: ⚙️ Configuration
nav_order: 3
layout: default
has_children: true
---

<!-- markdownlint-disable-next-line MD025 MD022 -->
# The `config` Command
{: .no_toc }

`xget config` reads and writes configuration values from the command line, in the
same spirit as `git config`.

<!-- markdownlint-disable-next-line MD025 MD022 -->
## Table of contents
{: .no_toc .text-delta }

1. TOC
{:toc}

---

xget supports a variety of configuration options to customize its behavior. You can configure xget using a configuration file, command-line arguments, or environment variables.

For backwards compatibility with eget, xget supports both `TOML` and `YAML` configuration files. The same options are available in either format and can be layered by CLI flags, per-repository settings, and global settings.

For information on where xget looks for configuration files, see the [Configuration Loading and Precedence](loading-and-precedence) page.

## Example configuration

### TOML

```toml
[global]
  quiet = false
  show_hash = false
  upgrade_only = true
  source = "github"
  ignore = ["~\\.sbom\\.json$"]
  target = "./test"

["zyedidia/micro"]
  upgrade_only = false
  show_hash = true
  asset_filters = ["static", ".tar.gz"]
  ignore = ["not:arm64"]
  target = "~/.local/bin/micro"
```

### YAML

```yaml
global:
  quiet: false
  show_hash: false
  upgrade_only: true
  source: GitHub
  ignore:
    - "~\\.sbom\\.json$"
  target: "./test"

"zyedidia/micro":
  upgrade_only: false
  show_hash: true
  asset_filters:
    - "static"
    - ".tar.gz"
  ignore:
    - "not:arm64"
  target: "~/.local/bin/micro"
```

With the configuration above, the following command downloads the latest release of `micro`:

```bash
xget zyedidia/micro
```

Without the config, you would typically need a command like:

```bash
export XGET_GITHUB_TOKEN=ghp_1234567890 && \
xget zyedidia/micro --to ~/.local/bin/micro --sha256 --asset static --asset .tar.gz
```

## Available settings - global section

> [!IMPORTANT]
> `github_token` is supported for backwards compatibility with `eget`, but storing a plaintext token in a config file is not recommended. Prefer source-profile `token_env` values or an `@/path/to/token` file reference. File references do not produce a warning. Suppress plaintext-token warnings globally with `global.disable_token_warning = true` or per profile with `sources.PROFILE.disable_token_warning = true`.

| Setting | Related Flag | Description | Default |
| --- | --- | --- | --- |
| `github_token` | N/A | GitHub API token or `@` token-file reference to use for requests | `""` |
| `disable_token_warning` | N/A | Disable warnings for plaintext tokens stored anywhere in the config. | `false` |
| `config_merge` | N/A | Merge lower-priority files when this is the highest-priority config; see [loading and precedence](loading-and-precedence). | `true` |
| `xget_update_check` | N/A | Check for a newer xget release (at most once per day, and on `xget upgrade` / `xget list --installed --check`) and print a notice when one is available. Does not affect `xget self-update`. | `true` |
| `parallel` | `--parallel` / `--batch` | How many packages `xget upgrade` and `xget list --installed --check` process at once. Global section only. See [parallel checks and upgrades](../usage/upgrade#parallel-checks-and-upgrades). | `1` |
| `all` | `--all` | Whether to extract all candidate files. | `false` |
| `asset_filters` | `--asset` | Array of asset matchers. | `[]` |
| `clobber_global.ignore` | `--clobber_global.ignore` | Replace inherited ignore values; set to `false` to merge. | `true` |
| `clobber_global.asset_filters` | `--clobber_global.asset_filters` | Replace inherited asset filters; set to `false` to merge. | `true` |
| `download_only` | `--download-only` | Stop after downloading the asset without extraction. | `false` |
| `download_source` | `--source` | Download the source code for the repo instead of a release. | `false` |
| `file` | `--file` | Glob to select files for extraction. | `*` |
| `ignore` | `--ignore` | Asset matchers to exclude. | `[]` |
| `pre_release` | `--pre-release` | Include pre-releases when fetching the latest version. | `false` |
| `quiet` | `--quiet` | Print only essential output. | `false` |
| `show_hash` | `--sha256` | Show the SHA-256 hash of the downloaded asset. | `false` |
| `source` | `--provider` | Named release source profile to use. | `github` |
| `system` | `--system` | Target system to download for. | `all` |
| `target` | `--to` | Directory to move downloaded files to after extraction. | `.` |
| `upgrade_only` | `--upgrade-only` | Only download if the release is newer than the current installed version. | `false` |
| `disable_ssl` | `--disable-ssl` | Disable SSL certificate verification for downloads. | `false` |

## Available settings - repository sections

| Setting | Related Flag | Description | Default |
| --- | --- | --- | --- |
| `all` | `--all` | Extract all candidate files. | `false` |
| `asset_filters` | `--asset` | Array of asset matchers. | `[]` |
| `binary` | `--binary` / `--name` | Output file name for a single extracted file; the extension is kept. | `""` |
| `clobber_global.ignore` | `--clobber_global.ignore` | Replace inherited ignore values; set to `false` to merge. | global value, otherwise `true` |
| `clobber_global.asset_filters` | `--clobber_global.asset_filters` | Replace inherited asset filters; set to `false` to merge. | global value, otherwise `true` |
| `download_only` | `--download-only` | Stop after downloading the asset without extraction. | `false` |
| `download_source` | `--source` | Download the source code for the repo instead of a release. | `false` |
| `file` | `--file` | Glob to select files for extraction. | `*` |
| `ignore` | `--ignore` | Array of asset matchers to exclude. | `[]` |
| `pre_release` | `--pre-release` | Include pre-releases when fetching the latest version. | global value |
| `quiet` | `--quiet` | Print only essential output. | `false` |
| `show_hash` | `--sha256` | Show the SHA-256 hash of the downloaded asset. | `false` |
| `source` | `--provider` | Named release source profile to use. | global value |
| `system` | `--system` | Target system to download for. | `all` |
| `target` | `--to` | Directory to move downloaded files to after extraction. | `.` |
| `upgrade_only` | `--upgrade-only` | Only download if the release is newer than the current installed version. | `false` |
| `verify_sha256` | `--verify-sha256` / `--verify` | Verify the asset hash against a provided hash. | `""` |
| `disable_ssl` | `--disable-ssl` | Disable SSL certificate verification for downloads. | `false` |

The `file`, `asset_filters`, and `binary` settings support
`{% raw %}{{.OS}}{% endraw %}` and `{% raw %}{{.Arch}}{% endraw %}`, just like
`--file`, `--asset`, and `--binary` / `--name`. Configured `ignore` lists also
support these variables. Values use the effective target `system`, falling back
to the runtime OS and Go architecture when unset or `all`. See
[template variables](../usage/asset-filtering#template-variables).

## Repository and global precedence

The precedence order is:

1. CLI flags.
2. Repository section values (`"owner/repo"`).
3. Global section values (`global`).
4. Built-in defaults.

This means the same config file can set a default target for all repositories and then override it for a single repo in a more specific section.

### Merging arrays with clobber_global

The array settings `ignore` and `asset_filters` each have a boolean
`clobber_global` control. Both default to `true`, preserving the existing
behavior: a supplied array replaces the inherited array. Strings and other
primitive settings always replace inherited values.

Set a control to `false` to merge that array across global settings, repository
settings, and CLI flags. Higher-priority entries come first (CLI, repository,
global), and duplicate entries are included only once. The controls themselves
follow normal precedence: CLI overrides repository, repository overrides global,
and an omitted control defaults to `true`.

```yaml
global:
  ignore:
    - .sbom.json
  asset_filters:
    - .zip
  clobber_global:
    ignore: false
    asset_filters: false

foo/bar:
  ignore:
    - musl
  clobber_global:
    asset_filters: true
```

Here `foo/bar` uses `ignore: [musl, .sbom.json]`. Running
`xget install foo/bar --ignore debug` uses `[debug, musl, .sbom.json]`.
To replace all inherited ignores for just that invocation:

```bash
xget install foo/bar --ignore debug --clobber_global.ignore=true
```

Without configuration controls, merging can be enabled for one invocation:

```bash
xget install foo/bar --ignore musl --clobber_global.ignore=false
xget install foo/bar --asset static --clobber_global.asset_filters=false
```

TOML uses nested tables:

```toml
[global]
ignore = [".sbom.json"]

[global.clobber_global]
ignore = false
asset_filters = false

["foo/bar"]
ignore = ["musl"]

["foo/bar".clobber_global]
asset_filters = true
```

With merging enabled, an explicitly empty array retains inherited values. To
clear an inherited array, use an empty repository array and set its control to
`true`. An omitted array still inherits the global value in either mode.
These controls apply to global/repository/CLI inheritance, not to merging the
same section across config files; that is governed by `config_merge`.
Source-profile `token_env` arrays have no global counterpart and are unaffected.

## Source profiles

The built-in `github` and `gitlab` profiles work without configuration. Named
profiles allow separate accounts, tokens, and self-hosted domains, and are required
for Gitea and Forgejo servers. Profiles can be managed with
[`xget sources`](../usage/commands/sources) or edited by hand:

```toml
[sources.work]
type = "github"
host = "github.example.com"
api_url = "https://github.example.com/api/v3"
token_env = ["WORK_GITHUB_TOKEN"]
disable_token_warning = false
```

Available keys are `type` (`github`, `gitlab`, or `gitea`), `host`, `api_url`, `token_env`, `token`, and
`disable_token_warning`. Token environment variables are checked in order,
followed by `token`; GitHub profiles then fall back to legacy
`global.github_token`. Both token settings can use `@/path/to/file` to read the
file contents as the token; file references do not produce a warning. Stored
plaintext tokens produce a warning unless `disable_token_warning = true` is set
globally or in that profile.

Select profiles with `--provider`, repository `source`, or global `source`, in
that order. GitLab supports nested project paths such as
`group/subgroup/project`. Normal installs use GitLab release asset links;
`--source` downloads a source archive and keeps its existing meaning.

### Gitea and Forgejo

[Gitea](https://about.gitea.com) and [Forgejo](https://forgejo.org) (a Gitea fork)
share the same release API, so both use `type = "gitea"` (`forgejo` is accepted as an
alias). Unlike GitHub and GitLab there is no public default host, so `host` or
`api_url` is required. When only `host` is set, the API URL defaults to
`https://HOST/api/v1`.

```toml
[sources.bit13]
type = "gitea"
host = "git.bit13.com"
token = "@~/.config/xget/.bit13"
```

The equivalent YAML form:

```yaml
sources:
  bit13:
    type: gitea
    host: git.bit13.com
    token: '@~/.config/xget/.bit13'
```

Set `api_url` explicitly if the server is hosted under a sub-path, for example
`api_url = "https://example.com/gitea/api/v1"`.

Gitea and Forgejo profiles have **no default token environment variables**. Each
instance runs on its own domain and a token for one instance is not valid on
another, so a shared variable such as `GITEA_TOKEN` is deliberately not read. Give
each profile its own credentials with `token` (a literal value or `@/path/to/file`)
and/or `token_env` (the name of an environment variable of your choosing):

```toml
[sources.bit13]
type = "gitea"
host = "git.bit13.com"
token_env = ["BIT13_TOKEN"]
```

The token is sent as `Authorization: token ...` and only to the profile's own
host, never to other hosts reached through redirects. Tokens are optional for
public repositories. Gitea repositories are `owner/repo` (no nested
namespaces). `--pre-release` includes releases flagged as pre-releases; draft
releases are always skipped. `--source` downloads the tag's `.tar.gz` archive.

```bash
xget sources validate bit13
xget install bit13:camalot/workflow-test
xget install camalot/workflow-test --provider bit13 --tag v1.0.0
```

### Shorthand

As a shorthand, prefix the repository with a profile name:

```bash
xget install gitlab:gitlab-org/cli
```

This is equivalent to `xget install gitlab-org/cli --provider gitlab`. Installed
metadata records `gitlab-org/cli` as the package and `gitlab` as its source.
Combining the shorthand with a different `--provider` value is an error.

```toml
[global]
target = "~/bin"

["zyedidia/micro"]
target = "~/.local/bin"
```

The equivalent YAML form is:

```yaml
global:
  target: "~/bin"

"zyedidia/micro":
  target: "~/.local/bin"
```

For the file lookup order and environment-variable behavior, see [Configuration Loading and Precedence](loading-and-precedence).
