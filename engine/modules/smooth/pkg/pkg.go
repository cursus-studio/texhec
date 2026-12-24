package smoothpkg

import (
	"engine"
	"engine/modules/smooth"
	"engine/modules/smooth/internal"

	"github.com/ogiusek/events"
	"github.com/ogiusek/ioc/v2"
)

var Pkg = ioc.NewPkg(func(b ioc.Builder) {
	ioc.Register(b, func(c ioc.Dic) internal.Service { return internal.NewService(c) })
	ioc.Register(b, func(c ioc.Dic) smooth.Service { return ioc.Get[internal.Service](c) })
})

// func PkgT[Component smooth.SmoothConstraint[Component]](b ioc.Builder) {
func PkgT[Component any](b ioc.Builder) {
	var zero Component
	_ = any(zero).(smooth.SmoothConstraint[Component])
	ioc.Register(b, func(c ioc.Dic) *internal.ServiceT[Component] {
		return internal.NewServiceT[Component](c)
	})
	ioc.Wrap(b, func(c ioc.Dic, _ smooth.Service) {
		internal.NewSystems[Component](c)
	})
	ioc.Register(b, func(c ioc.Dic) smooth.ServiceT[Component] {
		return ioc.Get[*internal.ServiceT[Component]](c)
	})
}

func IgnorePkgT[Event any](b ioc.Builder) {
	ioc.Wrap(b, func(c ioc.Dic, s internal.Service) {
		world := ioc.Get[engine.EngineWorld](c)
		s.RegisterIgnoreEvent(func(f func()) {
			events.Listen(world.EventsBuilder(), func(Event) { f() })
		})
	})
}
