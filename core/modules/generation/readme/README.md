# generation
## Architecture
generates map using noise functions

## Lines of code
```
github.com/AlDanial/cloc
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Go                               4             65             12            378
Markdown                         1              3              0             13
-------------------------------------------------------------------------------
SUM:                             5             68             12            391
-------------------------------------------------------------------------------
```
## Dependencies
`core/game`:
  - `core/game.Definitions`
  - `core/game.GameWorld`
  - `core/game.Obstruction`
  - `core/game.Tile`

`core/modules/definitions`:
  - `core/modules/definitions.Assets`
  - `core/modules/definitions.GameGroup`
  - `core/modules/definitions.SquareCollider`

`core/modules/generation`:
  - `core/modules/generation.ChunkGenerateService`
  - `core/modules/generation.ChunkGenerator`
  - `core/modules/generation.Generator`
  - `core/modules/generation.GeneratorComponent`
  - `core/modules/generation.IsSpecial`
  - `core/modules/generation.Service`

`core/modules/tile`:
  - `core/modules/tile.Coords`
  - `core/modules/tile.GetTile`
  - `core/modules/tile.Grid`
  - `core/modules/tile.ID`
  - `core/modules/tile.MissingChunkEvent`
  - `core/modules/tile.Tile`

`engine/modules/batcher`:
  - `engine/modules/batcher.AddConcurrentBatch`
  - `engine/modules/batcher.AddOrderedBatch`
  - `engine/modules/batcher.Build`
  - `engine/modules/batcher.NewBatch`
  - `engine/modules/batcher.NewTask`
  - `engine/modules/batcher.Queue`

`engine/modules/collider`:
  - `engine/modules/collider.Collider`
  - `engine/modules/collider.NewCollider`

`engine/modules/datastructures`:
  - `engine/modules/datastructures.NewSparseArray`
  - `engine/modules/datastructures.SparseArray`

`engine/modules/ecs`:
  - `engine/modules/ecs.ComponentArray`
  - `engine/modules/ecs.EntityID`
  - `engine/modules/ecs.GetComponentArray`
  - `engine/modules/ecs.SystemRegister`

`engine/modules/entityregistry`:
  - `engine/modules/entityregistry.Register`
  - `engine/modules/entityregistry.Service`

`engine/modules/grid`:
  - `engine/modules/grid.AbsoluteCoords`
  - `engine/modules/grid.Chunk`
  - `engine/modules/grid.ChunkCoordsComponent`
  - `engine/modules/grid.ChunkSize`
  - `engine/modules/grid.Coord`
  - `engine/modules/grid.Coords`
  - `engine/modules/grid.CoordsIndex`
  - `engine/modules/grid.GetLastIndex`
  - `engine/modules/grid.GetTile`
  - `engine/modules/grid.Index`
  - `engine/modules/grid.IndexCoords`
  - `engine/modules/grid.NewChunk`
  - `engine/modules/grid.NewChunkCoords`
  - `engine/modules/grid.NewCoords`
  - `engine/modules/grid.SetTile`
  - `engine/modules/grid.X`
  - `engine/modules/grid.Y`

`engine/modules/groups`:
  - `engine/modules/groups.EmptyGroups`
  - `engine/modules/groups.Enable`
  - `engine/modules/groups.Groups`
  - `engine/modules/groups.InheritGroups`

`engine/modules/netsync/pkg`:
  - `engine/modules/netsync/pkg.ComponentPkg`

`engine/modules/noise`:
  - `engine/modules/noise.AddPerlin`
  - `engine/modules/noise.AddValue`
  - `engine/modules/noise.Build`
  - `engine/modules/noise.NewLayer`
  - `engine/modules/noise.NewNoise`
  - `engine/modules/noise.Read`

`engine/modules/typeregistry/pkg`:
  - `engine/modules/typeregistry/pkg.PkgT`

### Third Party
- `github.com/go-gl/mathgl/mgl64`
- `github.com/ogiusek/events`
- `github.com/ogiusek/ioc/v2`