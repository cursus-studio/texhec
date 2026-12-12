# settings
## Architecture
renders settings GUI

## Lines of code
```
github.com/AlDanial/cloc
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Go                               3             30              8            108
-------------------------------------------------------------------------------
SUM:                             3             30              8            108
-------------------------------------------------------------------------------
```
## Dependencies
`core/game`:
  - `core/game.Definitions`
  - `core/game.GameWorld`
  - `core/game.Ui`

`core/modules/definitions`:
  - `core/modules/definitions.Assets`
  - `core/modules/definitions.Btn`
  - `core/modules/definitions.EffectChannel`
  - `core/modules/definitions.Eng`
  - `core/modules/definitions.ExampleAudio`
  - `core/modules/definitions.Exit`
  - `core/modules/definitions.Hud`
  - `core/modules/definitions.LangEng`
  - `core/modules/definitions.LangPl`
  - `core/modules/definitions.MainMenuID`
  - `core/modules/definitions.Pl`
  - `core/modules/definitions.Settings`
  - `core/modules/definitions.Shot`
  - `core/modules/definitions.Translations`

`core/modules/settings`:
  - `core/modules/settings.EnterSettingsEvent`
  - `core/modules/settings.EnterSettingsForParentEvent`
  - `core/modules/settings.Parent`
  - `core/modules/settings.Service`

`engine/modules/audio`:
  - `engine/modules/audio.NewPlayEvent`

`engine/modules/ecs`:
  - `engine/modules/ecs.EntityID`
  - `engine/modules/ecs.GetComponentArray`
  - `engine/modules/ecs.NewSystemRegister`
  - `engine/modules/ecs.SystemRegister`

`engine/modules/inputs`:
  - `engine/modules/inputs.LeftClick`
  - `engine/modules/inputs.NewLeftClick`

`engine/modules/loop`:
  - `engine/modules/loop.TickEvent`

`engine/modules/scene`:
  - `engine/modules/scene.NewChangeSceneEvent`

`engine/modules/text`:
  - `engine/modules/text.Align`
  - `engine/modules/text.Content`
  - `engine/modules/text.FontSize`
  - `engine/modules/text.NewAlign`
  - `engine/modules/text.NewFontSize`
  - `engine/modules/text.NewText`

`engine/modules/transform`:
  - `engine/modules/transform.Inherit`
  - `engine/modules/transform.NewInherit`
  - `engine/modules/transform.NewSize`
  - `engine/modules/transform.RelativePos`
  - `engine/modules/transform.RelativeSizeX`
  - `engine/modules/transform.Size`

`engine/modules/translation`:
  - `engine/modules/translation.GetTranslation`
  - `engine/modules/translation.NewSetLanguageEvent`

`engine/modules/typeregistry/pkg`:
  - `engine/modules/typeregistry/pkg.PkgT`

### Third Party
- `github.com/go-gl/mathgl/mgl32`
- `github.com/ogiusek/events`
- `github.com/ogiusek/ioc/v2`