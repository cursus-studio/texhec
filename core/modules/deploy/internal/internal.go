package internal

import (
	"core/game"
	"core/modules/actions"
	"core/modules/deploy"
	"core/modules/economy"
	"core/modules/obstruction"
	"core/modules/reach"
	"core/modules/tile"
	"encoding/binary"
	"engine/modules/ecs"
	"engine/modules/grid"
	"engine/modules/loop"
	"engine/modules/seed"
	"engine/modules/uuid"
	"slices"

	"github.com/ogiusek/events"
	"github.com/ogiusek/ioc/v2"
)

type service struct {
	game.GameWorld `inject:""`
	ReachT         reach.ServiceT[deploy.CanDeployComponent] `inject:""`

	deployComponent        ecs.ComponentArray[deploy.DeployComponent]
	deployCounterComponent ecs.ComponentArray[deploy.DeployCounterComponent]
	canDeployComponent     ecs.ComponentArray[deploy.CanDeployComponent]
}

func NewService(c ioc.Dic) deploy.Service {
	s := ioc.GetServices[*service](c)
	s.ReachT.Reach().SetEmpty(reach.NewReach[deploy.CanDeployComponent](1))

	s.deployComponent = ecs.GetComponentArray[deploy.DeployComponent](s.World())
	s.deployCounterComponent = ecs.GetComponentArray[deploy.DeployCounterComponent](s.World())
	s.canDeployComponent = ecs.GetComponentArray[deploy.CanDeployComponent](s.World())

	events.Listen(s.EventsBuilder(), s.DeployEvent)
	events.Listen(s.EventsBuilder(), s.DestroyEvent)

	return s
}

func (s *service) Register() error {
	events.Listen(s.EventsBuilder(), s.OnTick)
	return nil
}

func (s *service) DeployCounter() ecs.ComponentArray[deploy.DeployCounterComponent] {
	return s.deployCounterComponent
}
func (s *service) DeployComp() ecs.ComponentArray[deploy.DeployComponent] { return s.deployComponent }
func (s *service) CanDeployComp() ecs.ComponentArray[deploy.CanDeployComponent] {
	return s.canDeployComponent
}
func (s *service) Reach() reach.ServiceT[deploy.CanDeployComponent] { return s.ReachT }

//

func (s *service) CanDeploy(entityUUID actions.Entity) error {
	entity, ok := s.UUID().Entity(uuid.UUID(entityUUID))
	if !ok {
		return s.Actions().CanDeploy().Error()
	}
	entityBlueprint, ok := s.Tile().Blueprint().Get(entity)
	if !ok {
		return s.Actions().CanDeploy().Error()
	}
	comp, _ := s.CanDeployComp().Get(entityBlueprint)
	if len(comp.Deployable) == 0 {
		return s.Actions().CanDeploy().Error()
	}
	return nil
}
func (s *service) CanDeployBlueprint(entityUUID actions.Entity, blueprint actions.Blueprint) error {
	blueprintEntity, ok := s.UUID().Entity(uuid.UUID(blueprint))
	if !ok {
		return s.Actions().CanDeployBlueprint().Error()
	}
	entity, ok := s.UUID().Entity(uuid.UUID(entityUUID))
	if !ok {
		return s.Actions().CanDeployBlueprint().Error()
	}
	entityBlueprint, ok := s.Tile().Blueprint().Get(entity)
	if !ok {
		return s.Actions().CanDeploy().Error()
	}
	comp, _ := s.CanDeployComp().Get(entityBlueprint)
	if !slices.Contains(comp.Deployable, blueprintEntity) {
		return s.Actions().CanDeployBlueprint().Error()
	}
	return nil
}
func (s *service) CanDeployAt(by actions.Entity, blueprint actions.Blueprint, coordsField actions.Coords) error {
	entity, ok := s.UUID().Entity(uuid.UUID(by))
	if !ok {
		return s.Actions().CanDeployAt().Error()
	}
	blueprintEntity, ok := s.UUID().Entity(uuid.UUID(blueprint))
	if !ok {
		return s.Actions().CanDeployAt().Error()
	}

	coords := grid.Coords(coordsField)
	pos := tile.NewPos(coords.Coords())
	size, _ := s.Tile().Size().Get(blueprintEntity)
	if ok := s.Reach().ReachesCoords(entity, pos, size); !ok {
		return s.Actions().CanDeployAt().Error()
	}

	blueprintObstruction, _ := s.Obstruction().Obstrucion().Get(blueprintEntity)

	aabb := obstruction.NewAABB(pos, size)
	collisions := s.Obstruction().Collisions(aabb, blueprintObstruction.Obstruction)

	if len(collisions) != 0 {
		return s.Actions().CanDeployAt().Error()
	}
	return nil
}

//

func (s *service) incCounter() (deploy.DeployCounterComponent, bool) {
	entity, _, ok := s.Seed().Seed().GetSingleton()
	if !ok {
		return deploy.DeployCounterComponent{}, false
	}
	comp, _ := s.deployCounterComponent.Get(entity)
	s.deployCounterComponent.Set(entity, comp.Inc())
	return comp, true
}

//

func (s *service) Place(
	blueprint,
	owner ecs.EntityID,
	coords grid.Coords,
) (ecs.EntityID, error) {
	// check can place:

	// - is position occuped
	pos := tile.NewPos(coords.Coords())
	size, _ := s.Tile().Size().Get(blueprint)
	obstructionComp, _ := s.Obstruction().Obstrucion().Get(blueprint)
	aabb := obstruction.NewAABB(pos, size)
	if collisions := s.Obstruction().Collisions(aabb, obstructionComp.Obstruction); len(collisions) != 0 {
		return 0, obstruction.ErrPositionIsOccupied
	}

	blueprintUUID, ok := s.UUID().UUID().Get(blueprint)
	if !ok {
		s.Logger().Fatal(tile.ErrBlueprintIsMissingUUID)
	}
	ownerUUID, ok := s.UUID().UUID().Get(owner)
	if !ok {
		s.Logger().Fatal(s.Actions().Own().Error())
	}
	inc, ok := s.incCounter()
	if !ok {
		s.Logger().Fatal(seed.ErrWorldShouldHaveOneSeed)
	}

	// place
	deployed := s.World().NewEntity()
	s.Player().Owner().SetUUID(deployed, ownerUUID.ID)

	uuidBuf := make([]byte, 0, len("deploy:")+4)
	uuidBuf = append(uuidBuf, "deploy:"...)
	uuidBuf = binary.LittleEndian.AppendUint32(uuidBuf, inc.I)

	s.Obstruction().Deployed().Set(deployed, obstruction.NewDeployed(s.UUID().NewDeterministicUUID(uuidBuf)))
	s.Tile().Blueprint().SetUUID(deployed, blueprintUUID.ID)
	s.Tile().Pos().Set(deployed, pos)
	return deployed, nil
}

func (s *service) DeployEvent(e deploy.DeployEvent) {
	entity := s.World().NewEntity()
	s.deployComponent.Set(entity, deploy.NewDeploy(e))
}
func (s *service) DestroyEvent(e deploy.DestroyEvent) {
	entity, ok := s.UUID().Entity(uuid.UUID(e.Entity))
	if !ok {
		return
	}
	s.World().RemoveEntity(entity)
}

func (s *service) OnTick(loop.TickEvent) {
	entities := s.deployComponent.GetEntities()
	for _, entity := range entities {
		event, ok := s.deployComponent.Get(entity)
		if !ok {
			continue
		}
		byEntity, ok := s.UUID().Entity(uuid.UUID(event.By))
		if !ok {
			continue
		}
		blueprintEntity, ok := s.UUID().Entity(uuid.UUID(event.Blueprint))
		if !ok {
			continue
		}
		s.World().RemoveEntity(entity)

		// by
		byPos, ok := s.Tile().Pos().Get(byEntity)
		if !ok {
			s.Logger().Log(obstruction.ErrPositionIsOccupied)
			continue
		}
		bySize, _ := s.Tile().Size().Get(byEntity)
		reachComp, _ := s.GameWorld.Deploy().Reach().Reach().Get(byEntity)

		// target
		coords := grid.Coords(event.Coords)
		pos := tile.NewPos(coords.Coords())
		size, _ := s.Tile().Size().Get(blueprintEntity)

		// check can place
		{ // reach
			dist := s.GameWorld.Reach().Distance(byPos, bySize, pos, size)
			isInReach := dist <= tile.Coord(reachComp.Reach)
			if !isInReach {
				s.Logger().Log(reach.ErrOutsideOfReach)
				continue
			}
		}
		{ // obstruction
			blueprintObstruction, _ := s.Obstruction().Obstrucion().Get(blueprintEntity)

			aabb := obstruction.NewAABB(pos, size)
			collisions := s.Obstruction().Collisions(aabb, blueprintObstruction.Obstruction)

			if len(collisions) != 0 {
				s.Logger().Log(obstruction.ErrPositionIsOccupied)
				continue
			}
		}

		owner, ok := s.Player().Owner().Get(byEntity)
		if !ok {
			s.Logger().Log(s.Actions().Own().Error())
			continue
		}

		// pay
		if cost, ok := s.Economy().Cost().Get(blueprintEntity); ok {
			wallet, ok := s.Economy().Wallet().Get(owner)
			if !ok || cost.Cost > wallet.Money {
				s.Logger().Log(economy.ErrToExpensive)
				continue
			}
			s.Economy().Wallet().Set(owner, wallet.Pay(cost))
		}

		blueprintUUID, ok := s.UUID().UUID().Get(blueprintEntity)
		if !ok {
			s.Logger().Fatal(tile.ErrBlueprintIsMissingUUID)
		}
		ownerUUID, ok := s.UUID().UUID().Get(owner)
		if !ok {
			s.Logger().Fatal(s.Actions().Own().Error())
		}

		// place
		deployed := s.World().NewEntity()
		s.Player().Owner().SetUUID(deployed, ownerUUID.ID)
		s.Obstruction().Deployed().Set(deployed, obstruction.NewDeployed(s.UUID().NewUUIDFromAny(event)))
		s.Tile().Blueprint().SetUUID(deployed, blueprintUUID.ID)
		s.Tile().Pos().Set(deployed, pos)
	}
}
