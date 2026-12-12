package settingsscene

import (
	"core/game"
	"core/modules/settings"
	"core/modules/ui"
	"engine/modules/camera"
	"engine/modules/ecs"
	"engine/modules/groups"
	"engine/modules/layout"
	"engine/modules/text"
	"engine/modules/transform"

	"github.com/ogiusek/events"
	"github.com/ogiusek/ioc/v2"
)

var Pkg = ioc.NewPkg(func(b ioc.Builder) {
	ioc.Register(b, func(c ioc.Dic) game.SettingsBuilder {
		world := ioc.Get[game.GameWorld](c)
		return func(sceneParent ecs.EntityID) {
			world.Ui().AddBgCamera(sceneParent)

			cameraEntity := world.World().NewEntity()
			world.Hierarchy().SetParent(cameraEntity, sceneParent)
			world.Groups().Groups().Set(cameraEntity, groups.DefaultGroups())
			world.Camera().Ortho().Set(cameraEntity, camera.NewOrtho(-1000, +1000))
			world.Ui().CursorCamera().Set(cameraEntity, ui.CursorCameraComponent{})

			signature := world.World().NewEntity()
			world.Hierarchy().SetParent(signature, cameraEntity)
			world.Transform().Pos().Set(signature, transform.NewPos(5, 5, 0))
			world.Transform().Size().Set(signature, transform.NewSize(100, 50, 1))
			world.Transform().PivotPoint().Set(signature, transform.NewPivotPoint(0, .5, .5))
			world.Transform().Inherit().Set(signature, transform.NewInherit(transform.RelativePos))
			world.Transform().ParentPivotPoint().Set(signature, transform.NewParentPivotPoint(0, 0, .5))

			msg := world.Translation().GetTranslation(world.Definitions().Translations().Settings)
			world.Text().Content().Set(signature, text.NewText(msg))
			world.Text().FontSize().Set(signature, text.NewFontSize(32))
			world.Text().Break().Set(signature, text.NewBreak(text.BreakNone))

			buttonArea := world.World().NewEntity()
			world.Transform().Size().Set(buttonArea, transform.NewSize(500, 200, 1))
			world.Groups().InheritGroups(buttonArea)
			world.Hierarchy().SetParent(buttonArea, cameraEntity)
			world.Transform().Inherit().Set(buttonArea, transform.NewInherit(transform.RelativePos))

			world.Layout().Order().Set(buttonArea, layout.NewOrder(layout.OrderVectical))
			world.Layout().Align().Set(buttonArea, layout.NewAlign(.5, .5))
			world.Layout().Gap().Set(buttonArea, layout.NewGap(10))

			events.Emit(world.Events(), settings.EnterSettingsForParentEvent{Parent: buttonArea})
		}
	})
})
