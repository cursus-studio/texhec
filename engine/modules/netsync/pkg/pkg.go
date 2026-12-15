package netsyncpkg

import (
	"engine"
	codecpkg "engine/modules/codec/pkg"
	connectionpkg "engine/modules/connection/pkg"
	"engine/modules/ecs"
	"engine/modules/netsync"
	"engine/modules/netsync/internal/client"
	"engine/modules/netsync/internal/clienttypes"
	"engine/modules/netsync/internal/config"
	"engine/modules/netsync/internal/prediction"
	"engine/modules/netsync/internal/server"
	"engine/modules/netsync/internal/servertypes"
	"engine/modules/netsync/internal/service"
	"engine/modules/record"

	"github.com/ogiusek/ioc/v2"
)

var Pkg = ioc.NewPkg(func(b ioc.Builder) {
	pkgs := []ioc.Pkg{
		codecpkg.PkgT[clienttypes.ReconcileDTO],
		codecpkg.PkgT[clienttypes.PredictedEventDTO],

		codecpkg.PkgT[servertypes.ReconcileDTO],
		codecpkg.PkgT[servertypes.EventDTO],
		codecpkg.PkgT[servertypes.PredictionResponseDTO],

		connectionpkg.ParentPkg(func(c ioc.Dic) func(parent, conn ecs.EntityID, comp netsync.ClientsComponent) {
			s := ioc.Get[engine.EngineWorld](c)
			return func(parent, conn ecs.EntityID, comp netsync.ClientsComponent) {
				s.NetSync().Client().Set(conn, netsync.ClientComponent{})
			}
		}),
	}
	for _, pkg := range pkgs {
		pkg(b)
	}
	ioc.Register(b, func(c ioc.Dic) Config { return newConfig() })
	ioc.Register(b, func(c ioc.Dic) config.Config {
		return ioc.Get[Config](c).config
	})

	ioc.Register(b, func(c ioc.Dic) netsync.Service {
		return service.NewService(c)
	})

	ioc.Register(b, func(c ioc.Dic) prediction.Service {
		return prediction.NewService(c)
	})
	ioc.Register(b, func(c ioc.Dic) prediction.IDService { return prediction.NewEventIDService(c) })
	ioc.Register(b, func(c ioc.Dic) *server.Service { return server.NewService(c) })
	ioc.Register(b, func(c ioc.Dic) *client.Service { return client.NewService(c) })
})

func ComponentPkg[Component any](b ioc.Builder) {
	ioc.Wrap(b, func(c ioc.Dic, config Config) { record.AddToConfig[Component](config.RecordConfig()) })
}
func EventPkg[Event any](b ioc.Builder) {
	ioc.Wrap(b, func(c ioc.Dic, config Config) { AddEvent[Event](config) })
}
