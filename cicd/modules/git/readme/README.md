# git
## Architecture
responsible for git integration

## Lines of code
```
github.com/AlDanial/cloc
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Go                               5             45              5            267
-------------------------------------------------------------------------------
SUM:                             5             45              5            267
-------------------------------------------------------------------------------
```
## Dependencies
`cicd/modules/git`:
  - `cicd/modules/git.Error`
  - `cicd/modules/git.Failure`
  - `cicd/modules/git.Pending`
  - `cicd/modules/git.Service`
  - `cicd/modules/git.State`
  - `cicd/modules/git.Success`

`cicd/world`:
  - `cicd/world.CICDWorld`

### Third Party
- `github.com/google/go-github/v60/github`
- `github.com/ogiusek/ioc/v2`
- `golang.org/x/oauth2`