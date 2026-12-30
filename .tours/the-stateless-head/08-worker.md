This loop is all of the scheduling a worker does: ask for work, sleep if there is none, otherwise compute it. Nothing assigns a worker a share of the keyspace, and nothing tells it how many other workers exist. The package comment gives the reason this scales by addition: the only shared state is the store (writes) and the index (claims).

`p.source` is the `WorkSource` seam, and it has two implementations:

- `LocalSource` (`source.go`): `Claim` is the index's `Claim`, and `Submit` drops results for areas disabled since the claim, then does `store.Put` followed by `index.MarkComputed`. A head runs the pool this way when `refreshWorkers > 0`, as `config/localdev.json` does.
- `follower.Follower` (`internal/follower`): the same two calls as `POST /_work_/claim` and `POST /_work_/submit` against a head. This is the `work` subcommand.

`config/cluster.json` and `config/production.json` both set `refreshWorkers` to 0, so in the deployed shape heads compute nothing and this loop runs only in followers. The head's side of that conversation is `internal/httpapi/work.go`, and its claim handler calls the same `Index.Claim` a local worker would. The two kinds of worker drain one queue in one priority order.

That is also the whole of what "follower" means. A follower is not the loser of an election and holds no standby role. It is a stateless compute process whose "leader" is whichever head the Service routed that request to. Its claim can go to one head and its submit to another, because neither request refers to anything a head remembers.

When a claim returns keys, `refresh` (below the highlight) groups them by area, origin and profile, makes one 1×K `Table` call per group, and flushes results back every `SubmitChunk` entries (a quarter of the batch by default) instead of once at the end. The comment on `defaultSubmitDivisor` gives the trade: it bounds what a dying worker forfeits to about a quarter of a batch while keeping a follower to a handful of submits per claim.

A claim error and an empty claim are handled the same way: sleep `IdleBackoff` and ask again. A worker never needs to know why there was nothing for it.
