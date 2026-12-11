package prediction_test

import (
	"engine"
	"engine/modules/ecs"
	"engine/modules/netsync"
	"engine/modules/netsync/internal/prediction"
	netsyncpkg "engine/modules/netsync/pkg"
	"engine/modules/record"
	enginepkg "engine/pkg"
	"regexp"
	"slices"
	"testing"

	"github.com/ogiusek/events"
	"github.com/ogiusek/ioc/v2"
)

var MaxPredictions uint8 = 5

type ValueComponent struct {
	Value Component
}
type Op1Event struct{}
type Op2Event struct{}
type TickEvent struct{}

func NewValue(value Component) ValueComponent { return ValueComponent{value} }

func (c ValueComponent) Op1() ValueComponent  { return NewValue(c.Value.Op1()) }
func (c ValueComponent) Op2() ValueComponent  { return NewValue(c.Value.Op2()) }
func (c ValueComponent) Tick() ValueComponent { return NewValue(c.Value.Tick()) }

//

type World struct {
	engine.EngineWorld `inject:""`
	Prediction         prediction.Service   `inject:""`
	PredictionID       prediction.IDService `inject:""`
	T                  *testing.T

	componentArray ecs.ComponentArray[ValueComponent]
}

func (w World) AssertSuccess(err error) {
	w.T.Helper()
	if err == nil {
		return
	}
	w.T.Fatalf("unexpected error: %v", err)
}

type Component string
type Queued int
type Flushed []prediction.Event

var componentSanitizeRegex = regexp.MustCompile(`[^1-3]+`)

func (c Component) Sanitize() Component {
	return Component(componentSanitizeRegex.ReplaceAllString(string(c), ""))
}
func (c Component) Op1() Component  { return c.Sanitize() + "1" }
func (c Component) Op2() Component  { return c.Sanitize() + "2" }
func (c Component) Tick() Component { return c.Sanitize() + "3" }

func (w World) AssertWorldState(expectedValue Component, expectedQueued Queued, expectedFlushed Flushed) []prediction.ClientEventID {
	w.T.Helper()
	w.AssertState(NewValue(expectedValue))
	w.AssertQueued(int(expectedQueued))
	return w.AssertFlushed(expectedFlushed...)
}
func (w World) AssertState(expected ValueComponent) {
	w.T.Helper()
	comp := w.GetComp()
	if comp != expected {
		w.T.Fatalf("unexpected state. expected %v and got %v", expected, comp)
	}
}
func (w World) AssertQueued(n int) {
	w.T.Helper()
	queued := w.Prediction.QueuedPredictions()
	if n != queued {
		w.T.Fatalf("queued unexpected predictions. queued %v and expected %v", queued, n)
	}
}
func (w World) AssertFlushed(events ...prediction.Event) []prediction.ClientEventID {
	w.T.Helper()
	newPredictions := w.Prediction.FlushNewPredictions()
	var flushedIDs []prediction.ClientEventID
	var flushedEvents []prediction.Event
	for _, prediction := range newPredictions {
		flushedIDs = append(flushedIDs, prediction.ID)
		flushedEvents = append(flushedEvents, prediction.Event)
	}

	if !slices.Equal(flushedEvents, events) {
		w.T.Fatalf("unexpected events got flushed. expected %v to be flushed but got %v", events, flushedEvents)
	}
	return flushedIDs
}

func (w World) GetEntity() ecs.EntityID {
	if len(w.componentArray.GetEntities()) == 1 {
		return w.componentArray.GetEntities()[0]
	}
	for _, entity := range slices.Clone(w.componentArray.GetEntities()) {
		w.componentArray.Remove(entity)
	}
	entity := w.World().NewEntity()
	w.componentArray.Set(entity, NewValue(""))
	return entity
}
func (w World) GetComp() ValueComponent {
	entity := w.GetEntity()
	comp, _ := w.componentArray.Get(entity)
	return comp
}

var Pkg = ioc.NewPkgT(func(b ioc.Builder, t *testing.T) {
	ioc.Wrap(b, func(c ioc.Dic, config netsyncpkg.Config) {
		record.AddToConfig[ValueComponent](config.RecordConfig())
		netsyncpkg.AddEvent[Op1Event](config)
		netsyncpkg.AddEvent[Op2Event](config)
		netsyncpkg.AddTickEvent[TickEvent](config)
		config.SetMaxPredictions(MaxPredictions)
	})
	ioc.Register(b, func(c ioc.Dic) World {
		w := ioc.GetServices[World](c)
		w.T = t
		w.componentArray = ecs.GetComponentArray[ValueComponent](w.World())

		// enables predictions
		w.NetSync().Server().Set(w.World().NewEntity(), netsync.ServerComponent{})

		w.AssertSuccess(w.NetSync().Start().Register())
		events.Listen(w.EventsBuilder(), func(Op1Event) {
			entity := w.GetEntity()
			comp, _ := w.componentArray.Get(entity)
			w.componentArray.Set(entity, comp.Op1())
		})
		events.Listen(w.EventsBuilder(), func(Op2Event) {
			entity := w.GetEntity()
			comp, _ := w.componentArray.Get(entity)
			w.componentArray.Set(entity, comp.Op2())
		})
		events.Listen(w.EventsBuilder(), func(TickEvent) {
			entity := w.GetEntity()
			comp, _ := w.componentArray.Get(entity)
			w.componentArray.Set(entity, comp.Tick())
		})
		w.AssertSuccess(w.NetSync().Stop().Register())
		return w
	})
})

//

func NewWorld(t *testing.T) World {
	c := ioc.NewContainer(enginepkg.Pkg, Pkg(t))
	return ioc.Get[World](c)
}
