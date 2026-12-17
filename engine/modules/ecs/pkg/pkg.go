package ecspkg

import (
	"engine/modules/ecs"
	"engine/modules/ecs/internal/ecstypes"

	"github.com/ogiusek/events"
	"github.com/ogiusek/ioc/v2"
)

var Pkg = ioc.NewPkg(func(b ioc.Builder) {
	ioc.Register(b, func(c ioc.Dic) ecs.World {
		return ecs.NewWorld()
	})
	ioc.Wrap(b, func(c ioc.Dic, b events.Builder) {
		world := ioc.Get[ecs.World](c)
		events.Listen(b, func(e ecstypes.RemoveEntityEvent) {
			world.RemoveEntity(e.Entity)
		})
	})
})
