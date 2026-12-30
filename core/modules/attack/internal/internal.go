package internal

import (
	"core/game"
	"core/modules/actions"
	"core/modules/attack"
	"core/modules/reach"
	"engine/modules/ecs"
	"engine/modules/uuid"

	"github.com/ogiusek/ioc/v2"
)

type service struct {
	game.GameWorld `inject:""`
	ReachService   reach.ServiceT[attack.TargetComponent] `inject:""`
	target         ecs.ComponentArray[attack.TargetComponent]
	maxHealth      ecs.ComponentArray[attack.MaxHealthComponent]
	health         ecs.ComponentArray[attack.HealthComponent]
	damage         ecs.ComponentArray[attack.DamageComponent]

	dirtyHealth ecs.DirtySet
}

func NewService(c ioc.Dic) attack.Service {
	s := ioc.GetServices[*service](c)
	s.target = ecs.GetComponentArray[attack.TargetComponent](s.World())
	s.maxHealth = ecs.GetComponentArray[attack.MaxHealthComponent](s.World())
	s.health = ecs.GetComponentArray[attack.HealthComponent](s.World())
	s.damage = ecs.GetComponentArray[attack.DamageComponent](s.World())

	s.dirtyHealth = ecs.NewDirtySet()
	s.health.AddDirtySet(s.dirtyHealth)
	return s
}

func (s *service) Reach() reach.ServiceT[attack.TargetComponent] { return s.ReachService }

func (s *service) Target() ecs.ComponentArray[attack.TargetComponent]       { return s.target }
func (s *service) MaxHealth() ecs.ComponentArray[attack.MaxHealthComponent] { return s.maxHealth }
func (s *service) Health() ecs.ComponentArray[attack.HealthComponent]       { return s.health }
func (s *service) Damage() ecs.ComponentArray[attack.DamageComponent]       { return s.damage }

func (s *service) GetHealth(entity ecs.EntityID) (attack.Health, bool) {
	if targetHealth, ok := s.Attack().Health().Get(entity); ok {
		return targetHealth.Health, true
	}
	if maxHealth, ok := s.Attack().MaxHealth().Get(entity); ok {
		return maxHealth.Health, true
	}
	return 0, false
}

func (s *service) CanAttack(entityUUID actions.Entity) error {
	entity, ok := s.UUID().Entity(uuid.UUID(entityUUID))
	if !ok {
		return s.Actions().CanAttack().Error()
	}
	if _, ok := s.Damage().Get(entity); !ok {
		return s.Actions().CanAttack().Error()
	}
	return nil
}
func (s *service) CanBeAttacked(attackerUUID, attackedUUID actions.Entity) error {
	if err := s.CanAttack(attackerUUID); err != nil {
		return s.Actions().CanBeAttacked().Error()
	}
	attacker, ok := s.UUID().Entity(uuid.UUID(attackerUUID))
	if !ok {
		return s.Actions().CanBeAttacked().Error()
	}
	attacked, ok := s.UUID().Entity(uuid.UUID(attackedUUID))
	if !ok {
		return s.Actions().CanBeAttacked().Error()
	}
	attackerOwner, _ := s.Player().Owner().Get(attacker)
	attackedOwner, ok := s.Player().Owner().Get(attacked)
	if !ok || attackerOwner == attackedOwner {
		return s.Actions().CanBeAttacked().Error()
	}

	if _, canMove := s.Pathfind().Speed().Get(attacker); !canMove && !s.Attack().Reach().Reaches(attacker, attacked) {
		return s.Actions().CanBeAttacked().Error()
	}

	// check region
	// here should be check can we attack a specific object:
	// 1. is it in reach
	// 2. is it on the same land
	// 3. is it in reach from the same land
	//
	// currently due to performance concerns this is disabled
	// especially when considering multiple obstructions (like water or air)

	// previous code
	// attackedRegion, ok := s.Pathfind().EntityRegion(attacked)
	// if !ok {
	// 	return s.Actions().CanBeAttacked().Error()
	// }
	// attackerOb, _ := s.Obstruction().Obstrucion().Get(attacker)
	// attackedOb, _ := s.Obstruction().Obstrucion().Get(attacked)
	// if attackerOb.Obstruction&attackedOb.Obstruction != 0 {
	// 	if attackerRegion, ok := s.Pathfind().EntityRegion(attacker); !ok || attackerRegion != attackedRegion {
	// 		return s.Actions().CanBeAttacked().Error()
	// 	}
	// } else {
	// 	attackerPos, ok := s.Tile().Pos().Get(attacker)
	// 	if !ok {
	// 		return s.Actions().CanBeAttacked().Error()
	// 	}
	// 	attackerCoords, _ := attackerPos.Aligned()
	// 	attackerRegion, ok := s.Pathfind().CoordsRegion(attackerCoords, attackedOb.Obstruction)
	// 	if !ok || attackerRegion != attackedRegion {
	// 		return s.Actions().CanBeAttacked().Error()
	// 	}
	// }
	return nil
}
