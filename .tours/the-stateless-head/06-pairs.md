Everything downstream schedules, leases and caches "pairs", so it is worth being exact about one. A `PairKey` is five fields: `Area`, `Profile`, `Res`, `Origin`, `Dest`. It names one directed estimate from the center of one H3 cell to the center of another, for one routing profile, at one resolution, inside one area's partition. A to B and B to A are separate keys, and two areas covering the same ground produce separate keys for the same cells.

This function derives the set for one layer of one area:

- For each origin cell, take `h3.GridDisk(origin, rings)` and keep the destinations that are also in the area.
- Emit one key per origin, surviving destination and profile.
- `radiusMeters == 0` is the full-mesh sentinel: every cell paired with every cell.

The operator states the bound in meters. `RingsForRadius` (further down the file) converts it to a ring count by growing outward one ring at a time and measuring real great-circle distance between cell centers with `geo.Haversine`, the same function the stand-in engine and the read path's bound check use. The doc comment gives the reason for measuring over a per-resolution edge-length constant: it stays correct across resolutions.

The origin-centric shape is not incidental. The design doc's batching rule (section 6) is that routing engines only return dense rectangles, so the efficient unit of work is one origin against its ring of destinations: a 1×K table request with nothing wasted. The pair set is built in that shape, the claim index orders by origin so a batch keeps it, and the refresh worker groups by origin to issue it.

Two things follow from the function being pure. Any head derives the same set from the same polygon, which is why nothing cell-shaped needs to be shared. And the set is quadratic in a way worth keeping in your head: the three demo areas come to about 1.1 million rows.

One detail you can see in the loop: `GridDisk` includes the origin itself, so each origin gets a pair to itself (the full-mesh branch says so explicitly). The read path never looks those up, because a same-cell query is computed live on the true coordinates. They are still rows, and they are still refreshed.
