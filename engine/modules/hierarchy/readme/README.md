# hierarchy
## Architecture
defines child-parent relationship.
this is one of core modules on which relies most of the engine.

service stores separate relation cache and updates it on changes to the hierarchy.
this allows us to have O(1) access time to children and parents

## Benchmarks
```
$ go test ./... -bench=.
goos: linux
goarch: amd64
pkg: engine/modules/hierarchy/test
cpu: Intel(R) Core(TM) i5-8350U CPU @ 1.70GHz
BenchmarkChildren_1-8                          	220916876	         5.529 ns/op
BenchmarkChildren_10-8                         	219282109	         5.422 ns/op
BenchmarkChildren_100-8                        	217110837	         5.514 ns/op
BenchmarkFlatChildren_1_1-8                    	193696632	         6.212 ns/op
BenchmarkFlatChildren_10_10-8                  	187740724	         6.367 ns/op
BenchmarkAddChildToParentWithGrandParent-8     	 6440296	       178.8 ns/op
BenchmarkAddChildToParentWith5GrandParents-8   	 6191734	       178.7 ns/op
BenchmarkRemoveChild-8                         	  100779	    108945 ns/op
BenchmarkRemoveParentWith1Children-8           	   75751	     15154 ns/op
BenchmarkRemoveParentWith100Children-8         	   10000	    118493 ns/op
PASS
ok  	engine/modules/hierarchy/test	24.116s
```
## Lines of code
```
github.com/AlDanial/cloc
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Go                               9            126             22            585
-------------------------------------------------------------------------------
SUM:                             9            126             22            585
-------------------------------------------------------------------------------
```
## Dependencies
`engine`:
  - `engine.EngineWorld`
  - `engine.Hierarchy`
  - `engine.World`

`engine/modules/datastructures`:
  - `engine/modules/datastructures.NewSparseArray`
  - `engine/modules/datastructures.NewSparseSetWithPaging`
  - `engine/modules/datastructures.SparseArray`
  - `engine/modules/datastructures.SparseSet`
  - `engine/modules/datastructures.SparseSetReader`

`engine/modules/ecs`:
  - `engine/modules/ecs.ComponentArray`
  - `engine/modules/ecs.EntityID`
  - `engine/modules/ecs.GetComponentArray`
  - `engine/modules/ecs.NewDirtySet`
  - `engine/modules/ecs.World`

`engine/modules/hierarchy`:
  - `engine/modules/hierarchy.Children`
  - `engine/modules/hierarchy.GetParent`
  - `engine/modules/hierarchy.InheritComponent`
  - `engine/modules/hierarchy.NewParent`
  - `engine/modules/hierarchy.Parent`
  - `engine/modules/hierarchy.ParentComponent`
  - `engine/modules/hierarchy.Service`
  - `engine/modules/hierarchy.ServiceT`

`engine/modules/typeregistry/pkg`:
  - `engine/modules/typeregistry/pkg.PkgT`

`engine/pkg`:
  - `engine/pkg.Pkg`

### Third Party
- `github.com/ogiusek/ioc/v2`