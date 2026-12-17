package internal

import (
	"core/game"
	"core/modules/win"
	"engine/modules/delay"
	"engine/modules/ecs"
	"engine/modules/inputs"
	"engine/modules/render"
	"engine/modules/text"
	"engine/modules/transform"
	"engine/modules/transition"
	"fmt"
	"time"

	"github.com/ogiusek/events"
	"github.com/ogiusek/ioc/v2"
)

type service struct {
	game.GameWorld `inject:""`

	brain       ecs.ComponentArray[win.BrainComponent]
	playerBrain ecs.ComponentArray[win.PlayerBrainComponent]
}

func NewService(c ioc.Dic) win.Service {
	s := ioc.GetServices[*service](c)

	s.brain = ecs.GetComponentArray[win.BrainComponent](s.World())
	s.playerBrain = ecs.GetComponentArray[win.PlayerBrainComponent](s.World())

	s.Brain().OnUpsert(s.AddBrain)
	s.Brain().BeforeUnset(s.EliminateOwner)

	s.PlayerBrain().OnUpsert(s.AddPlayerBrain)

	return s
}

func (s *service) Register() error {
	// - on tick
	// - render model, won or lost and exit btn
	// - if there is only one owner for all units
	return nil
}

func (s *service) Brain() ecs.ComponentArray[win.BrainComponent]             { return s.brain }
func (s *service) PlayerBrain() ecs.ComponentArray[win.PlayerBrainComponent] { return s.playerBrain }

func (s *service) PlayersLeft() []ecs.EntityID { return s.PlayerBrain().GetEntities() }

func (s *service) AddPlayerBrain(player ecs.EntityID) {
	playerBrain, _ := s.PlayerBrain().Get(player)
	obj, ok := s.UUID().Entity(playerBrain.Brain)
	if !ok {
		return
	}
	s.Brain().Set(obj, win.NewBrain())
}
func (s *service) AddBrain(object ecs.EntityID) {
	objUUID, ok := s.UUID().UUID().Get(object)
	if !ok {
		return
	}
	owner, ok := s.Player().Owner().Get(object)
	if !ok {
		return
	}
	s.PlayerBrain().Set(owner, win.NewPlayerBrain(objUUID.ID))
}
func (s *service) EliminatePlayer(player ecs.EntityID) {
	s.PlayerBrain().Remove(player)
	playersLeft := s.PlayersLeft()
	if len(playersLeft) != 1 {
		return
	}
	// mark a winner
	winner := playersLeft[0]
	_, acts := s.Player().ActingPlayer().Get(winner)
	name, _ := s.Player().Name().Get(winner)

	// temporary way to display it
	type Button struct {
		text  string
		event any
	}
	btns := []Button{
		{text: fmt.Sprintf("%v won", name.Name)},
	}
	if acts {
		confettiEntity := s.World().NewEntity()

		duration := time.Second * 3
		s.Hierarchy().SetParent(confettiEntity, s.Ui().UiCamera().GetEntities()[0])
		s.Groups().InheritGroups(confettiEntity)
		s.Render().Mesh().Set(confettiEntity, render.NewMesh(s.Definitions().Assets().SquareMesh))
		s.Render().Texture().Set(confettiEntity, render.NewTexture(s.Definitions().Hud().Confetti))
		s.Transform().Inherit().Set(confettiEntity, transform.NewInherit(transform.RelativePos|transform.RelativeSizeXY))
		s.Transform().Size().Set(confettiEntity, transform.NewSize(1, 1, 1))

		events.Emit(s.Events(), transition.NewTransitionEvent(
			confettiEntity, render.NewTextureFrame(0), render.NewTextureFrame(1), duration))
		e := delay.NewDelayedEvent(ecs.NewRemoveEntityEvent(confettiEntity), duration)
		s.Logger().Info(fmt.Errorf("%T", e.Event.ApplyDelay(0)))
		s.Delay().Delay(delay.NewDelayedEvent(ecs.NewRemoveEntityEvent(confettiEntity), duration))
	}
	for _, p := range s.Ui().ShowMenu() {
		for _, btn := range btns {
			btnEntity := s.Prototype().Clone(s.Definitions().Hud().Btn)
			s.Inputs().LeftClick().Set(btnEntity, inputs.NewLeftClick(btn.event))
			s.Hierarchy().SetParent(btnEntity, p)
			s.Text().Content().Set(btnEntity, text.NewText(btn.text))
		}
	}
}
func (s *service) EliminateOwner(object ecs.EntityID) {
	owner, ok := s.Player().Owner().Get(object)
	if !ok {
		return
	}
	s.Win().EliminatePlayer(owner)
}
