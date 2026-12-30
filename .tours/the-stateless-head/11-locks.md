The refresh path needed no election: a leased queue is enough, and the design doc is firm that the data plane wants atomic work-claiming and not consensus. What is left over is a short list of chores that should not run concurrently, and this file is all of it.

Three names:

| Name | Taken with | What holding it means |
| --- | --- | --- |
| `beeline:janitor` | try, never waits | this head runs the demand-decay sweep for this tick |
| `beeline:boot-seed` | blocking | this head is the one checking and seeding enabled areas right now |
| `beeline:area:<id>` | blocking | this head is mutating that area's lifecycle (enable, disable, update, delete) |

The first two are elections in the sense that one head out of N does a job. The third is plain mutual exclusion: it keeps an Enable through one head and a Disable through another from interleaving between the repository write and the index seed.

The type comment explains how leadership is held and lost, and the mechanism is why there is so little code. Locks are transaction-scoped (`pg_advisory_xact_lock`, and `pg_try_advisory_xact_lock` for the janitor). Each call opens a transaction whose only job is to hold the lock while the callback runs. So:

- **Held** for exactly one callback. There is no term, no renewal and no heartbeat.
- **Lost** when the callback returns and the transaction ends, or when the process dies and Postgres closes its connection. A crashed holder cannot leave a lock behind, and nothing has to time out.
- **Not held** between callbacks by anyone. No head is "the janitor" in between sweeps.

The callback's own queries run on other pool connections, outside the lock-holding transaction. The lock is a gate around the work, not a transaction over it.

The names are strings, and the locker in primitives-go hashes them into Postgres's 64-bit advisory key space. The comment on the constants gives the trade: the namespace can grow without coordinating integer ranges, and a collision would only over-serialize two unrelated operations.

`NewAdvisoryLocker` passes a nil circuit breaker, with the reason inline: losing the database is already fatal to every caller here.

There is a fourth lock that does not live in this file: the migration lock from the backend step, taken by the migrator inside `Open`.
