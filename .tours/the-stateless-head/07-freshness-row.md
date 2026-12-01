This table is the freshness index. Its primary key is the `PairKey`, and the remaining six columns are everything the system knows about when a pair should be worked on.

| Column | Meaning |
| --- | --- |
| `computed_at` | When the pair was last marked computed. `NULL` means never, which sorts as maximally stale. |
| `stale_at` | `computed_at` plus the area's target TTL, written at mark time. |
| `lease_until` | Somebody is working on this pair until then. `'epoch'` means nobody. |
| `bumped` | A read hit this pair while it was stale: refresh it ahead of the queue. |
| `last_access`, `pinned` | Demand decay. A pinned row was seeded and never leaves; an unpinned row is evicted once its last access is old enough. |

Staleness is decided in exactly one way for scheduling. A pair is due when

```
lease_until <= now() AND (bumped OR computed_at IS NULL OR stale_at <= now())
```

and every `now()` there is the database's. The header comment gives the reason: with the database as the single clock authority, heads and followers coordinate without comparing their own clocks.

`stale_at` is denormalized on purpose. The per-area TTL lives in `area_freshness`, and the comment above the table says storing the derived instant keeps the hot claim scan from joining it. The price is the re-derive you saw in the last step when an area's TTL changes.

Notice what `lease_until` is not. There is no `claimed_by` column and no token. A lease is a point in time and nothing else, so the table cannot say which head or follower holds a pair. That is the design's "no fencing tokens" decision in schema form, and the edge case two steps on shows what it costs.

The index's column order is the claim's sort order: bumped first, then never computed, then oldest, with origin and destination last so that a batch of equally stale rows comes out clustered by origin.

The same predicate, minus the lease, is the debt number on `/_ops_/freshness` (`computed_at IS NULL OR stale_at <= now()`, counted in `stats.go`). In the cluster deployment that number is what the follower autoscaler reads, so this table is also the scaling signal.

The read path has its own, separate idea of stale, taken from the stored estimate's timestamp. The last step comes back to why there are two.
