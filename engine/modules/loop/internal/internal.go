package internal

import (
	"engine"
	"engine/modules/ecs"
	"engine/modules/loop"
	"engine/modules/uuid"
	"slices"
	"time"

	"github.com/ogiusek/events"
	"github.com/ogiusek/ioc/v2"
)

type LastTickComponent struct {
	UnixNano int64
}

func NewLastTick(unixNano int64) LastTickComponent {
	return LastTickComponent{unixNano}
}

//

type service struct {
	engine.EngineWorld `inject:""`
	emitOnFrameArray   ecs.ComponentArray[loop.EmitOnFrameComponent]
	emitOnTickArray    ecs.ComponentArray[loop.EmitOnTickComponent]
	lastTick           ecs.ComponentArray[LastTickComponent]
	Running            bool

	TickDuration,
	FrameDuration time.Duration

	LastFrameTime time.Time

	Ticker *time.Ticker
}

func NewService(c ioc.Dic) loop.Service {
	s := ioc.GetServices[*service](c)
	s.emitOnFrameArray = ecs.GetComponentArray[loop.EmitOnFrameComponent](s.World())
	s.emitOnTickArray = ecs.GetComponentArray[loop.EmitOnTickComponent](s.World())
	s.lastTick = ecs.GetComponentArray[LastTickComponent](s.World())
	s.Running = false

	// TickDuration is initialized lazily
	// FrameDuration is initalized lazily

	// LastFrameTime is initialized lazily

	s.Ticker = nil

	return s
}

func (s *service) Register() error {
	events.Listen(s.EventsBuilder(), func(loop.StopEvent) {
		s.Running = false
	})

	uuid := uuid.NewUUID(s.UUID().NewDeterministicUUID([]byte("loop.LastTickComponent")))
	events.Listen(s.EventsBuilder(), func(loop.TickEvent) {
		entity, lastTick, ok := s.lastTick.GetSingleton()
		if !ok {
			entity = s.World().NewEntity()
		}
		lastTick.UnixNano = time.Unix(0, lastTick.UnixNano).Add(s.TickDuration).UnixNano()
		s.UUID().UUID().Set(entity, uuid)
		s.lastTick.Set(entity, lastTick)
	})
	events.Listen(s.EventsBuilder(), func(loop.UndoTickEvent) {
		entity, lastTick, ok := s.lastTick.GetSingleton()
		if !ok {
			entity = s.World().NewEntity()
		}
		lastTick.UnixNano = time.Unix(0, lastTick.UnixNano).Add(-s.TickDuration).UnixNano()
		s.UUID().UUID().Set(entity, uuid)
		s.lastTick.Set(entity, lastTick)
	})

	//

	// emit proper event on tick/frame
	events.Listen(s.EventsBuilder(), func(loop.FrameEvent) {
		arr := slices.Clone(s.emitOnFrameArray.GetEntities())
		for _, entity := range arr {
			if comp, ok := s.emitOnFrameArray.Get(entity); ok {
				events.EmitAny(s.Events(), comp.Event)
			}
			s.World().RemoveEntity(entity)
		}
	})
	events.Listen(s.EventsBuilder(), func(loop.TickEvent) {
		arr := slices.Clone(s.emitOnTickArray.GetEntities())
		for _, entity := range arr {
			if comp, ok := s.emitOnTickArray.Get(entity); ok {
				events.EmitAny(s.Events(), comp.Event)
			}
			s.World().RemoveEntity(entity)
		}
	})
	events.Listen(s.EventsBuilder(), func(event loop.EmitOnFrameEvent) { s.EmitOnFrame(event.Event) })
	events.Listen(s.EventsBuilder(), func(event loop.EmitOnTickEvent) { s.EmitOnTick(event.Event) })

	//

	events.Listen(s.EventsBuilder(), s.Configure)

	return nil
}

func (s *service) Run(e loop.ConfigureEvent) {
	s.Configure(e)
	if s.Running {
		return
	}

	s.Running = true
	s.LastFrameTime = s.Clock().Now()

	for s.Running {
		<-s.Ticker.C
		currentTime := s.Clock().Now()

		delta := currentTime.Sub(s.LastFrameTime)
		s.LastFrameTime = currentTime

		frameEvent := loop.FrameEvent{Delta: delta}
		for _, lastTick, _ := s.lastTick.GetSingleton(); lastTick.UnixNano <= s.Clock().Now().Add(-s.TickDuration).UnixNano(); _, lastTick, _ = s.lastTick.GetSingleton() {
			events.Emit(s.Events(), loop.TickEvent{Delta: s.TickDuration})
		}
		events.Emit(s.Events(), frameEvent)
	}
}

func (s *service) Stop() { events.Emit(s.Events(), loop.StopEvent{}) }
func (s *service) Configure(e loop.ConfigureEvent) {
	s.TickDuration = time.Second / time.Duration(e.TPS)
	s.FrameDuration = time.Second / time.Duration(e.FPS)

	now := s.Clock().Now()

	tickTime := now.Add(-now.Sub(now.Truncate(s.TickDuration)))
	entity, lastTick, ok := s.lastTick.GetSingleton()
	if !ok {
		entity = s.World().NewEntity()
	}
	lastTick.UnixNano = tickTime.UnixNano()
	s.lastTick.Set(entity, lastTick)

	prev := s.Ticker
	s.Ticker = time.NewTicker(s.FrameDuration)
	if prev != nil {
		prev.Stop()
	}
}

func (s *service) Stats() loop.Stats { return s }

// stats interface
func (s *service) FrameBudget() time.Duration {
	return s.FrameDuration
}
func (s *service) FrameBudgetLeft() time.Duration {
	return max(0, s.LastFrameTime.Add(s.FrameDuration).Sub(s.Clock().Now()))
}

func (s *service) TickBudget() time.Duration { return s.TickDuration }

func (s *service) EmitOnFrame(event any) {
	entity := s.World().NewEntity()
	s.emitOnFrameArray.Set(entity, loop.EmitOnFrameComponent{Event: event})
}
func (s *service) EmitOnTick(event any) {
	entity := s.World().NewEntity()
	s.emitOnTickArray.Set(entity, loop.EmitOnTickComponent{Event: event})
}
