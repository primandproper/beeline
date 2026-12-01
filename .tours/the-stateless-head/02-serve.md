`serve` is one long function, and this is the part that decides what kind of process a head is. Two things get built: `backend`, which is nothing but handles onto shared storage (next step), and the `Coordinator`, which is the one long-lived object with real in-process state.

Look at what the `Coordinator` is handed: the area and provider repositories, the locker, the index and the store. All five come off `backend`. Its own state is derived from them:

- `enabled`: per enabled area, the polyfilled cell sets, the layer bounds and the resolved engine. The read path uses it to route a coordinate to an area without a database round trip.
- the provider engines and the content-hashed catalog followers sync from.
- `lastSwept`: when this head last swept each area.

None of that is authoritative. Lose the process and the next one rebuilds all of it from the `areas` and `providers` tables.

What is absent matters as much. `serve` constructs no queue, no table of leases, no peer list, no head ID and no "am I the leader" flag. Below the highlight it starts its goroutines (the refresh pool if `refreshWorkers > 0`, the HTTP server, the telemetry flusher if capture is on, the janitor, the config watcher), and every head starts the same ones.

What a head does lose when it is killed without a clean shutdown:

- up to a second of buffered last-access stamps (the index's access buffer; `backend.close` drains it on a clean exit),
- the 500ms memo of debt and cell statistics,
- any telemetry events still in the recorder's buffer.

None of the three feeds scheduling or correctness. The access stamps only inform demand decay, where the cutoffs are minutes.

The comment inside the highlight that ends "local SQLite single-node, shared Postgres distributed" is stale, as is the "memory (the default)" comment just above it. There is one backend now, and `matrix.backend.postgres.url` is required. The design doc gives the reason for deleting the other one: keeping a per-head in-memory backend alive meant every design conversation carried a second set of operational semantics for a deployment nobody ran.
