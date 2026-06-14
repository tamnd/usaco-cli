# usaco

Browse [USACO](https://usaco.org) competition problems from the command line.

`usaco` is a single pure-Go binary. No API key required.

## Install

```bash
go install github.com/tamnd/usaco-cli/cmd/usaco@latest
```

Or grab a prebuilt binary from the [releases](https://github.com/tamnd/usaco-cli/releases), or run the container image:

```bash
docker run --rm ghcr.io/tamnd/usaco:latest --help
```

## Usage

```bash
# List all known contest rounds
usaco contests

# List problems from a specific contest
usaco list --contest dec24
usaco list --contest jan25
usaco list --contest open25

# Filter by division
usaco list --contest dec24 --division Gold
usaco list --contest feb25 --division Platinum

# Output formats
usaco list --contest dec24 -o json
usaco contests -o csv
usaco list --contest jan25 -o table
```

## Commands

| Command | Description |
|---------|-------------|
| `list` | List problems from a USACO contest round (`--contest` required) |
| `contests` | List all known USACO contest rounds |
| `version` | Show version information |

## Contest codes

Format: `{month}{YY}` — e.g. `dec24`, `jan25`, `feb25`, `open25`.

Months: `dec`, `jan`, `feb`, `open` (US Open). Years: 11–26.

## Divisions

`Bronze`, `Silver`, `Gold`, `Platinum`

## Global flags

```
-o, --output string    output format: table|json|jsonl|csv|tsv|url|raw (default "auto")
-n, --limit int        limit number of records (0 = command default)
    --fields strings   comma-separated columns to include
    --no-header        omit header row
    --template string  Go text/template per record
    --timeout duration per-request timeout (default 30s)
    --delay duration   minimum spacing between requests
```

## License

Apache-2.0. See [LICENSE](LICENSE).
