package internal

import (
	"engine"
	"engine/modules/ecs"
	"engine/modules/loop"
	"engine/modules/smooth"

	"github.com/ogiusek/events"
	"github.com/ogiusek/ioc/v2"
)

type Service interface {
	smooth.Service
	RegisterIgnoreEvent(start func(func()))
}

type service struct {
	engine.EngineWorld `inject:""`
	listen             []func(func())
	isSmoothed         bool
}

func NewService(c ioc.Dic) Service {
	s := ioc.GetServices[*service](c)
	s.isSmoothed = true
	return s
}

func (s *service) Start() ecs.SystemRegister {
	return ecs.NewSystemRegister(func() error {
		events.Listen(s.EventsBuilder(), func(tick loop.TickEvent) {
			events.Emit(s.Events(), FirstEvent(tick))
			s.isSmoothed = false
		})
		for _, listen := range s.listen {
			listen(func() {
				s.isSmoothed = false
			})
		}
		return nil
	})
}
func (s *service) Stop() ecs.SystemRegister {
	return ecs.NewSystemRegister(func() error {
		events.Listen(s.EventsBuilder(), func(tick loop.TickEvent) {
			s.isSmoothed = true
			events.Emit(s.Events(), LastEvent(tick))
		})
		for _, listen := range s.listen {
			listen(func() {
				s.isSmoothed = true
			})
		}
		return nil
	})
}

func (s *service) RegisterIgnoreEvent(listen func(func())) {
	s.listen = append(s.listen, listen)
}
func (s *service) IsDuringSmooth() bool { return s.isSmoothed }
