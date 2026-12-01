`seedLocked` is the clearest picture of the split between shared and private state, because it writes to both in four lines.

1. `buildProjectionLocked` polyfills the area's GeoJSON once per layer and resolves the area's provider to an engine. It touches nothing outside the process.
2. `c.index.Seed` inserts the eager pairs into `pair_freshness`. Shared: every head and follower can now claim them.
3. `c.index.SetAreaFreshness` records the area's own target TTL and lease in `area_freshness`. Shared: it is what `Claim` and `MarkComputed` read instead of the global defaults.
4. `c.enabled[area.ID] = ea` stores the snapshot. Private: only this head routes reads into the area until the others catch up.

Its sibling just below, `projectAreaLocked`, is the same function with step 2 removed. That is the whole difference between the head that handled an Enable and a head that heard about it: one seeds and projects, the others only project.

Step 3 runs on both paths, so it runs on every head, per enabled area, at boot and on every config convergence. The comment on `SetAreaFreshness` in the index records what that once cost: it used to re-derive `stale_at` for every computed row in the area unconditionally, a six-figure `UPDATE` per head per area that deadlocked against the followers' `MarkComputed` writes and crashlooped heads during boot. It now rewrites rows only when the stored contract actually changed, which is what lets projection be repeated freely.

Cell sets are never persisted. The migration that creates `areas` says only definitions live there and cells are derived by polyfill at seed time, so every head recomputes the same sets from the same polygon. Replacing an area's GeoJSON therefore reshapes it everywhere without a cell migration.

How many pairs step 2 inserts is the warm-set question. `eagerSeedPairs` picks by strategy: `eager` pins each layer's whole travel bound, `hybrid` pins a core radius, `lazy` pins nothing. Whatever is not seeded here arrives later from reads as unpinned rows, and the janitor evicts those when they go cold. That machinery changes which rows exist. It does not change how a row is claimed or refreshed, so this tour stops here on it.

```docent-links
- { kind: doc, title: "Warm-set design: bounds, warm strategies and decay", url: "https://github.com/primandproper/beeline/blob/main/docs/beeline-warmset-design.md" }
```
