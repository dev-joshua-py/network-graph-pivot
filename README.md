# ngp — network-graph-pivot

> Created and maintained by **[dev-joshua-py](https://github.com/dev-joshua-py)**

A single-binary local **network graph & pivot engine** written in Go. Ingest
host/port/session/link intel from JSON or CSV, build a directed weighted
graph of your environment, compute least-cost pivot paths with Dijkstra,
explore everything in an interactive TUI, and persist/reload the topology
as one JSON file.

See [ABOUT.md](ABOUT.md) for a plain-language overview of what this tool is
(and what it deliberately is not).

## Feature map

| Requirement | Where |
|---|---|
| Data ingestion (JSON + CSV: hosts, ports, sessions, services) | `internal/ingest` |
| Directed graph construction | `internal/graph` (`Build`, credential derivation) |
| Path analytics (Dijkstra shortest path, reachability) | `internal/graph/dijkstra.go` |
| Interactive terminal dashboard | `internal/tui` (Bubble Tea + Lipgloss) |
| Topology persistence (single-file JSON export/import) | `internal/persist` |

## Build

```
build.cmd            (Windows; runs: go build -trimpath -ldflags "-s -w" -o build\ngp.exe .)
go test ./...        unit tests for ingestion, graph math, persistence, TUI logic
```

Output: `build\ngp.exe` (~4.5 MB, no runtime dependencies).

## Quickstart

```
ngp demo -o demo.json                                   emit the bundled demo estate
ngp ingest demo.json                                    validate + summarize
ngp path ws-alice sql-01 demo.json                      least-cost pivot path
ngp tui demo.json                                       interactive dashboard
ngp export -o state.json demo.json                      persist topology
ngp import -f state.json                                inspect a snapshot
```

Any command accepts any mix of inputs: JSON topology documents, persisted
snapshots (auto-detected by their `dataset` key), and CSV extracts whose
record type is inferred from the header row.

<!-- ANCHOR-FORMATS -->

## Graph semantics

* **Nodes** are hosts. Ports/sessions referencing unknown hosts create stub
  nodes (warned once each).
* **Edges** are directed and strictly positive-weighted; parallel edges are
  allowed.
  * `link` – explicit edge from input (`kind` defaults to `link`,
    `cost` defaults to `1.0`).
  * `credential` – derived automatically between *every pair of hosts that
    share a logged-on user* (label = usernames, cost = `--session-cost`,
    default `1.25`). Disable with `--no-derive`.
  * any custom `kind` string from your data (e.g. `winrm`, `trust`).
* **Dijkstra** uses a binary heap with lexicographic tie-breaking on node id,
  so equal-cost alternatives resolve deterministically (reproducible paths).
* Negative or non-finite costs are rejected; self loops are rejected;
  malformed explicit links abort with an indexed error message.

## CSV formats

Header names map through aliases; the record type is inferred per file:

| Kind | Required | Optional (aliases) |
|---|---|---|
| hosts | `id` (id/name/hostname) | ip(address), os(platform), role, zone(segment), critical(crown_jewel) |
| ports | `host` (host/hostname/node), `port` | proto(protocol), service(svc), state(status), banner |
| sessions | `user` (user/username/account), `host` | type(session_type/method/logon_type) |
| links | `src` (source/from), `dst` (dest/target/to) | kind(relation/edge_type), cost(weight/metric) |

Inference order: a `port` column ⇒ ports; else `user` ⇒ sessions; else
`dst` ⇒ links; else hosts. Structural problems (unknown header, missing
required column) fail the load; bad *rows* become warnings and are skipped.

Defaults applied during normalization: proto=`tcp`, state=`open`,
session type=`local`, link kind=`link`, omitted/zero cost=`1.0`. Invalid
rows (port out of 1–65535, negative cost, missing ids…) are dropped with
warnings. Normalization is idempotent, so snapshots round-trip losslessly.

## TUI keys

| Key | Action |
|---|---|
| `↑`/`↓` or `k`/`j` | move cursor |
| `/` | enter filter (matches id, ip, os, role, zone; `enter`/`esc` exits, backspace edits) |
| `o` / `d` | set origin / destination on the selected host |
| `x` | clear path selection · `c` clear filter · `q` quit |

Panels: host list (left), node details + connections (right), live PATH
SUMMARY with per-hop cost once origin and destination are set. Running
`ngp tui` without a TTY prints a static overview instead.

## Persistence format

```json
{ "version": 1, "generated_at": "...", "source_files": ["demo.json"],
  "options": {"derive_credentials": true, "session_cost": 1.25},
  "dataset": { "hosts": [...], "ports": [...], "sessions": [...], "links": [...] } }
```

Snapshots store the normalized dataset (not the compiled graph): exporting
and re-importing reproduces byte-stable datasets, and any exported file can
be fed directly back into `path`/`tui`/`ingest`.

## Exit codes

`0` success · `1` runtime error (including unreachable destination) ·
`2` usage error.

## Layout

```
main.go commands.go demo_data.go   CLI (ingest/path/tui/export/import/demo)
internal/model                     records, Dataset.Normalize, BuildOptions
internal/graph                     multigraph, Build + credentialEdges, Dijkstra
internal/ingest                    JSON/snapshot loader, CSV loader + header inference
internal/persist                   Snapshot Save/Load (versioned)
internal/tui                       Bubble Tea dashboard + ANSI-aware layout helpers
testdata                           demo_topology.json + CSV extracts
```

## ⚠️ Disclaimer

This project is provided for **educational purposes and authorized,
defensive security work only** (labs, CTFs, blue-team analysis of data you
own or are permitted to process). ngp performs purely offline analysis of
data files — it never scans, contacts, or attacks anything. You are solely
responsible for complying with all applicable laws and policies when using
it. Provided "as is" under the [MIT License](LICENSE) with no warranty.

## 👤 Author & Credits

Project created, owned, and maintained by **dev-joshua-py**
(<https://github.com/dev-joshua-py>). All rights reserved under the MIT
License, © 2026 dev-joshua-py.

If this repository helped you, a ⭐ on GitHub is appreciated!