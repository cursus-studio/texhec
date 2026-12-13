package internal

import (
	"core/modules/pathfind"
	"core/modules/tile"
	"engine/modules/loop"
	"math"
)

func (s *service) PathfindOnTick(e loop.TickEvent) {
	for _, entity := range s.NextTileTarget().GetEntities() {
		movementLeft := e.Delta
		speed, ok := s.Pathfind().Speed().Get(entity)
		if !ok {
			s.Target().Remove(entity)
			continue
		}
		nextTile, _ := s.NextTileTarget().Get(entity)
		movementLeft += nextTile.MovementLeft

		var from tile.PosComponent
		if speed.TimePerTile <= movementLeft {
			movementLeft -= speed.TimePerTile
			if _, ok := s.Target().Get(entity); ok {
				s.NextTileTarget().Set(entity, pathfind.NewMovementLeft(movementLeft))
			} else {
				s.NextTileTarget().Remove(entity)
			}

			from = tile.NewPos(nextTile.To.Coords())
		} else {
			nextTile.MovementLeft = movementLeft
			s.NextTileTarget().Set(entity, nextTile)

			progress := float32(nextTile.MovementLeft.Seconds() / speed.TimePerTile.Seconds())
			fromPos := tile.NewPos(nextTile.From.Coords())
			toPos := tile.NewPos(nextTile.To.Coords())
			from = fromPos.Lerp(toPos, progress)
			s.Tile().Pos().Set(entity, from)
			continue
		}
		s.Tile().Pos().Set(entity, from)
	}
	for _, entity := range s.Target().GetEntities() {
		from, ok := s.Tile().Pos().Get(entity)
		fromInitial := from
		if !ok {
			s.Logger().Log(tile.ErrInvalidPosition)
			continue
		}
		movementLeft := e.Delta
		if nextTile, ok := s.NextTileTarget().Get(entity); ok && !nextTile.IsMoving() {
			movementLeft = nextTile.MovementLeft
			s.NextTileTarget().Remove(entity)
		} else if ok {
			continue
		}
		speed, ok := s.Pathfind().Speed().Get(entity)
		if !ok {
			s.Target().Remove(entity)
			continue
		}
		target, _ := s.Target().Get(entity)
		fromAligned, _ := from.Aligned()
		to := tile.NewPos(target.Coords.Coords())
		toAligned, _ := to.Aligned()
		if toAligned == fromAligned {
			s.Target().Remove(entity)
			continue
		}
		size, _ := s.Tile().Size().Get(entity)
		obstruction, _ := s.Obstruction().Obstrucion().Get(entity)
		fromCoords, _ := from.Aligned()
		toCoords, _ := to.Aligned()
		path, ok := s.findPath(fromCoords, toCoords, size, obstruction)
		if !ok {
			s.Logger().Log(pathfind.ErrInvalidPath)
			continue
		}
		for _, step := range path {
			if movementLeft == 0 {
				break
			}
			stepPos := tile.NewPos(step.Coords())
			if speed.TimePerTile <= movementLeft {
				from = stepPos
				movementLeft -= speed.TimePerTile
				continue
			}
			fromAligned, _ := from.Aligned()
			s.NextTileTarget().Set(entity, pathfind.NewNextTileTarget(fromAligned, step, movementLeft))

			progress := float32(movementLeft.Seconds() / speed.TimePerTile.Seconds())
			from = from.Lerp(stepPos, progress)
			break
		}
		s.Tile().Pos().Set(entity, from)
		if from.X != fromInitial.X || from.Y != fromInitial.Y {
			angle := math.Atan2(float64(fromInitial.X-from.X), float64(from.Y-fromInitial.Y))
			s.Tile().Rot().Set(entity, tile.NewRot(float32(angle)))
		}
	}
}
