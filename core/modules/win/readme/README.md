# win
## Architecture
winnig condition

## Lines of code
```
github.com/AlDanial/cloc
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Go                               3             24              6            123
-------------------------------------------------------------------------------
SUM:                             3             24              6            123
-------------------------------------------------------------------------------
```
## Dependencies
`core/game`:
  - `core/game.Definitions`
  - `core/game.GameWorld`
  - `core/game.Player`
  - `core/game.Ui`
  - `core/game.Win`

`core/modules/win`:
  - `core/modules/win.Brain`
  - `core/modules/win.BrainComponent`
  - `core/modules/win.EliminatePlayer`
  - `core/modules/win.NewBrain`
  - `core/modules/win.NewPlayerBrain`
  - `core/modules/win.PlayerBrainComponent`
  - `core/modules/win.Service`

`engine/modules/ecs`:
  - `engine/modules/ecs.ComponentArray`
  - `engine/modules/ecs.EntityID`
  - `engine/modules/ecs.GetComponentArray`
  - `engine/modules/ecs.SystemRegister`

`engine/modules/entityregistry`:
  - `engine/modules/entityregistry.Register`
  - `engine/modules/entityregistry.Service`

`engine/modules/inputs`:
  - `engine/modules/inputs.LeftClick`
  - `engine/modules/inputs.NewLeftClick`

`engine/modules/text`:
  - `engine/modules/text.Content`
  - `engine/modules/text.NewText`

`engine/modules/typeregistry/pkg`:
  - `engine/modules/typeregistry/pkg.NetSyncFlag`
  - `engine/modules/typeregistry/pkg.PkgT`

`engine/modules/uuid`:
  - `engine/modules/uuid.Entity`
  - `engine/modules/uuid.Get`
  - `engine/modules/uuid.ID`
  - `engine/modules/uuid.UUID`

### Third Party
- `github.com/ogiusek/ioc/v2`