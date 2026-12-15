package winpkg

import (
	"core/game"
	"core/modules/win"
	"core/modules/win/internal"
	"engine/modules/ecs"
	"engine/modules/entityregistry"
	netsyncpkg "engine/modules/netsync/pkg"
	typeregistrypkg "engine/modules/typeregistry/pkg"

	"github.com/ogiusek/ioc/v2"
)

var Pkg = ioc.NewPkg(func(b ioc.Builder) {
	pkgs := []ioc.Pkg{
		typeregistrypkg.PkgT[win.BrainComponent],
		typeregistrypkg.PkgT[win.PlayerBrainComponent],

		netsyncpkg.ComponentPkg[win.PlayerBrainComponent],
	}
	for _, pkg := range pkgs {
		pkg(b)
	}
	ioc.Register(b, internal.NewService)

	ioc.Wrap(b, func(c ioc.Dic, b entityregistry.Service) {
		world := ioc.Get[game.GameWorld](c)
		b.Register("brain", func(entity ecs.EntityID, structTagValue string) {
			world.Win().Brain().Set(entity, win.NewBrain())
		})
	})
})
