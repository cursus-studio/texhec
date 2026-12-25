# netsync
## Architecture
Synchronizes client and server with prediction, rollback and reconcile.
Prediction works even with:
- 500ms ping and rolls back without issue
- desynchronized client/server clocks

Building a deterministic prediction model required test-driven development (TDD)
to lock down the domain rules before wiring up network synchronization.

## Benchmarks
```
$ go test ./... -bench=.
PASS
ok  	engine/modules/netsync/test/prediction_test	0.044s
```
## Challenges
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

## Lines of code
```
github.com/AlDanial/cloc
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Go                              14            207             92           1016
Markdown                         2              7              0             23
-------------------------------------------------------------------------------
SUM:                            16            214             92           1039
-------------------------------------------------------------------------------
```
## Dependencies
`engine`:
  - `engine.Connection`
  - `engine.EngineWorld`
  - `engine.Events`
  - `engine.EventsBuilder`
  - `engine.Logger`
  - `engine.NetSync`
  - `engine.Record`
  - `engine.World`

`engine/modules/codec/pkg`:
  - `engine/modules/codec/pkg.PkgT`

`engine/modules/connection`:
  - `engine/modules/connection.Close`
  - `engine/modules/connection.Conn`
  - `engine/modules/connection.ConnEntity`
  - `engine/modules/connection.Connection`
  - `engine/modules/connection.MsgCtx`
  - `engine/modules/connection.Send`

`engine/modules/connection/pkg`:
  - `engine/modules/connection/pkg.ParentPkg`

`engine/modules/datastructures`:
  - `engine/modules/datastructures.NewStableSparseArray`
  - `engine/modules/datastructures.SparseArray`

`engine/modules/ecs`:
  - `engine/modules/ecs.ComponentArray`
  - `engine/modules/ecs.EntityID`
  - `engine/modules/ecs.GetComponentArray`
  - `engine/modules/ecs.NewSystemRegister`
  - `engine/modules/ecs.SystemRegister`

`engine/modules/loop`:
  - `engine/modules/loop.FrameEvent`
  - `engine/modules/loop.TickEvent`

`engine/modules/netsync`:
  - `engine/modules/netsync.Client`
  - `engine/modules/netsync.ClientComponent`
  - `engine/modules/netsync.ClientsComponent`
  - `engine/modules/netsync.Server`
  - `engine/modules/netsync.ServerComponent`
  - `engine/modules/netsync.Service`
  - `engine/modules/netsync.SetConnection`
  - `engine/modules/netsync.ValidatedEvent`

`engine/modules/record`:
  - `engine/modules/record.AddToConfig`
  - `engine/modules/record.Apply`
  - `engine/modules/record.ApplyUUIDState`
  - `engine/modules/record.Config`
  - `engine/modules/record.NewConfig`
  - `engine/modules/record.NewEmptyRecording`
  - `engine/modules/record.Peek`
  - `engine/modules/record.Recording`
  - `engine/modules/record.RecordingID`
  - `engine/modules/record.StartBackwardsRecording`
  - `engine/modules/record.StartRecording`
  - `engine/modules/record.Stop`
  - `engine/modules/record.UUIDState`

### Third Party
- `github.com/ogiusek/events`
- `github.com/ogiusek/ioc/v2`
- `github.com/ogiusek/null`