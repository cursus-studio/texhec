# attack
## Architecture
defines attack feature

## Lines of code
```
github.com/AlDanial/cloc
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Go                               4             37              4            318
Markdown                         1              0              0              1
-------------------------------------------------------------------------------
SUM:                             5             37              4            319
-------------------------------------------------------------------------------
```
## Dependencies
`core/game`:
  - `core/game.Actions`
  - `core/game.Attack`
  - `core/game.GameWorld`
  - `core/game.Obstruction`
  - `core/game.Pathfind`
  - `core/game.Player`
  - `core/game.Tile`

`core/modules/actions`:
  - `core/modules/actions.CanAttack`
  - `core/modules/actions.CanBeAttacked`
  - `core/modules/actions.Entity`
  - `core/modules/actions.NewCanAttackRule`
  - `core/modules/actions.NewCanBeAttackedRule`
  - `core/modules/actions.NewOwnRule`
  - `core/modules/actions.PlayerContext`

`core/modules/attack`:
  - `core/modules/attack.AttackEvent`
  - `core/modules/attack.Attacker`
  - `core/modules/attack.Damage`
  - `core/modules/attack.DamageComponent`
  - `core/modules/attack.Entity`
  - `core/modules/attack.ErrCannotAttackEnemyOutOfReach`
  - `core/modules/attack.GetHealth`
  - `core/modules/attack.Health`
  - `core/modules/attack.HealthComponent`
  - `core/modules/attack.MaxHealth`
  - `core/modules/attack.MaxHealthComponent`
  - `core/modules/attack.NewDamage`
  - `core/modules/attack.NewHealth`
  - `core/modules/attack.NewMaxHealth`
  - `core/modules/attack.NewTarget`
  - `core/modules/attack.PlayerContext`
  - `core/modules/attack.Reach`
  - `core/modules/attack.Service`
  - `core/modules/attack.Target`
  - `core/modules/attack.TargetComponent`

`core/modules/obstruction`:
  - `core/modules/obstruction.Collisions`
  - `core/modules/obstruction.NewAABB`
  - `core/modules/obstruction.Obstrucion`
  - `core/modules/obstruction.Obstruction`

`core/modules/pathfind`:
  - `core/modules/pathfind.CoordsRegion`
  - `core/modules/pathfind.EntityRegion`
  - `core/modules/pathfind.NewTarget`
  - `core/modules/pathfind.Speed`
  - `core/modules/pathfind.Target`

`core/modules/reach`:
  - `core/modules/reach.NewReach`
  - `core/modules/reach.Reach`
  - `core/modules/reach.Reaches`
  - `core/modules/reach.ServiceT`
  - `core/modules/reach.TilesFrom`

`core/modules/reach/pkg`:
  - `core/modules/reach/pkg.PkgT`

`core/modules/tile`:
  - `core/modules/tile.Aligned`
  - `core/modules/tile.NewPos`
  - `core/modules/tile.Pos`
  - `core/modules/tile.Size`

`engine/modules/ecs`:
  - `engine/modules/ecs.ComponentArray`
  - `engine/modules/ecs.DirtySet`
  - `engine/modules/ecs.EntityID`
  - `engine/modules/ecs.GetComponentArray`
  - `engine/modules/ecs.NewDirtySet`
  - `engine/modules/ecs.SystemRegister`

`engine/modules/entityregistry`:
  - `engine/modules/entityregistry.Register`
  - `engine/modules/entityregistry.Service`

`engine/modules/feature/pkg`:
  - `engine/modules/feature/pkg.Config`
  - `engine/modules/feature/pkg.RegisterFeature`
  - `engine/modules/feature/pkg.RegisterRuleToField`

`engine/modules/grid`:
  - `engine/modules/grid.Coord`
  - `engine/modules/grid.Coords`

`engine/modules/loop`:
  - `engine/modules/loop.Delta`
  - `engine/modules/loop.FrameEvent`
  - `engine/modules/loop.TickEvent`

`engine/modules/transition`:
  - `engine/modules/transition.LerpInt`

`engine/modules/typeregistry/pkg`:
  - `engine/modules/typeregistry/pkg.FeatureFlag`
  - `engine/modules/typeregistry/pkg.NetSyncFlag`
  - `engine/modules/typeregistry/pkg.PkgT`
  - `engine/modules/typeregistry/pkg.SmoothFlag`

`engine/modules/uuid`:
  - `engine/modules/uuid.Entity`
  - `engine/modules/uuid.Get`
  - `engine/modules/uuid.UUID`

### Third Party
- `github.com/ogiusek/events`
- `github.com/ogiusek/ioc/v2`