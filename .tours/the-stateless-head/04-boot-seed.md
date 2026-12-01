```docent-sequence
title: Heads A and B start in the same second
participants:
  - { id: a, label: "Head A" }
  - { id: pg, label: Postgres }
  - { id: b, label: "Head B" }
messages:
  - { from: a, to: pg, label: "migration lock, apply migrations", step: backend }
  - { from: b, to: pg, label: "migration lock: waits, then nothing pending" }
  - { from: a, to: pg, label: "pg_advisory_xact_lock(boot-seed): granted" }
  - { from: b, to: pg, label: "pg_advisory_xact_lock(boot-seed): blocks" }
  - { from: a, to: pg, label: "DebtForArea: working set 0" }
  - { from: a, to: pg, label: "COPY pairs, INSERT ON CONFLICT DO NOTHING", step: seed }
  - { from: a, to: pg, label: "commit the lock transaction: released" }
  - { from: pg, to: b, label: "lock granted" }
  - { from: b, to: pg, label: "DebtForArea: working set > 0, project only" }
```

`serve` calls `ResumeEnabled` once, after the providers are loaded and before the HTTP server exists. It is the first of the two singleton chores, and the only one that blocks.

`BootSeedLocker` is an optional extension of the `Locker` seam, discovered by type assertion. The Postgres locker implements it; a test double without it falls straight through to `resumeEnabled`. With it, every booting head queues on one advisory lock and runs the body one at a time.

The lock does not decide who seeds. The data does: the body asks the index for each enabled area's working set, and only an area with no tracked pairs is seeded. Any other area is projected, which builds this head's private snapshot and leaves the shared rows alone. The lock exists so that the check and the seed are not interleaved between two heads.

Why bother, when the seed insert is `ON CONFLICT DO NOTHING` and would be harmless twice? Because `Seed` also resets the area's throughput baseline (`area_baselines`), and because polyfilling and copying a large area is the most expensive thing a head does at boot. The doc comment names the first reason: projecting preserves an area's throughput baseline across head restarts. The same branch is what makes a rolling restart cheap. A replacement head finds every area populated and seeds nothing.

Kill head A mid-seed and its lock-holding connection dies with it, which releases the lock. Each area's seed is one transaction, so B finds that area either fully seeded or untouched and takes the matching branch.

One case that looks odd and is not: a `lazy` area seeds no pairs, so until its first query it has a working set of zero and every booting head takes the seed branch for it. That branch inserts nothing and (because `Seed` returns early on an empty key list) resets nothing.
