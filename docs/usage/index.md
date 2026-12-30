---
title: 🧭 Usage
nav_order: 2
layout: default
---

<!-- markdownlint-disable MD022 MD025 -->
# xget Usage
{: .no_toc }

`xget` downloads and extracts pre-built binaries from GitHub or GitLab releases. The target can be:

- a GitHub or GitLab repository such as `owner/repo` (GitLab also supports nested namespaces such as `group/subgroup/project`),
- a direct URL to a release asset, or
- a local file to extract from.

If a GitHub or GitLab repository is provided, xget will search the latest release for assets that look like a binary for your system. Append `@TAG` to select a release directly, such as `eza-community/eza@v0.23.5`; this is equivalent to `--tag TAG`. If a direct URL is provided, xget skips detection and downloads the file directly. If a local file is provided, xget extracts its contents without any network call.

Use `@latest` or `--tag latest` to explicitly select the latest stable release. With `--pre-release`, `latest` selects the newest release regardless of whether it is stable or a prerelease.

Use `xget list owner/repo` to show up to ten recent releases with their name, tag, and publication date. Add `--pre-release` to include prereleases. Use `PROFILE:owner/repo` or `--provider PROFILE` to list releases from GitLab, Gitea, or Forgejo, for example `xget list bit13:camalot/workflow-test`. `xget list --installed` shows stored package metadata without making update requests; add `--check` to refresh the latest versions first.

Rows with a newer available version are yellow in `xget list --installed --check` and `xget upgrade`. Pass `--no-color` to either command for plain output. Both also accept `--parallel N` (alias `--batch N`) to work on several packages at once; see [parallel checks and upgrades](upgrade#parallel-checks-and-upgrades).

## Examples

```bash
xget install eza-community/eza --tag v0.23.5 --to ~/.local/bin --asset .zip --ignore .sbom.json
xget zyedidia/micro --tag nightly
xget slavaGanzin/await@2.1.0
xget eza-community/eza --tag v0.23.5
xget eza-community/eza@latest --pre-release
xget jgm/pandoc --to /usr/local/bin
xget junegunn/fzf
xget neovim/neovim
xget ogham/exa --asset ^musl
xget tacocontent/ironstate --asset '~\.zip$' --ignore '~\.zip\.sbom\.json$'
xget tacocontent/ironstate --asset 're:\.zip$' --ignore 'not:re:\.zip\.sbom\.json$'
xget --system darwin/amd64 sharkdp/fd
xget BurntSushi/ripgrep
xget -f xget.1 camalot/xget
xget zachjs/sv2v
xget https://go.dev/dl/go1.17.5.linux-amd64.tar.gz --file go --to ~/go1.17.5
xget --all --file '*' ActivityWatch/activitywatch
xget list camalot/xget
xget list --installed
xget list --installed --check
xget list camalot/xget --installed
xget upgrade
xget upgrade camalot/xget
xget upgrade --all
xget upgrade jgm/pandoc --to ~/.local/bin
xget upgrade jgm/pandoc@3.10
xget uninstall jgm/pandoc --from ~/.local/bin
xget uninstall jgm/pandoc --all
```

For 32-bit ARM assets, `--system linux/armv7` and `--system linux/armv6`
select a specific ARM level; `linux/arm` matches generic 32-bit ARM assets.
Default detection on an ARM build uses its `GOARM` level, including during
self-update. xget itself currently publishes ARMv7 builds, not ARMv6 builds.

## Basic command syntax

Use `xget install TARGET` to install a package. The original `xget TARGET`
form remains supported and runs the same installation command for backwards
compatibility.

```text
Download pre-built binaries from GitHub, GitLab, or Gitea/Forgejo releases

Usage:
  xget [TARGET] [flags]
  xget install TARGET [flags]
  xget [command]

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  config      Get, set, and edit xget configuration values
  help        Help about any command
  install     Download and install a pre-built binary from GitHub, GitLab, or Gitea/Forgejo releases
  list        List available or installed packages
  rate        Show GitHub API rate limiting information
  sources     Manage release source profiles (GitHub, GitLab, Gitea/Forgejo)
  uninstall   Remove an installed package
  upgrade     List and apply available upgrades for installed packages
  version     Print the xget version

Flags:
      --all                      extract all candidate files
  -a, --asset strings            filter assets by matcher; regex prefixes: ~, =~, re:, negative prefixes: ^ or not:, escapes: ~~ and ^^, explicit literal: text: (for example ^musl, not:~.*\.sbom\.json$, text:~literal); quote patterns starting with ~ so your shell doesn't expand it to a home directory path
      --binary string            rename a single extracted file to this name, keeping its extension (ignored when multiple files are extracted)
      --clobber_global.asset_filters   replace inherited asset_filters values instead of merging (default true)
      --clobber_global.ignore          replace inherited ignore values instead of merging (default true)
  -c, --config string            path to the config file to use
  -k, --disable-ssl              disable SSL verification for download requests
  -D, --download-all             download all projects defined in the config file
  -d, --download-only            stop after downloading the asset (no extraction)
  -f, --file string              glob to select files for extraction
  -h, --help                     help for xget
      --ignore strings           exclude assets by matcher; regex prefixes: ~, =~, re:, negative prefixes: ^ or not: (inverts ignore), escapes: ~~ and ^^, explicit literal: text:; can be specified multiple times; quote patterns starting with ~ so your shell doesn't expand it to a home directory path
      --non-interactive          fail instead of prompting when user input is required (implied when stdin is not a terminal)
      --pre-release              include pre-releases when fetching the latest version
      --name string              alias for --binary
      --provider string          release source profile to use (default github)
  -q, --quiet                    only print essential output
      --rate                     show GitHub API rate limiting information
      --from string              install location to remove the package from, or the directory to remove an untracked target from
    -r, --remove                   uninstall the target package
      --sha256                   show the SHA-256 hash of the downloaded asset
      --source                   download the source code for the target repo instead of a release
  -s, --system string            target system to download for (use all for all choices)
  -t, --tag string               tagged release to use instead of latest
      --to string                move to given location after extracting
      --untracked                do not record this install in the installed package store (existing entries are left untouched)
      --upgrade-only             only download if release is more recent than current version
      --verify string[="auto"]   verify the downloaded asset checksum; pass a hash or use --verify with no value to use GitHub's published SHA256 when available
      --verify-sha256 string     verify the downloaded asset checksum against the one provided
  -v, --version                  version for xget

Use "xget [command] --help" for more information about a command.
```

Array flags replace inherited values by default. Use
`--clobber_global.ignore=false` to merge `--ignore` with repository and global
ignores, or `--clobber_global.asset_filters=false` to merge `--asset` with
configured asset filters. See [configuration array merging](../configuration/index#merging-arrays-with-clobber_global).

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Success. |
| `1` | General error. |
| `16` | An interactive action was required while running with `--non-interactive`. |

## Extract behavior

When installing an executable, xget will place it in the current directory by default. If the environment variable `XGET_BIN` is non-empty, xget will place the executable there instead.

Leading `~` is expanded in output paths, including `XGET_BIN`, the compatible
`EGET_BIN` variable, and output paths restored from installed metadata during upgrades.

When a single file is extracted, `--binary NAME` (or `--name NAME`) sets its output file name. The original extension, if any, is kept, so `--binary fx` turns `fx_windows_amd64.exe` into `fx.exe`. The flag is ignored when multiple files are extracted (for example with `--all`) or when `--to` names a file rather than a directory.

```bash
xget install antonmedv/fx --binary fx --to ~/.local/bin
```

`--file`, `--asset`, and `--binary` (including `--name`) accept
`{% raw %}{{.OS}}{% endraw %}` and `{% raw %}{{.Arch}}{% endraw %}` templates.
They use the effective `--system` / configured `system`, or the runtime OS and
architecture when unset or `all`. For example:

{% raw %}

```shell
xget install gerardog/gsudo --file="{{.Arch}}/*.exe"
```

{% endraw %}

Add `--all` to extract every matching file without prompting when several files
match. See [template variables](asset-filtering#template-variables) for details.

Directories may also be specified as files to extract. When that happens, xget extracts everything inside the directory. For example:

```bash
xget https://go.dev/dl/go1.17.5.linux-amd64.tar.gz --file go --to ~/go1.17.5
```

If xget downloads an asset called `xxx`, and there is also a matching checksum asset such as `xxx.sha256` or `xxx.sha256sum`, xget will automatically verify the hash before extracting it.

## Installed package tracking

Successful installs are recorded in `~/.config/xget/.xget.installed.yml`. Records include source type, repo or URL, install location, install and refresh timestamps, selected asset, download URL, extracted files, effective options, SHA-256, and installed/current tag when release metadata is available. Records are keyed as `<source>:<repo-or-url>`, such as `github:nektos/act`.

Pass `--untracked` to keep a single install out of the store, for example `xget install jgm/pandoc --untracked`. Nothing is written for that run, and any record that already exists for the target is left untouched, so a previously tracked install remains visible to `xget list --installed`, `xget upgrade`, and `xget uninstall`.

### Installing to more than one location

Installing the same package to a different directory adds a second record rather than replacing the first, so each location is tracked, listed, and upgraded on its own:

```bash
xget install jgm/pandoc --to ~/.local/bin
xget install jgm/pandoc --to /mnt/test/bin
```

```text
PACKAGE            TAG/VERSION  LATEST  LOCATION       INSTALLED/UPDATED
---------------------------------------------------------------------------
github:jgm/pandoc  3.11         3.11    /mnt/test/bin  2026-09-05
github:jgm/pandoc  3.11         3.11    ~/.local/bin   2026-09-05
```

Reinstalling to a location that is already tracked updates that record in place. `xget upgrade --to <path>` and `xget uninstall --from <path>` narrow those commands to a single copy.

Use `xget list TARGET` to list assets that can be installed for a target. Use `xget list --installed` to show all installed records, or `xget list TARGET --installed` to show one installed package.

Use `xget uninstall TARGET` or `xget remove TARGET` to remove a tracked package's extracted files and record. The backwards-compatible `xget TARGET --remove` form does the same. When a package is tracked in more than one location, select one with `--from <path>` or remove every copy with `--all`. When no installed record matches, xget removes the target basename from `$XGET_BIN`, the current directory, or a directory selected with `--from`.

## GitHub rate limits

GitHub limits unauthenticated API requests to 60 per hour. Use `xget rate` or the backwards-compatible `xget --rate` to inspect the active limit. When no token is configured, xget writes setup guidance to stderr; it does the same after GitHub responds with a rate-limit status.

To make more requests, set a personal access token in `GITHUB_TOKEN`, `EGET_GITHUB_TOKEN`, or `XGET_GITHUB_TOKEN`; `XGET_GITHUB_TOKEN` takes precedence. xget loads environment files from the current directory in this order: `.secrets`, alphabetically sorted `*.secrets`, `.env`, then alphabetically sorted `*.env`. Earlier files win, and values already set by the shell always take precedence.

Use `--provider gitlab` for GitLab projects, including nested namespaces such as
`group/subgroup/project`. `--provider` also accepts named profiles from the
configuration file. The existing `--source` flag still downloads a repository
source archive instead of release assets.

`xget install gitlab:gitlab-org/cli` is shorthand for
`xget install gitlab-org/cli --provider gitlab`. The shorthand accepts any named
source profile. A conflicting explicit `--provider` value is rejected.

### Gitea and Forgejo

Self-hosted [Gitea](https://about.gitea.com) and [Forgejo](https://forgejo.org)
servers are supported through a `gitea` source profile. There is no default host, so
define one first:

```bash
xget sources add --name bit13 --type gitea --host git.bit13.com --token '@~/.config/xget/.bit13'
xget sources validate bit13
xget install bit13:camalot/workflow-test
xget install bit13:camalot/workflow-test@v1.0.0
```

The token is optional for public repositories. Gitea repositories are always
`owner/repo`. See [`xget sources`](commands/sources) and
[Source profiles](../configuration#source-profiles).

You can also provide the token value by reading it from a file via `@/path/to/file`.

For more details, see the [Configuration](../configuration) section and the [FAQ](faq) page.
