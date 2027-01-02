package test

import (
	"engine"
	"engine/modules/assets"
	"engine/modules/collider"
	"engine/modules/ecs"
	"engine/modules/transform"
	enginepkg "engine/pkg"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/ogiusek/ioc/v2"
)

type Setup struct {
	engine.EngineWorld `inject:""`
	SquareCollider     ecs.EntityID
	// each size is (100, 100, 1)
	// pos is (0, 0) (50, 50) (100, 100)
	// we expect E1 and E3 to do not collide
	E1, E2, E3 ecs.EntityID
}

func NewSetup() Setup {
	c := ioc.NewContainer(
		enginepkg.Pkg,
	)
	s := ioc.GetServices[Setup](c)

	asset := collider.NewColliderAsset(
		[]collider.AABB{collider.NewAABB(mgl32.Vec3{-1, -1}, mgl32.Vec3{1, 1})},
		[]collider.Range{collider.NewRange(collider.Leaf, 0, 2)},
		[]collider.Polygon{
			collider.NewPolygon(mgl32.Vec3{-1, -1, 0}, mgl32.Vec3{+1, -1, 0}, [3]float32{-1, +1, 0}),
			collider.NewPolygon(mgl32.Vec3{+1, +1, 0}, mgl32.Vec3{+1, -1, 0}, [3]float32{-1, +1, 0}),
		})
	s.SquareCollider = s.World().NewEntity()
	s.Assets().Cache().Set(s.SquareCollider, assets.NewCache(asset))

	s.E1 = s.World().NewEntity()
	s.Collider().Collider().Set(s.E1, collider.NewCollider(s.SquareCollider))
	s.Transform().Pos().Set(s.E1, transform.NewPos(0, 0, 1))
	s.Transform().Size().Set(s.E1, transform.NewSize(100, 100, 1))

	s.E2 = s.World().NewEntity()
	s.Collider().Collider().Set(s.E2, collider.NewCollider(s.SquareCollider))
	s.Transform().Pos().Set(s.E2, transform.NewPos(50, 50, 1))
	s.Transform().Size().Set(s.E2, transform.NewSize(100, 100, 1))

	s.E3 = s.World().NewEntity()
	s.Collider().Collider().Set(s.E3, collider.NewCollider(s.SquareCollider))
	s.Transform().Pos().Set(s.E3, transform.NewPos(100, 100, 1))
	s.Transform().Size().Set(s.E3, transform.NewSize(100, 100, 1))

	return s
}
