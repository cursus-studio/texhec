package uuidpkg

import (
	"engine/modules/ecs"
	relationpkg "engine/modules/relation/pkg"
	typeregistrypkg "engine/modules/typeregistry/pkg"
	uuid "engine/modules/uuid"
	"engine/modules/uuid/internal"

	"github.com/ogiusek/ioc/v2"
)

var Pkg = ioc.NewPkg(func(b ioc.Builder) {
	pkgs := []ioc.Pkg{
		typeregistrypkg.PkgT[uuid.UUID](),
		typeregistrypkg.PkgT[uuid.UUIDComponent](typeregistrypkg.NotAPrototypeFlag),
		typeregistrypkg.PkgT[internal.SeededUUID](),
		relationpkg.MapRelationPkg(
			func(w ecs.World) ecs.DirtySet {
				set := ecs.NewDirtySet()
				ecs.GetComponentArray[uuid.UUIDComponent](w).AddDirtySet(set)
				return set
			},
			func(w ecs.World) func(entity ecs.EntityID) (indexType uuid.UUID, ok bool) {
				uniqueArray := ecs.GetComponentArray[uuid.UUIDComponent](w)
				return func(entity ecs.EntityID) (indexType uuid.UUID, ok bool) {
					component, ok := uniqueArray.Get(entity)
					if !ok {
						return uuid.UUID{}, false
					}
					return component.ID, true
				}
			},
		),
	}
	for _, pkg := range pkgs {
		pkg(b)
	}
	ioc.Register(b, func(c ioc.Dic) uuid.Service {
		return internal.NewService(c)
	})
})

func LinkPkgT[Wrapped any](b ioc.Builder) {
	pkgs := []ioc.Pkg{
		typeregistrypkg.PkgT[uuid.LinkUUIDComponent[Wrapped]](),
		typeregistrypkg.PkgT[uuid.LinkCacheComponent[Wrapped]](),
	}
	for _, pkg := range pkgs {
		pkg(b)
	}
	ioc.Register(b, func(c ioc.Dic) uuid.LinkService[Wrapped] {
		return internal.NewLinkService[Wrapped](c)
	})
}
