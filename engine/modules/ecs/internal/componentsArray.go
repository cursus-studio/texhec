package internal

import (
	"engine/modules/datastructures"
	"engine/modules/ecs/internal/ecstypes"
	"reflect"
	"slices"
)

// impl

type componentArray[Component any] struct {
	entities   entitiesImpl
	equal      func(Component, Component) bool
	empty      Component
	components datastructures.SparseArray[ecstypes.EntityID, Component]

	dependencies []ecstypes.AnyComponentArray
	dirtySets    datastructures.Set[ecstypes.DirtySet]
	beforeGets   []ecstypes.BeforeGet

	preparingBulk bool

	onUpsert   []ecstypes.OnMod
	bulkUpsert []ecstypes.EntityID

	onRemove    []ecstypes.OnMod
	beforeUnset []ecstypes.OnMod
	bulkRemove  []ecstypes.EntityID
}

type Equaler[T any] interface {
	Equal(other T) bool
}

func ComponentComparator[Component any]() func(c1, c2 Component) bool {
	var zero Component
	if _, ok := any(zero).(Equaler[Component]); ok {
		return func(c1, c2 Component) bool {
			return any(c1).(Equaler[Component]).Equal(c2)
		}
	}

	if reflect.TypeFor[Component]().Comparable() {
		return func(c1, c2 Component) bool {
			return any(c1) == any(c2)
		}
	}

	return func(c1, c2 Component) bool { return reflect.DeepEqual(c1, c2) }
}

func newComponentArray[Component any](entities entitiesImpl) *componentArray[Component] {
	array := &componentArray[Component]{
		entities: entities,
		equal:    ComponentComparator[Component](),
		// empty: default,
		components: datastructures.NewStableSparseArray[ecstypes.EntityID, Component](),

		dependencies: nil,
		dirtySets:    datastructures.NewSet[ecstypes.DirtySet](),
		beforeGets:   nil,

		preparingBulk: false,
		onUpsert:      nil,
		bulkUpsert:    nil,
		onRemove:      nil,
		beforeUnset:   nil,
		bulkRemove:    nil,
	}
	return array
}

func (c *componentArray[Component]) Set(entity ecstypes.EntityID, component Component) {
	value, ok := c.components.Get(entity)
	if ok && c.equal(value, component) {
		return
	}
	c.entities.EnsureExists(entity)
	if ok {
		for _, onMod := range c.beforeUnset {
			onMod(entity)
		}
	}
	c.components.Set(entity, component)
	if c.preparingBulk {
		c.bulkUpsert = append(c.bulkUpsert, entity)
	} else {
		for _, onMod := range c.onUpsert {
			onMod(entity)
		}
	}
	for _, dirtySet := range c.dirtySets.Get() {
		if !dirtySet.Ok() {
			c.dirtySets.RemoveElements(dirtySet)
			continue
		}
		dirtySet.Dirty(entity)
	}
}

func (c *componentArray[Component]) SetAny(entity ecstypes.EntityID, anyComponent any) {
	// we use zero in case of invalid call
	component, _ := anyComponent.(Component)
	c.Set(entity, component)
}

func (c *componentArray[Component]) SetEmpty(empty Component) { c.empty = empty }
func (c *componentArray[Component]) GetEmpty() Component      { return c.empty }

func (c *componentArray[Component]) Remove(entity ecstypes.EntityID) {
	if _, ok := c.components.Get(entity); !ok {
		return
	}
	for _, onMod := range c.beforeUnset {
		onMod(entity)
	}
	c.components.Remove(entity)
	if c.preparingBulk {
		c.bulkRemove = append(c.bulkRemove, entity)
	} else {
		for _, onMod := range c.onRemove {
			onMod(entity)
		}
	}
	for _, dirtySet := range c.dirtySets.Get() {
		if !dirtySet.Ok() {
			c.dirtySets.RemoveElements(dirtySet)
			continue
		}
		dirtySet.Dirty(entity)
	}
}

func (c *componentArray[Component]) CallRemoveListener(entity ecstypes.EntityID) {
	if _, ok := c.components.Get(entity); !ok {
		return
	}
	for _, onMod := range c.beforeUnset {
		onMod(entity)
	}
}
func (c *componentArray[Component]) RawRemove(entity ecstypes.EntityID) {
	if _, ok := c.components.Get(entity); !ok {
		return
	}
	c.components.Remove(entity)
	if c.preparingBulk {
		c.bulkRemove = append(c.bulkRemove, entity)
	} else {
		for _, onMod := range c.onRemove {
			onMod(entity)
		}
	}
	for _, dirtySet := range c.dirtySets.Get() {
		if !dirtySet.Ok() {
			c.dirtySets.RemoveElements(dirtySet)
			continue
		}
		dirtySet.Dirty(entity)
	}
}

func (c *componentArray[Component]) Get(entity ecstypes.EntityID) (Component, bool) {
	for _, beforeGet := range c.beforeGets {
		beforeGet()
	}
	if value, ok := c.components.Get(entity); !ok {
		return c.empty, false
	} else {
		return value, true
	}
}
func (c *componentArray[Component]) GetSingleton() (ecstypes.EntityID, Component, bool) {
	entities := c.GetEntities()
	if len(entities) == 0 {
		return 0, c.empty, false
	}
	for _, entity := range slices.Clone(entities[1:]) {
		c.Remove(entity)
	}
	comp, ok := c.Get(entities[0])
	return entities[0], comp, ok
}

func (c *componentArray[Component]) AnyEqual(c1, c2 ecstypes.Component) bool {
	c1Val, ok1 := c1.(Component)
	c2Val, ok2 := c2.(Component)
	return ok1 && ok2 && c.equal(c1Val, c2Val)
}
func (c *componentArray[Component]) Equal(c1, c2 Component) bool { return c.equal(c1, c2) }

func (c *componentArray[Component]) GetEntities() []ecstypes.EntityID {
	for _, beforeGet := range c.beforeGets {
		beforeGet()
	}
	return c.components.GetIndices()
}

func (c *componentArray[Component]) GetAny(entity ecstypes.EntityID) (any, bool) {
	return c.Get(entity)
}

//

func (c *componentArray[Component]) AddDependency(dependency ecstypes.AnyComponentArray) {
	c.dependencies = append(c.dependencies, dependency)
	for _, dirtySet := range c.dirtySets.Get() {
		if !dirtySet.Ok() {
			c.dirtySets.RemoveElements(dirtySet)
			continue
		}
		dependency.AddDirtySet(dirtySet)
	}
}
func (c *componentArray[Component]) AddDirtySet(dirtySet ecstypes.DirtySet) {
	if !dirtySet.Ok() {
		c.dirtySets.RemoveElements(dirtySet)
		return
	}
	if _, ok := c.dirtySets.GetIndex(dirtySet); ok {
		return
	}
	for _, entity := range c.GetEntities() {
		dirtySet.Dirty(entity)
	}
	for _, dependency := range c.dependencies {
		dependency.AddDirtySet(dirtySet)
	}
	c.dirtySets.Add(dirtySet)
}
func (c *componentArray[Component]) BeforeGet(listener ecstypes.BeforeGet) {
	// we prepend listener so they are triggered first.
	// if they are truely dependent they will call get again
	//   and BeforeGet will trigger again triggering other listeners
	// else if they won't be called again
	//   then nothing will change
	c.beforeGets = append([]ecstypes.BeforeGet{listener}, c.beforeGets...)
}

func (c *componentArray[Component]) PrepareBulk() {
	c.preparingBulk = true
}
func (c *componentArray[Component]) CommitBulk() {
	// reset data before triggering listeners to allow using bulk by listeners
	c.preparingBulk = false

	bulkUpsert := c.bulkUpsert
	c.bulkUpsert = nil

	bulkRemove := c.bulkRemove
	c.bulkRemove = nil

	// trigger listeners
	for _, entity := range bulkUpsert {
		for _, listener := range c.onUpsert {
			listener(entity)
		}
	}
	for _, entity := range bulkRemove {
		for _, listener := range c.onRemove {
			listener(entity)
		}
	}
}

func (c *componentArray[Component]) OnUpsert(onUpsert ecstypes.OnMod) {
	c.onUpsert = append(c.onUpsert, onUpsert)
}
func (c *componentArray[Component]) OnRemove(onRemove ecstypes.OnMod) {
	c.onRemove = append(c.onRemove, onRemove)
}
func (c *componentArray[Component]) BeforeUnset(beforeUnset ecstypes.OnMod) {
	c.beforeUnset = append(c.beforeUnset, beforeUnset)
}
func (c *componentArray[Component]) OnMod(onMod ecstypes.OnMod) {
	c.OnUpsert(onMod)
	c.OnRemove(onMod)
}

func (c *componentArray[Component]) ComponentType() reflect.Type {
	return reflect.TypeFor[Component]()
}
