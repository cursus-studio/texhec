package creditsscene

import (
	"core/game"
	"core/modules/definitions"
	"core/modules/ui"
	"engine/modules/camera"
	"engine/modules/collider"
	"engine/modules/drag"
	"engine/modules/ecs"
	"engine/modules/groups"
	"engine/modules/inputs"
	"engine/modules/render"
	"engine/modules/scene"
	"engine/modules/text"
	"engine/modules/transform"
	"strings"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/ogiusek/ioc/v2"
)

var Pkg = ioc.NewPkg(func(b ioc.Builder) {
	ioc.Register(b, func(c ioc.Dic) game.CreditsBuilder {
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

			msg := world.Translation().GetTranslation(world.Definitions().Translations().Credits)
			world.Text().Content().Set(signature, text.NewText(msg))
			world.Text().FontSize().Set(signature, text.NewFontSize(32))
			world.Text().Break().Set(signature, text.NewBreak(text.BreakNone))

			buttonArea := world.World().NewEntity()
			world.Hierarchy().SetParent(buttonArea, cameraEntity)
			world.Groups().InheritGroups(buttonArea)
			world.Transform().Pos().Set(buttonArea, transform.NewPos(0, 0, 1))
			world.Transform().Size().Set(buttonArea, transform.NewSize(500, 200, 1))
			world.Transform().Inherit().Set(buttonArea, transform.NewInherit(transform.RelativePos))

			draggable := world.World().NewEntity()
			world.Hierarchy().SetParent(draggable, cameraEntity)
			world.Transform().Pos().Set(draggable, transform.NewPos(0, 0, 2))
			world.Transform().Size().Set(draggable, transform.NewSize(50, 50, 1))
			world.Render().Color().Set(draggable, render.NewColor(mgl32.Vec4{0, 1, 0, 1}))
			world.Render().Mesh().Set(draggable, render.NewMesh(world.Definitions().Assets().SquareMesh))
			world.Render().Texture().Set(draggable, render.NewTexture(world.Definitions().Hud().Cursor))

			world.Collider().Collider().Set(draggable, collider.NewCollider(world.Definitions().Assets().SquareCollider))
			world.Inputs().Drag().Set(draggable, inputs.NewDragComponent(drag.NewDraggable(draggable)))

			dragMsg := world.Translation().GetTranslation(world.Definitions().Translations().DragMe)
			world.Text().Content().Set(draggable, text.NewText(strings.ToUpper(dragMsg)))
			world.Text().Align().Set(draggable, text.NewAlign(.5, .5))
			world.Text().FontSize().Set(draggable, text.NewFontSize(15))
			world.Text().Color().Set(draggable, text.NewColor(mgl32.Vec4{1, 0, 0, 1}))

			btn := world.Prototype().Clone(world.Definitions().Hud().Btn)
			world.Hierarchy().SetParent(btn, buttonArea)
			world.Transform().Size().Set(btn, transform.NewSize(500, 100, 1))
			world.Transform().ParentPivotPoint().Set(btn, transform.NewParentPivotPoint(.5, 0, .5))

			world.Inputs().LeftClick().Set(btn, inputs.NewLeftClick(scene.NewChangeSceneEvent(definitions.MainMenuID)))
			returnMsg := world.Translation().GetTranslation(world.Definitions().Translations().ReturnToMenu)
			world.Text().Content().Set(btn, text.NewText(strings.ToUpper(returnMsg)))
		}
	})
})
