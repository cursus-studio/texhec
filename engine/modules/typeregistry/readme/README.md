# typeregistry
## Architecture
groups many generic modules into one

## Lines of code
```
github.com/AlDanial/cloc
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Go                               2             10              1             68
-------------------------------------------------------------------------------
SUM:                             2             10              1             68
-------------------------------------------------------------------------------
```
## Dependencies
`engine/modules/codec/pkg`:
  - `engine/modules/codec/pkg.PkgT`

`engine/modules/feature/pkg`:
  - `engine/modules/feature/pkg.FeatureComponentPkg`

`engine/modules/netsync/pkg`:
  - `engine/modules/netsync/pkg.ComponentPkg`
  - `engine/modules/netsync/pkg.EventPkg`

`engine/modules/prototype/pkg`:
  - `engine/modules/prototype/pkg.PkgT`

`engine/modules/smooth/pkg`:
  - `engine/modules/smooth/pkg.IgnorePkgT`
  - `engine/modules/smooth/pkg.PkgT`

`engine/modules/transition/pkg`:
  - `engine/modules/transition/pkg.PkgT`

### Third Party
- `github.com/ogiusek/ioc/v2`