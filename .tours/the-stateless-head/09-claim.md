The worker's `p.source.Claim` lands here, directly through `LocalSource` on a head or by way of the head's `/_work_/claim` handler for a follower. This one statement is the entire answer to "how do two heads avoid doing the same pair".

Read the CTE first. It selects rows that are due (the predicate from the table step), in priority order, up to the limit, `FOR UPDATE SKIP LOCKED`. Then the outer `UPDATE` pushes `lease_until` into the future for exactly those rows and returns their keys.

Two claims that overlap in time cannot return the same row:

- While the first statement is running it holds row locks on what it selected. `SKIP LOCKED` makes the second statement pass over those rows and take the next ones, without waiting.
- Once the first commits, those rows have a `lease_until` in the future, so they fail the `lease_until <= now()` test for everyone.

There is no transaction around this. It is one autocommit statement, so the row locks last milliseconds and the lease is what persists. A lease is the exclusion; the lock only makes taking the lease atomic.

Three details of the statement carry design decisions:

- The lease length is `COALESCE(NULLIF(area override, 0), $2)`. An area's own `lease_seconds` wins over whatever the claimer asked for, which is why a follower's requested lease is advisory.
- `ORDER BY bumped DESC, computed_at ASC NULLS FIRST, origin, dest` puts demand first, then never-computed pairs, then the oldest. The trailing `origin, dest` is what makes a batch arrive as dense origin groups.
- Nothing about the claimer is written. The row does not learn who took it.

That last point is deliberate, and the package comment at the top of this file argues it: writes are idempotent, so a double compute is waste and not corruption, and `MarkComputed` stamps its own authoritative time, so a straggler's late submit cannot move freshness ordering backwards. The contract is at-least-once.

The deferred log line at the top of the function is worth knowing about when operating this. Every `MarkComputed` rewrites rows at the front of the claim index, so a slow claim usually means dead tuples there, and the message says to check autovacuum. Both hot tables are created with aggressive autovacuum settings for that reason.
