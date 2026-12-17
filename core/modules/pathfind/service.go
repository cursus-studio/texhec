// finds path on a grid and moves objects to their target according to their speed
package pathfind

import (
	"core/modules/actions"
	"core/modules/obstruction"
	"core/modules/tile"
	"engine/modules/ecs"
	"engine/modules/grid"
	"engine/modules/uuid"
	"errors"
	"time"
)

var (
	ErrInvalidPath error = errors.New("pathfind:invalid path")
)

type NextTileTargetComponent struct {
	From, To     grid.Coords
	MovementLeft time.Duration
}
type TargetComponent struct {
	grid.Coords
}

func NewNextTileTarget(from, to grid.Coords, movementLeft time.Duration) NextTileTargetComponent {
	return NextTileTargetComponent{from, to, movementLeft}
}
func NewMovementLeft(movementLeft time.Duration) NextTileTargetComponent {
	return NextTileTargetComponent{MovementLeft: movementLeft}
}
func NewTarget(coords grid.Coords) TargetComponent { return TargetComponent{coords} }

func (s *NextTileTargetComponent) IsMoving() bool { return s.From != s.To }

//

// change speed to store tiles per second
// remove step component
type SpeedComponent struct {
	TimePerTile time.Duration
}

func NewSpeed(timePerTime time.Duration) SpeedComponent {
	return SpeedComponent{timePerTime}
}

//

// this variable contains region index and is used for region connectivity
type Region uint16

var NotARegion = ^Region(0)

type Service interface {
	ecs.SystemRegister
	NextTileTarget() ecs.ComponentArray[NextTileTargetComponent]
	Target() ecs.ComponentArray[TargetComponent]
	Speed() ecs.ComponentArray[SpeedComponent]

	CanMove(actions.Entity) error
	CanMoveTo(actions.Entity, actions.Coords) error

	// region
	RegionObstruction(Region) (obstruction.Obstruction, bool)
	CoordsRegion(grid.Coords, obstruction.Obstruction) (Region, bool)
	EntityRegion(ecs.EntityID) (Region, bool)
	ShareRegion(ecs.EntityID, grid.Coords) bool

	//
	FindPath(FindPathEvent)

	CanStep(
		from, to grid.Coords,
		size tile.SizeComponent,
		obstruction obstruction.ObstructionComponent,
	) bool
}

// TODO:
// - add path caching (best would be improving its performance)
// - add more security to ensure 2 objects cannot move to the same tile in one tick (this causes error currently)
// - improve errors
// - look on `HPA*` and `JPS`

type FindPathEvent struct {
	actions.PlayerContext
	Entity actions.Entity
	Coords actions.Coords
}

func NewFindPathEvent(ctx actions.PlayerContext, entity uuid.UUID, coords grid.Coords) FindPathEvent {
	return FindPathEvent{ctx, actions.Entity(entity), actions.Coords(coords)}
}
