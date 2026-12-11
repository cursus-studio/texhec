# translation
## Architecture
stores translations for multiple languages

## Lines of code
```
github.com/AlDanial/cloc
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Go                               3             32              6            134
-------------------------------------------------------------------------------
SUM:                             3             32              6            134
-------------------------------------------------------------------------------
```
## Dependencies
`engine`:
  - `engine.EngineWorld`
  - `engine.EventsBuilder`
  - `engine.World`

`engine/modules/ecs`:
  - `engine/modules/ecs.ComponentArray`
  - `engine/modules/ecs.GetComponentArray`

`engine/modules/translation`:
  - `engine/modules/translation.Language`
  - `engine/modules/translation.LanguageComponent`
  - `engine/modules/translation.LanguageKey`
  - `engine/modules/translation.NewLanguage`
  - `engine/modules/translation.Service`
  - `engine/modules/translation.SetLanguageEvent`
  - `engine/modules/translation.Translation`
  - `engine/modules/translation.Word`
  - `engine/modules/translation.WordKey`

### Third Party
- `github.com/ogiusek/events`
- `github.com/ogiusek/ioc/v2`