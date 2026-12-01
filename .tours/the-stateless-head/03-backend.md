Read this function as an inventory of what "shared" means. In order:

1. `pgstore.Open` connects, pings once so a bad DSN fails at boot instead of on the first query, and applies the embedded migrations. This is the first place two booting heads meet: migrations run on every open, serialized by a migration lock keyed on the connection's `search_path`. The loser waits, then finds nothing pending.
2. `pgfresh.New` builds the freshness index over the pool. `TargetTTL` here is only the fallback for an area with no override, and `Clock` drives the access-flush ticker and nothing else: every timestamp that schedules work comes from the database.
3. One `Repository` value fills three fields: `areas`, `providers` and `configSource`. The same object that writes operator config is the one the watcher polls for generations.
4. `NewAdvisoryLocker` wraps the same database client. `sweepGate` is its `TryJanitorLock` method, handed to the janitor as a plain function.
5. `attachHotStore` picks the estimate cache.

The hot store is the only branch. The comment on the `hotStore` interface above says why it stays polymorphic: Postgres by default, Redis for batch-read headroom. The benchmark gate measured a 300k-key `BatchGet` at roughly 275ms p95 on Postgres and 146ms on Redis, both inside the sub-second contract, so the default is the one with no second dependency. Choosing Redis moves cached scalars only. Coordination state stays in Postgres either way.

The tables behind these handles, by migration:

| Migration | Tables | Used by |
| --- | --- | --- |
| `0001` | `estimates` | the hot store |
| `0002` | `pair_freshness`, `area_freshness`, `area_baselines`, `freshness_counters` | the freshness index |
| `0003` | `areas`, `area_layers`, `providers`, `config_version` | the control plane |

The comment on `backendHandles` (above the highlight) states the consequence of having one backend: every field is always populated, so nothing downstream guards against a mode-dependent nil.

`handles.close` is rebuilt at each stage so teardown runs in reverse: the index drains its access buffer first, because that drain still writes to the pool.
