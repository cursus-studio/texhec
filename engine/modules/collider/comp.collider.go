package collider

import (
	"engine/modules/ecs"
	"engine/modules/groups"
)

type ColliderComponent struct{ ID ecs.EntityID }

func NewCollider(id ecs.EntityID) ColliderComponent {
	return ColliderComponent{ID: id}
}

//

type CollisionMaskComponent struct {
	Mask groups.Group
}

func NewCollisionMask(mask groups.Group) CollisionMaskComponent {
	return CollisionMaskComponent{mask}
}
