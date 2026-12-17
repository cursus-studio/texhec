# win
## Architecture
winnig condition

## Lines of code
```
github.com/AlDanial/cloc
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Go                               3             26              6            145
-------------------------------------------------------------------------------
SUM:                             3             26              6            145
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

`engine/modules/delay`:
  - `engine/modules/delay.ApplyDelay`
  - `engine/modules/delay.Delay`
  - `engine/modules/delay.Event`
  - `engine/modules/delay.NewDelayedEvent`

`engine/modules/ecs`:
  - `engine/modules/ecs.ComponentArray`
  - `engine/modules/ecs.EntityID`
  - `engine/modules/ecs.GetComponentArray`
  - `engine/modules/ecs.NewRemoveEntityEvent`
  - `engine/modules/ecs.SystemRegister`

`engine/modules/entityregistry`:
  - `engine/modules/entityregistry.Register`
  - `engine/modules/entityregistry.Service`

`engine/modules/inputs`:
  - `engine/modules/inputs.LeftClick`
  - `engine/modules/inputs.NewLeftClick`

`engine/modules/render`:
  - `engine/modules/render.Mesh`
  - `engine/modules/render.NewMesh`
  - `engine/modules/render.NewTexture`
  - `engine/modules/render.NewTextureFrame`
  - `engine/modules/render.Texture`

`engine/modules/text`:
  - `engine/modules/text.Content`
  - `engine/modules/text.NewText`

`engine/modules/transform`:
  - `engine/modules/transform.Inherit`
  - `engine/modules/transform.NewInherit`
  - `engine/modules/transform.NewSize`
  - `engine/modules/transform.RelativePos`
  - `engine/modules/transform.RelativeSizeXY`
  - `engine/modules/transform.Size`

`engine/modules/transition`:
  - `engine/modules/transition.NewTransitionEvent`

`engine/modules/typeregistry/pkg`:
  - `engine/modules/typeregistry/pkg.NetSyncFlag`
  - `engine/modules/typeregistry/pkg.PkgT`

`engine/modules/uuid`:
  - `engine/modules/uuid.Entity`
  - `engine/modules/uuid.Get`
  - `engine/modules/uuid.ID`
  - `engine/modules/uuid.UUID`

### Third Party
- `github.com/ogiusek/events`
- `github.com/ogiusek/ioc/v2`