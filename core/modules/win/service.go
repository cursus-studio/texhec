// winnig condition
package win

import (
	"engine/modules/ecs"
	"engine/modules/uuid"
)

type BrainComponent struct{}
type PlayerBrainComponent struct {
	Brain uuid.UUID
}

func NewBrain() BrainComponent                            { return BrainComponent{} }
func NewPlayerBrain(brain uuid.UUID) PlayerBrainComponent { return PlayerBrainComponent{brain} }

type Service interface {
	ecs.SystemRegister

	Brain() ecs.ComponentArray[BrainComponent]
	PlayerBrain() ecs.ComponentArray[PlayerBrainComponent]

	EliminatePlayer(ecs.EntityID)
}
