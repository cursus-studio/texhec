# translation
## Architecture
stores translations for multiple languages

## Lines of code
```
github.com/AlDanial/cloc
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Go                               3             33              6            140
Markdown                         1              0              0              1
-------------------------------------------------------------------------------
SUM:                             4             33              6            141
-------------------------------------------------------------------------------
```
## TODO
Add automatic translation to different languages and store all translation in a safe manner before compiling project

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
  - `engine/modules/translation.Phrase`
  - `engine/modules/translation.PhraseKey`
  - `engine/modules/translation.Service`
  - `engine/modules/translation.SetLanguageEvent`
  - `engine/modules/translation.Translation`
  - `engine/modules/translation.Word`

### Third Party
- `github.com/ogiusek/events`
- `github.com/ogiusek/ioc/v2`