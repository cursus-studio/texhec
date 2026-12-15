// this is a generic package which is used to access entities by component (id) in O(1) time
package relation

import (
	"engine/modules/ecs"
	"errors"
)

var (
	ErrDuplicate error = errors.New("relation:second entity got the same index, keeping first entity and ignoring second")
)

type Service[Key any] interface {
	Get(Key) (ecs.EntityID, bool)
}
