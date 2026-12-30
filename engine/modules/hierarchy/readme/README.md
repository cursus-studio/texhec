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
BenchmarkChildren_1-8                          	208601995	         5.659 ns/op
BenchmarkChildren_10-8                         	217977777	         5.528 ns/op
BenchmarkChildren_100-8                        	212842276	         5.575 ns/op
BenchmarkFlatChildren_1_1-8                    	170691616	         7.007 ns/op
BenchmarkFlatChildren_10_10-8                  	171696477	         7.048 ns/op
BenchmarkAddChildToParentWithGrandParent-8     	 6560616	       192.8 ns/op
BenchmarkAddChildToParentWith5GrandParents-8   	 5968395	       176.8 ns/op
BenchmarkRemoveChild-8                         	   91335	    100842 ns/op
BenchmarkRemoveParentWith1Children-8           	   48573	     23188 ns/op
BenchmarkRemoveParentWith100Children-8         	    4584	    223308 ns/op
PASS
ok  	engine/modules/hierarchy/test	21.380s
```
## Lines of code
```
github.com/AlDanial/cloc
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Go                              10            149             35            724
-------------------------------------------------------------------------------
SUM:                            10            149             35            724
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