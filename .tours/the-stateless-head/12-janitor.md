```docent-sequence
title: The head that swept last tick is killed
participants:
  - { id: a, label: "Head A" }
  - { id: pg, label: Postgres }
  - { id: b, label: "Head B" }
messages:
  - { from: a, to: pg, label: "tick: try janitor lock, granted" }
  - { from: b, to: pg, label: "tick: try janitor lock, refused. Does nothing." }
  - { from: a, to: pg, label: "SweepArea, delete cold pairs, commit: lock released" }
  - { from: a, to: pg, label: "killed (mid-sweep or idle): connection closes" }
  - { from: b, to: pg, label: "next tick: try janitor lock, granted" }
  - { from: b, to: pg, label: "SweepArea for every area B has not swept lately" }
```

This is the second singleton chore and the only recurring one. Every head runs this goroutine. Once a second each one calls `gate`, which is `TryJanitorLock` from the last step, with the sweep as its callback.

**What is elected:** the right to run one sweep, for one tick. The winner calls `Coordinator.SweepDue`, which deletes each due area's cold demand pairs (unpinned, unleased, not accessed within the area's `DemandIdleTTL`) from the index and then from the store.

**What a loser does:** nothing. `gate` returns `false, nil`, the result is discarded, and the head waits for its next tick. It does not queue, does not watch the winner and does not learn who won.

**What happens when the winner is killed:** the function comment states the design. Per-tick election means zero session bookkeeping and automatic failover on the next tick after a holder dies. If it died mid-sweep, its connection closed and the lock went with it; some deletes landed and some did not, and the sweep is a `DELETE ... WHERE` that the next winner simply runs again. The worst case is one tick, a second, with no janitor.

One thing here is weaker than the comment suggests, and you should know it. The comment says the per-head `lastSwept` state "at worst costs one extra sweep after a failover". But the lock is held only while a sweep is running, and `lastSwept` lives in each head's own `Coordinator`. Read together, that means each head that wins a tick sweeps every area it has not itself swept within that area's `SweepInterval`, whether or not another head swept it a second ago. With N heads, an area can be swept up to N times per interval. The lock prevents two sweeps from overlapping. It does not make the sweep cadence global. Because the deletes are idempotent this costs extra `DELETE` scans and nothing else.

The cutoff passed down (`a.clock.Now()` minus the idle TTL) comes from the head's clock, one of the few places a process clock reaches the index. The comment on `SweepArea` accepts that: the cutoff is minutes-scale, so skew against the database is noise.
