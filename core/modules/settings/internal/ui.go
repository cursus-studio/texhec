package internal

import (
	"core/game"
	"core/modules/definitions"
	"core/modules/settings"
	"engine/modules/audio"
	"engine/modules/ecs"
	"engine/modules/inputs"
	"engine/modules/loop"
	"engine/modules/scene"
	"engine/modules/text"
	"engine/modules/transform"
	"engine/modules/translation"
	"strings"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/ogiusek/events"
	"github.com/ogiusek/ioc/v2"
)

// 1. settings text
// 2. quit button

type system struct {
	game.GameWorld `inject:""`
}

type temporaryToggleColorComponent struct{}

func NewSystem(c ioc.Dic) settings.Service {
	return ecs.NewSystemRegister(func() error {
		s := ioc.GetServices[system](c)

		events.ListenE(s.EventsBuilder(), func(event settings.EnterSettingsForParentEvent) error {
			return s.ListenRender(event.Parent)
		})
		events.Listen(s.EventsBuilder(), s.ListenOnTick)
		events.Listen(s.EventsBuilder(), func(settings.EnterSettingsEvent) {
			for _, p := range s.Ui().ShowMenu() {
				event := settings.EnterSettingsForParentEvent{Parent: p}
				events.Emit(s.Events(), event)
			}
		})

		return nil
	})
}

func (s *system) ListenOnTick(loop.TickEvent) {
	toggleArray := ecs.GetComponentArray[temporaryToggleColorComponent](s.World())
	for _, entity := range toggleArray.GetEntities() {
		color, ok := s.Render().Color().Get(entity)
		if !ok {
			color.Color = mgl32.Vec4{1, 1, 1, 1}
		}

		color.Color[1] = 1 - color.Color[1]
		color.Color[2] = 1 - color.Color[2]

		s.Render().Color().Set(entity, color)
	}

}

func (s *system) ListenRender(parent ecs.EntityID) error {
	// render
	// collider
	// click

	// changes
	labelEntity := s.World().NewEntity()
	s.Hierarchy().SetParent(labelEntity, parent)
	s.Groups().InheritGroups(labelEntity)

	s.Transform().Inherit().Set(labelEntity, transform.NewInherit(transform.RelativePos|transform.RelativeSizeX))
	s.Transform().Size().Set(labelEntity, transform.NewSize(1, 50, 1))

	msg := s.Translation().GetTranslation(s.Definitions().Translations().Settings)
	s.Text().Content().Set(labelEntity, text.NewText(strings.ToUpper(msg)))
	s.Text().FontSize().Set(labelEntity, text.NewFontSize(25))
	s.Text().Align().Set(labelEntity, text.NewAlign(.5, .5))

	//

	type Button struct {
		text  string
		event any
	}
	btns := []Button{
		{s.Translation().GetTranslation(s.Definitions().Translations().Shot), audio.NewPlayEvent(definitions.EffectChannel, s.Definitions().Assets().ExampleAudio)},
		{s.Translation().GetTranslation(s.Definitions().Translations().Pl), translation.NewSetLanguageEvent(s.Definitions().Translations().LangPl)},
		{s.Translation().GetTranslation(s.Definitions().Translations().Eng), translation.NewSetLanguageEvent(s.Definitions().Translations().LangEng)},
		{s.Translation().GetTranslation(s.Definitions().Translations().Exit), scene.NewChangeSceneEvent(definitions.MainMenuID)},
	}

	for _, btn := range btns {
		btnEntity := s.Prototype().Clone(s.Definitions().Hud().Btn)
		s.Hierarchy().SetParent(btnEntity, parent)

		ecs.GetComponentArray[temporaryToggleColorComponent](s.World()).Set(btnEntity, temporaryToggleColorComponent{})

		s.Text().Content().Set(btnEntity, text.NewText(btn.text))
		s.Inputs().LeftClick().Set(btnEntity, inputs.NewLeftClick(btn.event))
	}

	return nil
}
