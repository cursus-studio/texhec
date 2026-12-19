// defines GUI for deploying objects
package deploy

import (
	"core/modules/actions"
	"core/modules/reach"
	"engine/modules/ecs"
	"engine/modules/grid"
	"engine/modules/uuid"
)

type DeployCounterComponent struct {
	I uint32
}
type CanDeployComponent struct {
	Deployable []ecs.EntityID
}

func NewDeployCounter(i uint32) DeployCounterComponent {
	return DeployCounterComponent{i}
}
func NewCanDeploy(deployable ...ecs.EntityID) CanDeployComponent {
	return CanDeployComponent{
		deployable,
	}
}

func (c DeployCounterComponent) Inc() DeployCounterComponent { return NewDeployCounter(c.I + 1) }

//

type DeployEvent struct {
	actions.PlayerContext
	actions.GeneratedUUID
	By        actions.Entity
	Blueprint actions.Blueprint
	Coords    actions.Coords
}
type DestroyEvent struct {
	actions.PlayerContext
	Entity actions.Entity
}

func NewDeployEvent(
	ctx actions.PlayerContext,
	generatedUUID actions.GeneratedUUID,
	by, blueprint uuid.UUID,
	coords grid.Coords,
) DeployEvent {
	return DeployEvent{
		ctx, generatedUUID, actions.Entity(by), actions.Blueprint(blueprint),
		actions.Coords(coords),
	}
}
func NewDestroyEvent(ctx actions.PlayerContext, uuid uuid.UUID) DestroyEvent {
	return DestroyEvent{ctx, actions.Entity(uuid)}
}

//

type DeployComponent struct {
	GeneratedUUID uuid.UUID
	By, Blueprint uuid.UUID
	Coords        grid.Coords
}

func NewDeploy(event DeployEvent) DeployComponent {
	return DeployComponent{
		GeneratedUUID: uuid.UUID(event.GeneratedUUID),
		By:            uuid.UUID(event.By),
		Blueprint:     uuid.UUID(event.Blueprint),
		Coords:        grid.Coords(event.Coords),
	}
}

//

type Service interface {
	ecs.SystemRegister
	Reach() reach.ServiceT[CanDeployComponent]

	DeployCounter() ecs.ComponentArray[DeployCounterComponent]
	DeployComp() ecs.ComponentArray[DeployComponent]
	CanDeployComp() ecs.ComponentArray[CanDeployComponent]

	CanDeploy(actions.Entity) error
	CanDeployBlueprint(actions.Entity, actions.Blueprint) error
	CanDeployAt(actions.Entity, actions.Blueprint, actions.Coords) error

	// [Service.Place] skips most deploy steps
	Place(
		blueprint,
		owner ecs.EntityID,
		coords grid.Coords,
	) (ecs.EntityID, error)
	DeployEvent(DeployEvent)
	DestroyEvent(DestroyEvent)
}
