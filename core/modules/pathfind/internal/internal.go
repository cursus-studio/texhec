package internal

import (
	"core/game"
	"core/modules/actions"
	"core/modules/obstruction"
	"core/modules/pathfind"
	"core/modules/tile"
	"engine/modules/ecs"
	"engine/modules/grid"
	"engine/modules/uuid"

	"github.com/ogiusek/events"
	"github.com/ogiusek/ioc/v2"
	"golang.org/x/exp/constraints"
)

type service struct {
	game.GameWorld `inject:""`
	*regionsService

	nextTileTarget ecs.ComponentArray[pathfind.NextTileTargetComponent]
	target         ecs.ComponentArray[pathfind.TargetComponent]
	speed          ecs.ComponentArray[pathfind.SpeedComponent]
}

func NewService(c ioc.Dic) pathfind.Service {
	s := ioc.GetServices[*service](c)
	s.regionsService = newRegionService(c)
	s.nextTileTarget = ecs.GetComponentArray[pathfind.NextTileTargetComponent](s.World())
	s.target = ecs.GetComponentArray[pathfind.TargetComponent](s.World())
	s.speed = ecs.GetComponentArray[pathfind.SpeedComponent](s.World())

	return s
}

func (s *service) Register() error {
	events.Listen(s.EventsBuilder(), s.FindPath)
	events.Listen(s.EventsBuilder(), s.PathfindOnTick)
	return nil
}

func (s *service) NextTileTarget() ecs.ComponentArray[pathfind.NextTileTargetComponent] {
	return s.nextTileTarget
}
func (s *service) Target() ecs.ComponentArray[pathfind.TargetComponent] { return s.target }
func (s *service) Speed() ecs.ComponentArray[pathfind.SpeedComponent]   { return s.speed }

func (s *service) CanMove(entityUUID actions.Entity) error {
	entity, ok := s.UUID().Entity(uuid.UUID(entityUUID))
	if !ok {
		return s.Actions().CanMove().Error()
	}
	if _, ok := s.Speed().Get(entity); !ok {
		return s.Actions().CanMove().Error()
	}
	return nil
}
func (s *service) CanMoveTo(entityUUID actions.Entity, rawCoords actions.Coords) error {
	if err := s.CanMove(entityUUID); err != nil {
		return s.Actions().CanMoveTo().Error()
	}
	entity, ok := s.UUID().Entity(uuid.UUID(entityUUID))
	if !ok {
		return s.Actions().CanMoveTo().Error()
	}
	blueprint, _ := s.Tile().Blueprint().Get(entity)
	blueprintObstruction, _ := s.Obstruction().Obstrucion().Get(blueprint)
	coords := grid.Coords(rawCoords)
	pos := tile.NewPos(coords.Coords())
	size, _ := s.Tile().Size().Get(entity)
	aabb := obstruction.NewAABB(pos, size)
	collisions := s.Obstruction().Collisions(aabb, blueprintObstruction.Obstruction)

	if len(collisions) != 0 {
		return s.Actions().CanMoveTo().Error()
	}
	return nil
}

func abs[Number constraints.Float | constraints.Integer](n Number) Number { return max(-n, n) }

func (s *service) CanStep(
	pos, to grid.Coords,
	size tile.SizeComponent,
	obstructionComp obstruction.ObstructionComponent,
) bool {
	isValidStep := abs(to.X-pos.X)+abs(to.Y-pos.Y) == abs(grid.Coord(1))
	if !isValidStep {
		return false
	}

	// is step destination occupied
	var aabbPos tile.PosComponent
	var aabbSize tile.SizeComponent

	// aabb size
	if pos.X != to.X {
		aabbSize = tile.NewSize(1, size.Y)
	} else if pos.Y != to.Y {
		aabbSize = tile.NewSize(size.X, 1)
	}
	// aabb pos
	if pos.X < to.X {
		aabbPos = tile.NewPos(to.X+size.X-1, to.Y)
	} else if pos.Y < to.Y {
		aabbPos = tile.NewPos(to.X, to.Y+size.Y-1)
	} else {
		aabbPos = tile.NewPos(to.Coords())
	}
	// perform is step destination occupied
	if collisions := s.Obstruction().Collisions(obstruction.NewAABB(aabbPos, aabbSize), obstructionComp.Obstruction); len(collisions) != 0 {
		return false
	}
	return true
}
