# projectfs
## Architecture
responsible for accessing project file structure and project specific directories

## Lines of code
```
github.com/AlDanial/cloc
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Go                               5             45             11            307
-------------------------------------------------------------------------------
SUM:                             5             45             11            307
-------------------------------------------------------------------------------
```
## Dependencies
`cicd/modules/projectfs`:
  - `cicd/modules/projectfs.File`
  - `cicd/modules/projectfs.Linux`
  - `cicd/modules/projectfs.NewFile`
  - `cicd/modules/projectfs.Service`
  - `cicd/modules/projectfs.Windows`

`cicd/world`:
  - `cicd/world.CICDWorld`

`engine/modules/datastructures`:
  - `engine/modules/datastructures.NewSet`

### Third Party
- `github.com/ogiusek/ioc/v2`