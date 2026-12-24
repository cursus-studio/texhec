// catches changes on tick and applies them smoothly between ticks
package smooth

import (
	"engine/modules/ecs"
	"engine/modules/transition"
)

type ServiceT[StateComponent any] any

type Service interface {
	Start() ecs.SystemRegister
	Stop() ecs.SystemRegister

	IsDuringSmooth() bool
}

type SmoothConstraint[Component any] interface {
	transition.LerpConstraint[Component]
}
