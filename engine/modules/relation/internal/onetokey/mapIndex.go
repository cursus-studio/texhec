package onetokey

import (
	"engine"
	"engine/modules/datastructures"
	"engine/modules/ecs"
	"engine/modules/relation"

	"github.com/ogiusek/ioc/v2"
)

type mapRelation[IndexType comparable] struct {
	engine.EngineWorld `inject:""`
	dirtySet           ecs.DirtySet

	entities datastructures.SparseArray[ecs.EntityID, IndexType]
	indices  map[IndexType]ecs.EntityID

	componentIndex func(ecs.EntityID) (IndexType, bool)
}

func NewMapIndex[IndexType comparable](
	c ioc.Dic,
	dirtySet func(ecs.World) ecs.DirtySet,
	componentIndex func(ecs.World) func(ecs.EntityID) (IndexType, bool),
) relation.Service[IndexType] {
	indexGlobal := ioc.GetServices[*mapRelation[IndexType]](c)
	indexGlobal.dirtySet = dirtySet(indexGlobal.World())

	indexGlobal.entities = datastructures.NewSparseArray[ecs.EntityID, IndexType]()
	indexGlobal.indices = make(map[IndexType]ecs.EntityID)

	indexGlobal.componentIndex = componentIndex(indexGlobal.World())

	return indexGlobal
}

func (i *mapRelation[IndexType]) SetIndex(indexType IndexType, entity ecs.EntityID) {
	if _, ok := i.indices[indexType]; ok {
		i.Logger().Warn(relation.ErrDuplicate)
		return
	}
	i.indices[indexType] = entity
}

func (i *mapRelation[IndexType]) Get(index IndexType) (ecs.EntityID, bool) {
	for _, entity := range i.dirtySet.Get() {
		indexType, ok := i.componentIndex(entity)
		if indexType, ok := i.entities.Get(entity); ok {
			i.entities.Remove(entity)
			delete(i.indices, indexType)
		}
		if !ok {
			continue
		}

		i.entities.Set(entity, indexType)
		i.SetIndex(indexType, entity)
	}
	entity, ok := i.indices[index]
	return entity, ok
}

func (i *mapRelation[IndexType]) Upsert(ei []ecs.EntityID) {
	for _, entity := range ei {
		indexType, ok := i.componentIndex(entity)
		if !ok {
			continue
		}
		i.SetIndex(indexType, entity)
	}
}

func (i *mapRelation[IndexType]) Remove(ei []ecs.EntityID) {
	for _, entity := range ei {
		indexType, ok := i.componentIndex(entity)
		if !ok {
			continue
		}
		delete(i.indices, indexType)
	}
}
