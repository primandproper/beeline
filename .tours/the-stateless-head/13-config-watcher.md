```docent-sequence
title: Enable through head A, served by head B
participants:
  - { id: op, label: Operator }
  - { id: a, label: "Head A" }
  - { id: pg, label: Postgres }
  - { id: b, label: "Head B" }
messages:
  - { from: op, to: a, label: "POST /_config_/areas/1/enable" }
  - { from: a, to: pg, label: "area lock; seed pairs", step: seed }
  - { from: a, to: pg, label: "one tx: enabled = true, areas generation + 1" }
  - { from: a, to: op, label: "200 (A already routes the area)" }
  - { from: b, to: pg, label: "poll, up to 2s later: generation moved" }
  - { from: b, to: pg, label: "list areas, project the enabled ones" }
```

The enabled-area snapshot from the seed step is the one piece of per-head state that a request to a different head can make wrong. This loop is how it gets corrected, and every head runs it.

The signal is the `config_version` table: one row for `areas`, one for `providers`, each a counter. Every mutating method on the Postgres `Repository` bumps its kind's counter in the same transaction as the write. The comment on those constants gives the reason for the shared transaction: a poll can never observe the generation ahead of the data.

The loop itself has three properties worth reading for:

- **The first tick resyncs unconditionally** (`last == nil`). That closes the window between boot-time loading and the first generation the head observes.
- **A failed resync leaves `last` unchanged** and `continue`s, so the head retries on the next tick instead of believing it converged.
- **Providers resync before areas**, so an area projected in this tick resolves against the current engines.

`ResyncAreas` projects every enabled area and drops the ones that are gone. Its comment is explicit that it never seeds or unseeds: the head that handled the mutation already did, and repeating that from every head would reset baselines and re-purge stores. The head that handled the call does not wait for its own poll either, since `Enable` updated its snapshot synchronously. It will still see the generation move and re-project, which is the cheap no-op from the seed step.

Why poll? The function comment calls it poll-based by design: a 2 second lag matches the grain at which followers sync the provider catalog, and `LISTEN/NOTIFY` can be added later without changing the shape.

What the lag looks like from outside, for up to one `configPollInterval`:

- After an Enable elsewhere, this head treats coordinates in the new area as out-of-area: answered live through the default engine and not cached.
- After a Disable elsewhere, this head still believes the area is enabled, so it can accept a follower's submit and re-insert store rows the disable just purged. The design doc lists this as accepted looseness: the index rows stay gone, the orphans are invisible to reads, and a re-enable reseeds over them.
- One the doc does not list, from reading `Disable` and `unseedLocked` together: if a Disable reaches a head that has not yet projected the area, `unseedLocked` returns early because the area is not in that head's `enabled` map. The flag is still flipped, but the pair rows are not deleted. Nothing later removes them, and `Claim` does not filter by enabled area, so they would keep being handed out. This has not been reproduced: treat it as a lead, not a fact.
