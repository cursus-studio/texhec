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
	attackerRegion, _ := s.Pathfind().EntityRegion(attacker)
	attackedRegion, ok := s.Pathfind().EntityRegion(attacked)
	if !ok || attackerRegion != attackedRegion {
		return s.Actions().CanBeAttacked().Error()
	}
	return nil
}
