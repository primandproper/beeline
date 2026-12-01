By this line the handler has already located the origin in an enabled area (the head's private snapshot, no I/O) and built the `PairKey` at that area's finest layer. Two cases were answered above the highlight without touching the store: an origin outside every enabled area, and an origin and destination in the same cell. Both are computed live and never cached.

What remains is one `BatchGet` and three outcomes. In none of them does a caller get an error or an empty answer because the cache was not ready.

**Fresh hit.** Return the stored value. `Access` records the query so the pair survives demand decay; it only appends to the index's in-memory buffer.

**Stale hit.** Return the stored value anyway, with `stale: true` and `source: "cache"`, then `Bump` the pair so the next claim takes it first. This is the design's stale-while-revalidate: the read never waits for the engine, and refresh budget flows toward pairs people query. A failed bump is logged and the answer still goes out. The bump is not free, though: `Bump` blocks until the head's merged upsert lands (the batcher in `bump.go` exists because one upsert per request once exhausted the pool).

**Miss.** Compute it now, synchronously, on the caller's true coordinates through the area's engine, and return it with `source: "demand"` and `stale: false`. If the trip is inside the layer's travel bound, `commitFills` then caches it and enters it in the index (`Put`, `Access`, `MarkComputed`, in that order, so the mark lands on a row the access created). Each of those three writes is non-fatal. Beyond the bound it is answered and forgotten.

On the wire (`estimateHandler` in `internal/httpapi/routes.go`) that is `durationSec`, `distanceMeters`, `computedAt`, `source`, `profile` and `stale`.

Two consequences to keep:

- **Stale here is not the index's stale.** `cacheHit` compares the stored estimate's `ComputedAt` with the area TTL using this head's clock. The index compares `stale_at` with the database's. They agree in the common case and diverge on purpose after an invalidation, which clears the schedule and leaves the estimate alone: readers keep getting the old value marked fresh until a worker recomputes it. The design doc accepts the head-clock comparison as a display-only skew.
- **A demand-filled value and a refreshed value are not computed from the same points.** The miss branch computes on the true query coordinates and stores the result under the cell pair's key. A refresh worker later overwrites it with a center-to-center estimate. Both sit under one key.

This is where statelessness pays off for the caller. Nothing above required this head to have seen the pair, the query or the worker that computed it. It needed a current snapshot of which areas exist, and everything else was a keyed read of shared storage. That is why the README can tell you to delete a head pod and curl `/estimate` again.

Not covered here, and worth their own reading: the warm set (strategies, the access buffer, decay and `POST /_ops_/warm`), the batch `/table` path, and the follower's provider-catalog sync.
