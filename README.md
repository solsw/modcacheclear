# modcacheclear

[![Documentation](https://img.shields.io/badge/docs-github.io-green)](https://solsw.github.io/modcacheclear/)

`modcacheclear` lists and removes extracted module versions in the [Go module cache](https://go.dev/ref/mod#module-cache). Run `modcacheclear` with no arguments to see the cache directory and the versions found there.

## Preview and apply a cleanup

To keep the two highest semantic versions of `github.com/solsw/modhelper`, preview which older versions would be deleted.

```sh
modcacheclear -regex "^github[.]com/solsw/modhelper$" -keep 2 -dryrun
```

Entries selected for removal are marked `would be deleted`. To apply the same selection, omit `-dryrun`.

```sh
modcacheclear -regex "^github[.]com/solsw/modhelper$" -keep 2
```

The pattern uses `^` and `$` to match the whole module path. The `[.]` matches a literal dot. This keeps similarly named modules such as `github.com/solsw/modhelper-extra` outside the selection.

| Task | Command |
| --- | --- |
| List modules under `github.com/solsw/` | `modcacheclear -regex "^github[.]com/solsw/"` |
| Preview keeping the highest version of each module across the cache | `modcacheclear -keep 1 -dryrun` |
| Preview removing every extracted version of one module | `modcacheclear -regex "^github[.]com/solsw/modhelper$" -removeall -dryrun` |
| Remove every extracted version of that module | `modcacheclear -regex "^github[.]com/solsw/modhelper$" -removeall` |

## Flags

The CLI accepts flags only. Pass a module path pattern with `-regex`. A positional argument causes an error before cleanup begins.

| Flag | Behavior |
| --- | --- |
| `-regex pattern` | Select module paths matching the regular expression. An omitted or empty pattern selects all paths. |
| `-keep N` | Keep the `N` highest [semantic versions](https://semver.org/#spec-item-11) per selected module. Zero keeps every version and is the default. Negative values are rejected. |
| `-removeall` | Remove every extracted version of each selected module. Requires a nonempty `-regex` unless `-dryrun` is set. Conflicts with any explicit `-keep`, including `-keep 0`. |
| `-dryrun` | Preview the versions selected for deletion. |
| `-printskipped` | Also print module paths excluded by `-regex`. |
| `-nooutput` | Print only errors. Conflicts with `-dryrun` and `-printskipped`. |

## What gets removed

The tool reads the module path and version from each extracted directory's path. A directory with a valid semantic version is eligible even when the module predates `go.mod`. After deleting a version, the tool removes parent directories left empty below the cache root.

Downloaded archives and metadata stay in `cache/download`. To clear the entire module cache, including those downloads, use `go clean -modcache`.
