package menuscene

import (
	"core/game"
	"core/modules/definitions"
	"core/modules/ui"
	"engine/modules/camera"
	"engine/modules/ecs"
	"engine/modules/groups"
	"engine/modules/inputs"
	"engine/modules/layout"
	"engine/modules/loop"
	"engine/modules/scene"
	"engine/modules/text"
	"engine/modules/transform"
	"engine/modules/translation"
	"strings"

	"github.com/ogiusek/ioc/v2"
)

var Pkg = ioc.NewPkg(func(b ioc.Builder) {
	ioc.Register(b, func(c ioc.Dic) game.MainMenuBuilder {
		world := ioc.Get[game.GameWorld](c)
		// usefull when there are leaking entities
		// events.Listen(world.EventsBuilder(), func(loop.TickEvent) {
		// 	arrays := world.World().GetAllArrays()
		// 	msg := &strings.Builder{}
		// 	for _, arr := range arrays {
		// 		fmt.Fprintf(msg, "%3d %v\n",
		// 			len(arr.GetEntities()),
		// 			arr.ComponentType().String(),
		// 		)
		// 	}
		// 	world.Logger().Info(errors.New(msg.String()))
		// })
		return func(sceneParent ecs.EntityID) {
			world.Ui().AddBgCamera(sceneParent)

			cameraEntity := world.World().NewEntity()
			world.Hierarchy().SetParent(cameraEntity, sceneParent)
			world.Groups().Groups().Set(cameraEntity, groups.DefaultGroups())
			world.Camera().Ortho().Set(cameraEntity, camera.NewOrtho(-1000, 1000))
			world.Ui().CursorCamera().Set(cameraEntity, ui.CursorCameraComponent{})

			signature := world.World().NewEntity()
			world.Hierarchy().SetParent(signature, cameraEntity)
			world.Transform().Pos().Set(signature, transform.NewPos(5, 5, 0))
			world.Transform().Size().Set(signature, transform.NewSize(100, 50, 1))
			world.Transform().PivotPoint().Set(signature, transform.NewPivotPoint(0, .5, .5))
			world.Transform().Inherit().Set(signature, transform.NewInherit(transform.RelativePos))
			world.Transform().ParentPivotPoint().Set(signature, transform.NewParentPivotPoint(0, 0, .5))

			msg := world.Translation().GetTranslation(world.Definitions().Translations().Menu)
			world.Text().Content().Set(signature, text.NewText(msg))
			world.Text().FontSize().Set(signature, text.NewFontSize(32))
			world.Text().Break().Set(signature, text.NewBreak(text.BreakNone))

			buttonArea := world.World().NewEntity()
			world.Hierarchy().SetParent(buttonArea, cameraEntity)
			world.Groups().InheritGroups(buttonArea)
			world.Transform().Pos().Set(buttonArea, transform.NewPos(0, 0, 1))
			world.Transform().Inherit().Set(buttonArea, transform.NewInherit(transform.RelativePos|transform.RelativeSizeX))

			world.Layout().Order().Set(buttonArea, layout.NewOrder(layout.OrderVectical))
			world.Layout().Align().Set(buttonArea, layout.NewAlign(.5, .5))
			world.Layout().Gap().Set(buttonArea, layout.NewGap(10))

			type Button struct {
				Word    translation.PhraseKey
				OnClick any
			}
			buttons := []Button{
				{world.Definitions().Translations().Play, scene.NewChangeSceneEvent(definitions.PlayID)},
				{world.Definitions().Translations().Settings, scene.NewChangeSceneEvent(definitions.SettingsID)},
				{world.Definitions().Translations().Credits, scene.NewChangeSceneEvent(definitions.CreditsID)},
				{world.Definitions().Translations().Exit, loop.NewStopEvent()},
			}

			for _, button := range buttons {
				btn := world.Prototype().Clone(world.Definitions().Hud().Btn)

				world.Hierarchy().SetParent(btn, buttonArea)
				world.Inputs().LeftClick().Set(btn, inputs.NewLeftClick(button.OnClick))
				msg := world.Translation().GetTranslation(button.Word)
				world.Text().Content().Set(btn, text.NewText(strings.ToUpper(msg)))
			}
		}
	})
})
