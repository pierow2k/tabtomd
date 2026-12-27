# Managing the fuzz corpus

Every checkout includes the reviewed Go fuzz inputs. Run `go test -count=1 ./internal/...`
to replay them along with the inline seeds and unit tests. To search for new
inputs, run one target at a time from the repository root.

```sh
go test ./internal/mdalign -run '^$' -fuzz '^FuzzAlign$' -fuzztime 30s
go test ./internal/tabto -run '^$' -fuzz '^FuzzRenderers$' -fuzztime 30s
go test ./internal/tabto -run '^$' -fuzz '^FuzzMarkdownAlignment$' -fuzztime 30s
```

## Review local discoveries

The maintenance commands require Go and Python 3.9 or later, with no third-party
Python packages. The Makefile shortcuts are local conveniences. Use the Python
commands directly on a fresh checkout.

| Command | Local shortcut | Purpose |
| --- | --- | --- |
| `python3 tools/fuzz_corpus.py stats` | `make fuzz-stats` | Count files and bytes per target in the checkout and Go cache. Inline seeds are excluded. |
| `python3 tools/fuzz_corpus.py import` | `make fuzz-import` | Replay cached candidates and add new passing inputs to the working tree. |
| `python3 tools/fuzz_corpus.py validate` | `make fuzz-validate` | Replay inline and file seeds without test caching. Reject errors, skips, duplicate files, and missing results. |

The importer reads the module's fuzz cache under `go env GOCACHE`. It compares
file contents within each target, so the same input can exercise two different
targets. It replays candidates in a temporary copy of the internal packages.
A failing or malformed input stops the import before publication. Skipped
candidates stay in the cache. Existing seeds are never overwritten or pruned.

Review new files with `git status --short --untracked-files=all`. Keep useful
edge cases and minimized regressions. Check for sensitive data and remove
redundant discoveries before staging. Run validation again and commit each
target separately. A passing replay confirms compatibility with the current
tests. It does not measure the coverage added by an individual file.

## Reproduce failures

Go normally saves a failing input under
`internal/<package>/testdata/fuzz/<target>/<name>`. Keep that file with the
fix. For example, replay the regression for inconsistent columns with

```sh
go test -count=1 ./internal/tabto -run '^FuzzRenderers$/^59f34d8551e53cf5$'
```

## Scheduled review

- At 02:37 UTC each night, the [fuzz workflow](../.github/workflows/fuzz.yml)
  runs each target for ten minutes. Manual runs also offer shorter durations.
  The workflow retains passing candidates for 14 days and new failing inputs
  separately for 30 days. To reproduce a failure, extract the failure artifact
  at the repository root and run the affected package's tests.
- At 04:17 UTC on Sundays, the [review workflow](../.github/workflows/fuzz-review.yml)
  collects successful scheduled runs from the default branch over the past week.
  It deduplicates and replays their candidates against current code. It opens a
  pull request only for new passing files, with one commit per affected target.
  Review the additions before merging. The repository must allow GitHub Actions
  to create pull requests using its workflow token.
- To review a downloaded candidate artifact locally, extract it to a directory
  and run `python3 tools/fuzz_corpus.py import path/to/directory`. The directory
  should contain package folders such as `tabto/FuzzRenderers/`.

When adding a fuzz target, update `TARGETS` in `tools/fuzz_corpus.py`, the
nightly workflow, and any local Makefile shortcuts. Run
`python3 tools/test_fuzz_corpus.py` to exercise the maintenance commands in
temporary directories.
