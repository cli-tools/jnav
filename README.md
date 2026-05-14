# jnav

`jnav` is a lazy-style terminal navigator for JSON and JSONL files. It shows a
compact outline with `...` ellipses and lets you scope into values, fold
subtrees, and run jq filters against the current scope.

## Install

From source:

```sh
make build
sudo make install
```

`jnav` uses real `libjq` through CGO. Development builds require Go 1.24 or
newer plus `libjq` and Oniguruma headers/libraries.

## Usage

```sh
jnav data.json
jnav events.jsonl
```

JSONL and NDJSON files are loaded as a synthetic root array. For example,
filtering a JSONL file with `.[] | select(.level == "error")` evaluates over
each line object.

## Keys

| Key | Action |
| --- | --- |
| `j`, `Down` | Move down |
| `k`, `Up` | Move up |
| `Enter`, `l`, `Right` | Scope into the selected object or array |
| `h`, `Left`, `Backspace`, `u` | Move back up one scope |
| `z` | Fold or unfold selected object or array |
| `/` | Enter jq filter mode |
| `Esc` | Clear the active jq filter |
| `q` | Quit |

## jq Filters

Filters run against the current scoped value. A single jq output becomes the
new navigable root. Multiple jq outputs are wrapped as an array so they can be
navigated in the same tree view.

Examples:

```jq
.documents
.documents[] | select(.status == "open")
map(.amount) | add
reduce .[] as $x (0; . + $x.amount)
```

## Development

```sh
make test
make lint
make man
```

Release workflows build Linux amd64/arm64 and macOS amd64/arm64 archives.
