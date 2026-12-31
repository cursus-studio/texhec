package internal

import (
	"engine"
	"engine/modules/ecs"
	"engine/modules/loop"
	"engine/modules/record"
	"engine/modules/transition"

	"github.com/ogiusek/events"
	"github.com/ogiusek/ioc/v2"
)

// type ServiceT[Component smooth.SmoothConstraint[Component]] struct {
type ServiceT[Component any] struct {
	engine.EngineWorld `inject:""`
	recordingID        record.RecordingID
	config             record.Config

	componentArray ecs.ComponentArray[Component]
	lerpArray      ecs.ComponentArray[transition.TransitionComponent[Component]]
}

// func NewServiceT[Component smooth.SmoothConstraint[Component]](c ioc.Dic) *Service[Component] {
func NewServiceT[Component any](c ioc.Dic) *ServiceT[Component] {
	config := record.NewConfig()
	record.AddToConfig[Component](config)

	s := ioc.GetServices[*ServiceT[Component]](c)

	s.recordingID = 0
	s.config = config
	s.componentArray = ecs.GetComponentArray[Component](s.World())
	s.lerpArray = ecs.GetComponentArray[transition.TransitionComponent[Component]](s.World())
	return s
}

// type system[Component smooth.SmoothConstraint[Component]] struct {
type system[Component any] struct {
	engine.EngineWorld `inject:""`
	Service            *ServiceT[Component] `inject:""`
}

type FirstEvent loop.TickEvent
type LastEvent loop.TickEvent

func (s *system[Component]) First(event FirstEvent) {
	for _, entity := range s.Service.lerpArray.GetEntities() {
		lerp, ok := s.Service.lerpArray.Get(entity)
		if !ok {
			continue
		}
		if lerp.Duration != event.Delta {
			continue
		}
		s.Service.lerpArray.Remove(entity)
		s.Service.componentArray.Set(entity, lerp.To)
	}

	s.Service.recordingID = s.Record().StartBackwardsRecording(s.Service.config)
}

func (s *system[Component]) Last(event LastEvent) {
	r, ok := s.Record().Stop(s.Service.recordingID)
	if !ok {
		return
	}
	for _, entity := range r.Entities.GetIndices() {
		beforeComponents, ok := r.Entities.Get(entity)
		if !ok || beforeComponents == nil {
			continue
		}
		before, ok := beforeComponents[0].Value.(Component)
		if !ok {
			continue
		}
		after, ok := s.Service.componentArray.Get(entity)
		if !ok {
			continue
		}

		s.Service.lerpArray.Set(entity, transition.NewTransition(before, after, event.Delta))
		s.Service.componentArray.Set(entity, before)
	}
}

// func NewSystems[Component smooth.SmoothConstraint[Component]](c ioc.Dic) {
func NewSystems[Component any](c ioc.Dic) {
	s := ioc.GetServices[*system[Component]](c)
	events.Listen(s.EventsBuilder(), s.First)
	events.Listen(s.EventsBuilder(), s.Last)
}
