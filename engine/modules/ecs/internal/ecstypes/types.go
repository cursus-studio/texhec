package ecstypes

import "reflect"

// events

type RemoveEntityEvent struct {
	Entity EntityID
}

func NewRemoveEntityEvent(entity EntityID) RemoveEntityEvent {
	return RemoveEntityEvent{entity}
}

// dirty set

type DirtySet interface {
	// get also clears
	Get() []EntityID
	Dirty(EntityID)
	Clear()

	Ok() bool
	Release()
}

// world

type EntityID uint32

func (id EntityID) Index() int { return int(id) }

type World interface {
	// entities
	GetEntities() []EntityID
	EntityExists(EntityID) bool

	NewEntity() EntityID
	EnsureExists(EntityID)
	RemoveEntity(EntityID)

	// components
	// there is a public method [GetComponentArray] to call generic method in Go
	OnArrayInitialization(func(AnyComponentArray))
	GetArrByComp(Component) (AnyComponentArray, bool)
	GetAllArrays() []AnyComponentArray

	// tooling
	WarmUp()
}

// components getters

type Component = any

// component arrays

type BeforeGet = func()
type OnMod = func(EntityID)

type ComponentArrayListeners interface {
	OnUpsert(OnMod)
	OnRemove(OnMod)
	// is called before upsert and before remove
	BeforeUnset(OnMod)
	// is called OnUpsert and OnRemove
	OnMod(OnMod)
}

type AnyComponentArray interface {
	GetAny(entity EntityID) (Component, bool)
	GetEntities() []EntityID

	// when type doesn't match error is returned
	SetAny(EntityID, Component)
	Remove(EntityID)

	// configuration
	// on dependency change its also applied here
	AddDependency(AnyComponentArray)
	AddDirtySet(DirtySet)
	BeforeGet(BeforeGet)

	// freezes immediate listeners
	PrepareBulk()
	// releases immediate listeners
	CommitBulk()

	ComponentArrayListeners

	ComponentType() reflect.Type
	AnyEqual(c1, c2 Component) bool
}
type ComponentArray[Component any] interface {
	AnyComponentArray
	Get(entity EntityID) (Component, bool)
	GetSingleton() (EntityID, Component, bool)

	Set(EntityID, Component)

	// configuration
	SetEmpty(Component)
	// it gets called imidiately with current empty
	GetEmpty() Component

	Equal(c1, c2 Component) bool
}
