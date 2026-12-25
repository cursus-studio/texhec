### Pathfinding Desync on Rollback

* **When:** A unit's path changes and the client rolls back.
* **Symptom:** Position rolled back to a smoothed (interpolated) coordinate instead of the authoritative simulation position.
* **Current fix:**
  1. Record state deltas per `RecordedEvent` instead of all changes between recorded events.
  2. Apply only changed components during rollback rather than replaying all changes.
* **Ideal fix:** Keep smoothing/transition state completely separate from domain state with distinct getters so render queries never read interpolated positions as authoritative state.
* **Blocker:** Most consumers of translated state are renderers; moving interpolation to the GPU is a larger architectural shift.

### Neighbor Tile Obstruction Flicker During Smoothing

* **Symptom:** When an entity moved two tiles in a single tick, `SmoothModule` interpolated across intermediate tiles (appearing diagonal). When the transition ended, `ObstructionModule` cleared obstruction on neighbor tiles even if another entity occupied them.
* **Fix:** Added `smooth.Service.IsDuringSmooth() bool` and gated obstruction recalculation on it.

### Coupled Client and Server Loop Clocks

Clocks were originally synchronized to make `TickEvent` rollbacks and tick counters consistent across peers.

* **Client clock behind:** Client failed to predict `N` ticks ahead.
* **Server clock behind:** Client over-predicted `N` ticks ahead.
* **Fix:** Removed clock synchronization on connect while keeping an internal clock per peer for local `TickEvent` rollbacks.
* **Status:** `TickEvent` aligns to each device's internal clock; `netsync` no longer synchronizes clocks across devices.
