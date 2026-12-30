```docent-timeline
title: A worker is killed mid-batch (15 second lease)
unit: s
lanes:
  - { id: a, label: "Worker A" }
  - { id: row, label: "The pair's row" }
  - { id: b, label: "Worker B" }
events:
  - { lane: a, at: 0, label: "claims a batch", step: claim }
  - { lane: row, at: 0, label: "lease_until = now() + 15s" }
  - { lane: a, at: 4, label: "first chunk submitted", step: worker }
  - { lane: a, at: 6, label: "killed: the rest is never submitted" }
  - { lane: row, at: 6, label: "still leased, nothing notices" }
  - { lane: row, at: 15, label: "lease passes: due again" }
  - { lane: b, at: 16, label: "claims the same pairs" }
  - { lane: b, at: 19, label: "Put, then MarkComputed" }
  - { lane: row, at: 19, label: "computed_at = now(), lease_until = epoch" }
```

The highlighted `UPDATE` is what a successful refresh does to a row: stamp `computed_at`, derive `stale_at` from the area's TTL, release the lease by setting it back to `'epoch'`, and clear the bump. Now suppose it never runs.

Worker A can be a follower pod the autoscaler removed, or a head running a local pool. Either way:

1. The chunks A had already flushed are durable and fresh. Incremental flushing exists for this.
2. The rest of the batch sits with a `lease_until` in the future. No process detects the death, because no process was watching: there is no heartbeat and no owner to check on.
3. When the database clock passes `lease_until`, the rows satisfy the due predicate again and the next claim from anyone returns them. They were never-computed or stale before, and they still are, so they sort where they did.

The cost is bounded and it is only time: those pairs stay stale for up to one lease longer than they needed to. Nothing is lost, and nothing has to be cleaned up.

The same reasoning covers the other failures on this path:

- **A head dies while handling a follower's submit.** The follower gets a transport error or a 5xx and retries under its retry policy, reaching whichever head the Service picks next.
- **A crash between `store.Put` and `MarkComputed`.** These are two writes, not one transaction (the store may be Redis). The estimate is in the cache and readers see it as fresh, while the index still has the pair leased and stale. After the lease it is computed again: one wasted compute.
- **A is stalled, not dead**, and submits after B already recomputed. The submit is accepted. It overwrites B's estimate with an equally valid one and `MarkComputed` stamps the database's `now()`, so ordering cannot regress. With no owner column there is nothing to fence against, and the package comment's position is that nothing needs to be.

Note the ignored third parameter. The caller's timestamp is advisory, and this backend substitutes its own clock.
