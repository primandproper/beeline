`beeline serve` is meant to run as a pool behind one Service, with an autoscaler owning the replica count. That only works if killing any head, or starting two at the same instant, changes nothing a caller can see. This tour is about how the code gets there.

The short version: a head owns no state that another head needs. Everything that coordinates lives in one Postgres database, and everything a head keeps in memory can be rebuilt from that database.

| State | Where it lives | What a head keeps |
| --- | --- | --- |
| Which pairs exist, how old each is, who is working on it | `pair_freshness` | nothing (a 500ms memo of the debt numbers, a one second buffer of access stamps) |
| The estimates themselves | `estimates`, or Redis | nothing |
| Area and provider definitions | `areas`, `area_layers`, `providers` | a derived snapshot: polyfilled cell sets, built engines, the provider catalog |
| "Config changed" | `config_version` | the last generations it saw |
| Who runs a singleton chore right now | Postgres advisory locks | nothing: a lock lasts one callback |
| The clock for leases and staleness | the database's `now()` | nothing |

There is no head identity anywhere in that table. No row records which head claimed a pair or which head is the janitor, and no head knows how many others exist.

The path, in the order a head lives it:

1. `serve` builds its handles onto Postgres and a `Coordinator`.
2. It resumes the enabled areas, racing any other head that is booting (the first edge case).
3. Seeding turns an area into pairs, and each pair into a row.
4. The refresh loop claims rows, computes them and marks them, on a head or on a `work` follower. A worker dies holding leases (the second edge case).
5. The two singleton chores, and what "elected" means here.
6. An operator change made through one head reaches the rest.
7. The engine seam, then a read: what comes back when the estimate is stale or was never computed.

Two naming traps before you start. "Leader" in this codebase means whichever head a follower's request happened to reach. And `internal/follower` is not the losing side of an election: it is the `work` subcommand's compute client. The elections in this system have no follower role at all; a head that loses one just skips a tick.

Several comments on this path still describe a single-node mode with an in-memory index and SQLite. That build was deleted. Where a highlighted comment says otherwise, the step calls it out.

```docent-links
- { kind: doc, title: "Design doc, section 8.2: stateless heads over shared Postgres", url: "https://github.com/primandproper/beeline/blob/main/docs/beeline-design.md" }
```
