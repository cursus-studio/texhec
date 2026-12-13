package pathfindpkg

import (
	"core/game"
	"core/modules/actions"
	"core/modules/pathfind"
	"core/modules/pathfind/internal"
	"engine/modules/ecs"
	"engine/modules/entityregistry"
	featurepkg "engine/modules/feature/pkg"
	gridpkg "engine/modules/grid/pkg"
	netsyncpkg "engine/modules/netsync/pkg"
	relationpkg "engine/modules/relation/pkg"
	typeregistrypkg "engine/modules/typeregistry/pkg"
	"time"

	"github.com/ogiusek/ioc/v2"
)

var Pkg = ioc.NewPkg(func(b ioc.Builder) {
	pkgs := []ioc.Pkg{
		typeregistrypkg.PkgT[pathfind.NextTileTargetComponent],
		typeregistrypkg.PkgT[pathfind.TargetComponent],
		typeregistrypkg.PkgT[pathfind.SpeedComponent],

		typeregistrypkg.PkgT[pathfind.FindPathEvent],

		featurepkg.FeatureComponentPkg[pathfind.TargetComponent],

		netsyncpkg.ComponentPkg[pathfind.NextTileTargetComponent],
		netsyncpkg.ComponentPkg[pathfind.TargetComponent],
		netsyncpkg.EventPkg[pathfind.FindPathEvent],

		relationpkg.MapRelationPkg(
			func(w ecs.World) ecs.DirtySet {
				set := ecs.NewDirtySet()
				arr := ecs.GetComponentArray[internal.ChunkObstructionComponent](w)
				arr.AddDirtySet(set)
				return set
			},
			func(w ecs.World) func(entity ecs.EntityID) (indexType internal.ChunkObstructionComponent, ok bool) {
				return ecs.GetComponentArray[internal.ChunkObstructionComponent](w).Get
			},
		),
		gridpkg.PkgT[internal.RegionFragment],
	}
	for _, pkg := range pkgs {
		pkg(b)
	}
	ioc.Register(b, func(c ioc.Dic) pathfind.Service {
		return internal.NewService(c)
	})
	ioc.Wrap(b, func(c ioc.Dic, config featurepkg.Config) {
		f := featurepkg.RegisterFeature[pathfind.FindPathEvent](config)
		featurepkg.RegisterRuleToField(config, f, actions.NewOwnRule(&f, &f.PlayerContext, &f.Entity))
		featurepkg.RegisterRuleToField(config, f, actions.NewCanMoveRule(&f, &f.Entity))
		featurepkg.RegisterRuleToField(config, f, actions.NewCanMoveToRule(&f, &f.Entity, &f.Coords))
	})

	ioc.Wrap(b, func(c ioc.Dic, b entityregistry.Service) {
		world := ioc.Get[game.GameWorld](c)
		b.Register("speed", func(entity ecs.EntityID, structTagValue string) {
			v, err := time.ParseDuration(structTagValue)
			if err != nil {
				world.Logger().Log(err)
				return
			}
			world.Pathfind().Speed().Set(entity, pathfind.NewSpeed(v))
		})
	})
})
