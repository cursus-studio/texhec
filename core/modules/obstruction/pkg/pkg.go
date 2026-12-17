package obstructionpkg

import (
	"core/game"
	"core/modules/definitions"
	"core/modules/obstruction"
	"core/modules/obstruction/internal/service"
	"core/modules/tile"
	"engine/modules/ecs"
	"engine/modules/entityregistry"
	gridpkg "engine/modules/grid/pkg"
	typeregistrypkg "engine/modules/typeregistry/pkg"
	"strings"

	"github.com/ogiusek/ioc/v2"
)

var Pkg = ioc.NewPkg(func(b ioc.Builder) {
	pkgs := []ioc.Pkg{
		gridpkg.PkgT[obstruction.Obstruction],

		typeregistrypkg.PkgT[obstruction.ObstructionComponent](),
		typeregistrypkg.PkgT[obstruction.DeployedComponent](typeregistrypkg.NetSyncFlag),
	}
	for _, pkg := range pkgs {
		pkg(b)
	}

	ioc.Register(b, func(c ioc.Dic) obstruction.Service {
		return service.NewService(c)
	})

	ioc.Wrap(b, func(c ioc.Dic, b entityregistry.Service) {
		world := ioc.Get[game.GameWorld](c)
		b.Register("obstruction", func(entity ecs.EntityID, structTagValue string) {
			var obstructionVal obstruction.Obstruction
			if strings.Contains(structTagValue, "water") {
				obstructionVal |= definitions.WaterObstruction
			}
			if strings.Contains(structTagValue, "lowland") {
				obstructionVal |= definitions.LowlandObstruction
			}
			if strings.Contains(structTagValue, "air") {
				obstructionVal |= definitions.AirspaceObstruction
			}
			world.Obstruction().Obstrucion().Set(entity, obstruction.NewObstruction(obstructionVal))
			layer := definitions.ObjectLayer
			layer += tile.Coord(obstructionVal) / tile.Coord(^obstruction.Obstruction(0))
			world.Tile().Layer().Set(entity, tile.NewLayer(layer))
		})
	})
})
