---
title: "⬆️ Updating Packages"
nav_order: 2
layout: default
parent: 🧭 Usage
---

<!-- markdownlint-disable-next-line MD025 MD022 -->
# Updating Packages
{: .no_toc }

`xget upgrade` reports and applies newer releases for the packages recorded in
`~/.config/xget/.xget.installed.yml`.

`xget update` is an alias for `xget upgrade`. To update xget itself, run:

```shell
xget self-update
```

If xget is not tracked in the installed store (for example, it was installed
manually or with the install script), `self-update` replaces the running
executable in place and leaves it untracked.

xget checks for a newer release of itself at most once every 24 hours and prints
a notice to stderr when one is available. The time of the last check is stored
under `self_update` in `~/.config/xget/.xget.installed.yml`. `xget upgrade` and
`xget list --installed --check` always check, and do not update that timestamp.

To turn off the update check, set `xget_update_check` to `false` in the global
section of your config (default `true`):

```yaml
global:
  xget_update_check: false
```

or from the command line:

```shell
xget config set global xget_update_check=false
```

`xget self-update` still works when the check is disabled.

<!-- markdownlint-disable-next-line MD025 MD022 -->
## Table of contents
{: .no_toc .text-delta }

1. TOC
{:toc}

## Listing available updates

```bash
xget upgrade
```

Every installed package is looked up against its source, the installed metadata
store is refreshed with the newest release tag, and packages with a newer release
are listed:

Available upgrades are shown in yellow. Pass `--no-color` for plain output.

```text
Name                 Version  Available  Location      Source
-------------------------------------------------------------
bschaatsbergen/cidr  v2.2.0   v2.3.0     ~/.local/bin  GitHub

1 upgrade available.
```

Only packages with an available upgrade are listed. When there are none, xget
prints `No available upgrades.`

A package installed to several locations is listed once per location, and each
location is counted and upgraded on its own.

Legacy records that used the extracted executable as the install location are
normalized to its containing directory. Duplicate records for the same package
and location are merged when the store is loaded, keeping the newest install.

An upgrade is available when the newest release is *newer* than the installed
one. Tags are compared as semantic versions, including prerelease ordering, so
`v2.0.0-beta` → `v2.0.0` is an upgrade but `v2.0.0` → `v2.0.0-beta` is not. Tags
that are not semver-shaped fall back to a plain difference check.

Packages installed from a direct URL or a local file are skipped: there is no
release list to query, so no upgrade can be determined.

## Pinned packages

A package whose stored options include a `tag` was installed pinned to that exact
release. These are never upgraded by `--all` and are listed separately:

```text
The following packages have an upgrade available, but require explicit targeting for upgrade:
Name                 Version  Available  Location      Source
-------------------------------------------------------------
bschaatsbergen/cidr  v2.2.0   v2.3.0     ~/.local/bin  GitHub
```

Upgrading one requires naming it:

```bash
xget update bschaatsbergen/cidr
```

The package stays pinned afterward; the stored `tag` is updated to the newer
release.

## Upgrading

```bash
xget update <package>   # upgrade one package
xget update --all       # upgrade everything that is not pinned
```

`<package>` accepts the full name (`bschaatsbergen/cidr`), the store key
(`github:bschaatsbergen/cidr`), or the bare repository name (`cidr`).

If a package is already current, xget reports it and exits successfully. During
`--all`, a package that fails to upgrade is reported and the remaining packages
are still attempted; xget exits with status `1` at the end.

## Parallel checks and upgrades

By default packages are checked and upgraded one at a time. `--parallel N`, or
its alias `--batch N`, processes up to `N` at once:

```bash
xget upgrade --all --parallel 3
xget list --installed --check --batch 3
```

To make it the default, set it in the `global` config section:

```bash
xget config set global parallel=3
```

The flag overrides the config value, and any value below `1` means `1`.

With a value above `1`:

- Each package's messages are printed together when its upgrade finishes, so
  packages can finish in a different order than they started. Download progress
  bars are not shown.
- A package that needs you to choose an asset or file is set aside and upgraded
  on its own after the others, so its download runs a second time. In
  non-interactive mode it fails instead, as it does without `--parallel`.
- Packages with `disable_ssl` set, and xget itself, are upgraded one at a time.
- Requests reach the release provider faster. This does not change how many are
  made, but a provider may throttle bursts; see
  [GitHub rate limits](index#github-rate-limits).

## Packages installed to more than one location

Each install location is tracked separately, so a package installed to both
`~/.local/bin` and `/mnt/test/bin` is upgraded in both places:

```bash
xget upgrade jgm/pandoc   # upgrades every out-of-date location
xget upgrade --all        # same, for every package
```

Use `--to <path>` to act on a single tracked location:

```bash
xget upgrade jgm/pandoc --to '~/.local/bin'
```

The path is matched against the tracked install locations after `~` expansion
and absolute-path resolution. If the package is not installed there, xget fails
with `package jgm/pandoc is not installed to ~/.local/bin`. `--to` also narrows
`xget upgrade` and `xget upgrade --all` when no package is named.

## Installing a specific version

A tag may be given either inline or as a flag:

```bash
xget upgrade jgm/pandoc@3.10
xget upgrade jgm/pandoc --tag 3.10
```

The requested tag is installed as-is instead of the newest release, so a lower
tag downgrades the package. The "already up to date" check is skipped, which also
makes this the way to reinstall the version that is already present. The tag
applies to every tracked location unless `--to` selects one. `--tag` requires a
package name; the inline form takes precedence only when `--tag` is not given.

Downgrading does not pin the package: a later `xget update` will offer the
newest release again. Use `xget install <package> --tag <tag>` to pin it.

## Options used for the upgrade

The upgrade re-runs the download with the options resolved in this order, each
layer overriding the one before it:

1. The `global` section of the config file.
2. The matching `"owner/repo"` section of the config file.
3. The options stored for the package at install time.

Two options are deliberately never applied:

- **`tag`** — applying the stored tag would pin the download to the version that
  is already installed, so the newer release tag is used instead.
- **`upgrade_only`** — the upgrade decision has already been made from release
  metadata, so the additional file-timestamp check would only cause the download
  to be skipped.

Both remain untouched in the installed metadata store after the upgrade.

If neither the config nor the stored options set an output location, the
package's recorded `install_location` is used.

Stored output paths beginning with `~` are expanded before upgrading, just as
they are for a new install.

Use `--config <file>` to resolve the config layers from a specific file.

## Refreshing without upgrading

Running `xget update` with no arguments only refreshes metadata and prints the
report; nothing is downloaded. `xget list --installed` performs the same refresh
and prints the full installed package table.
